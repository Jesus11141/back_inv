package adapters

import (
	"context"
	"database/sql"
	"electrodocs/internal/subscription/app/model"
	"electrodocs/internal/subscription/app/ports"
	"fmt"
)

type PostgresCompanyRepository struct {
	db *sql.DB
}

func NewPostgresCompanyRepository(db *sql.DB) ports.CompanyRepository {
	return &PostgresCompanyRepository{db: db}
}

func (r *PostgresCompanyRepository) FindByGovID(ctx context.Context, govID string) (*model.Company, error) {
	query := `
		SELECT id, razon_social, ruc, COALESCE(nombre_comercial, '')
		FROM companies 
		WHERE id::text = $1 OR ruc = $1
	`
	
	var id, razonSocial, ruc, direccion string
	
	err := r.db.QueryRowContext(ctx, query, govID).Scan(&id, &razonSocial, &ruc, &direccion)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	
	branchOffices, err := r.getBranchOffices(ctx, id)
	if err != nil {
		return nil, err
	}
	
	typeTaxpayer := model.NewTypeTaxpayer("", "", "")
	company := model.NewCompanyComplete(
		id, razonSocial, direccion, ruc, "", "", "DOLAR", false, typeTaxpayer, branchOffices,
	)
	
	return &company, nil
}

func (r *PostgresCompanyRepository) getBranchOffices(ctx context.Context, companyID string) ([]model.BranchOffice, error) {
	query := `
		SELECT id, nombre, codigo, COALESCE(direccion, '')
		FROM branch_offices
		WHERE company_id = $1
	`
	
	rows, err := r.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var branches []model.BranchOffice
	for rows.Next() {
		var id, nombre, codigo, direccion string
		if err := rows.Scan(&id, &nombre, &codigo, &direccion); err != nil {
			return nil, err
		}
		
		branch := model.NewBranchOffice(nombre, codigo, direccion)
		
		pointsOfSale, err := r.getPointsOfSale(ctx, id)
		if err != nil {
			return nil, err
		}
		
		for _, pos := range pointsOfSale {
			branch.AddPointOfSale(pos)
		}
		
		branches = append(branches, branch)
	}
	
	return branches, nil
}

func (r *PostgresCompanyRepository) getPointsOfSale(ctx context.Context, branchOfficeID string) ([]model.PointOfSale, error) {
	query := `SELECT id, nombre, unique_number, '1' as environment FROM cash_registers WHERE branch_office_id = $1`
	
	rows, err := r.db.QueryContext(ctx, query, branchOfficeID)
	if err != nil {
		return []model.PointOfSale{
			model.NewPointOfSale("Caja Principal", "001", model.Environment("PRUEBAS")),
		}, nil
	}
	defer rows.Close()
	
	var pointsOfSale []model.PointOfSale
	for rows.Next() {
		var id, namePOS, uniqueNumber, environment string
		if err := rows.Scan(&id, &namePOS, &uniqueNumber, &environment); err != nil {
			continue
		}
		
		var env model.Environment = model.EnvironmentTest
		if environment == "2" || environment == "PRODUCCION" {
			env = model.EnvironmentProduction
		}
		
		pos := model.NewPointOfSale(namePOS, uniqueNumber, env)
		
		// Obtener tipos de comprobante
		comprobantTypes, _ := r.getComprobantTypes(ctx, id)
		for _, ct := range comprobantTypes {
			pos.AddComprobantType(ct)
		}
		
		pointsOfSale = append(pointsOfSale, pos)
	}
	
	if len(pointsOfSale) == 0 {
		return []model.PointOfSale{
			model.NewPointOfSale("Caja Principal", "001", model.Environment("PRUEBAS")),
		}, nil
	}
	
	return pointsOfSale, nil
}

func (r *PostgresCompanyRepository) getComprobantTypes(ctx context.Context, cashRegisterID string) ([]model.ComprobantType, error) {
	query := `SELECT code, sequential FROM comprobant_types WHERE cash_register_id = $1`
	
	rows, err := r.db.QueryContext(ctx, query, cashRegisterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var comprobantTypes []model.ComprobantType
	for rows.Next() {
		var code string
		var sequential int
		if err := rows.Scan(&code, &sequential); err != nil {
			continue
		}
		ct := model.NewComprobantType(code, sequential)
		comprobantTypes = append(comprobantTypes, ct)
	}
	
	return comprobantTypes, nil
}

func (r *PostgresCompanyRepository) Save(ctx context.Context, company *model.Company) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Insertar Company
	var companyID string
	query := `INSERT INTO companies (ruc, razon_social, nombre_comercial, activo) 
	          VALUES ($1, $2, $3, $4) ON CONFLICT (ruc) DO UPDATE SET razon_social = EXCLUDED.razon_social RETURNING id`
	err = tx.QueryRowContext(ctx, query, 
		company.GetGovIDNumber(), 
		company.GetCompanyName(), 
		company.GetCompanyName(), 
		true,
	).Scan(&companyID)
	if err != nil {
		return err
	}

	// 2. Insertar Branch Office 001
	var branchID string
	queryBranch := `INSERT INTO branch_offices (company_id, codigo, nombre, direccion) 
	                VALUES ($1, $2, $3, $4) ON CONFLICT (company_id, codigo) DO UPDATE SET nombre = EXCLUDED.nombre RETURNING id`
	err = tx.QueryRowContext(ctx, queryBranch, 
		companyID, 
		"001", 
		"Matriz", 
		company.GetAddress(),
	).Scan(&branchID)
	if err != nil {
		return err
	}

	// 3. Insertar Cash Register 001
	var cashRegisterID string
	queryCaja := `INSERT INTO cash_registers (branch_office_id, unique_number, nombre) 
	              VALUES ($1, $2, $3) ON CONFLICT (branch_office_id, unique_number) DO UPDATE SET nombre = EXCLUDED.nombre RETURNING id`
	err = tx.QueryRowContext(ctx, queryCaja, 
		branchID, 
		"001", 
		"Caja Principal",
	).Scan(&cashRegisterID)
	if err != nil {
		return err
	}

	// 4. Insertar Comprobant Types (Factura=01, NotaCredito=04)
	queryComprobant := `INSERT INTO comprobant_types (cash_register_id, code, sequential) 
	                    VALUES ($1, $2, $3) ON CONFLICT (cash_register_id, code) DO NOTHING`
	_, err = tx.ExecContext(ctx, queryComprobant, cashRegisterID, "01", 0)
	if err != nil { return err }
	_, err = tx.ExecContext(ctx, queryComprobant, cashRegisterID, "04", 0)
	if err != nil { return err }

	return tx.Commit()
}

func (r *PostgresCompanyRepository) ExistsByGovID(ctx context.Context, govID string) (bool, error) {
	return false, nil // TODO: Implementar si es necesario
}

func (r *PostgresCompanyRepository) IncrementSequential(ctx context.Context, govID, branchOfficeNumber, pointOfSaleNumber, comprobantCode string) error {
	query := `
		UPDATE comprobant_types 
		SET sequential = sequential + 1 
		WHERE code = $1 
		AND cash_register_id IN (
			SELECT cr.id 
			FROM cash_registers cr
			JOIN branch_offices bo ON cr.branch_office_id = bo.id
			JOIN companies c ON bo.company_id = c.id
			WHERE (c.id::text = $2 OR c.ruc = $2)
			AND bo.codigo = $3
			AND cr.unique_number = $4
		)
	`
	
	result, err := r.db.ExecContext(ctx, query, comprobantCode, govID, branchOfficeNumber, pointOfSaleNumber)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("no comprobant type found to increment")
	}
	
	return nil
}
