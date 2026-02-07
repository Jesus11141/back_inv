package subscription

import "electrodocs/internal/subscription/app/model"

// Data Transfer Object for JSON serialization
type CompanyDTO struct {
	CompanyName          string            `json:"company_name"`
	Address              string            `json:"address"`
	GovIDNumber          string            `json:"gov_id_number"`
	CompanyEmail         string            `json:"company_email"`
	Currency             string            `json:"currency"`
	ObligadoContabilidad bool              `json:"obligado_contabilidad,omitempty"`
	TypeTaxpayer         TypeTaxpayerDTO   `json:"type_taxpayer"`
	BranchOffices        []BranchOfficeDTO `json:"branch_offices"`
}

type TypeTaxpayerDTO struct {
	Name           string `json:"name"`
	Code           string `json:"code"`
	AdditionalInfo string `json:"additional_info"`
}

type BranchOfficeDTO struct {
	TradeName     string           `json:"trade_name"`
	UniqueNumber  string           `json:"unique_number"`
	Address       string           `json:"address"`
	PointsOfSales []PointOfSaleDTO `json:"points_of_sales"`
}

type PointOfSaleDTO struct {
	NamePOS         string              `json:"name_pos"`
	UniqueNumber    string              `json:"unique_number"`
	Environment     string              `json:"environment"`
	ComprobantTypes []ComprobantTypeDTO `json:"comprobant_types"`
}

type ComprobantTypeDTO struct {
	Code       string `json:"code"`
	Sequential int    `json:"sequential"`
}

// Conversion from DTO to Model
func (dto CompanyDTO) ToModel() model.Company {
	company := model.Company{}
	company.SetCompanyName(dto.CompanyName)
	company.SetAddress(dto.Address)
	company.SetGovIDNumber(dto.GovIDNumber)
	company.SetCompanyEmail(dto.CompanyEmail)
	company.SetCurrency(dto.Currency)
	company.SetObligadoContabilidad(dto.ObligadoContabilidad)
	company.SetTypeTaxpayer(dto.TypeTaxpayer.ToModel())
	company.SetBranchOffices(dto.convertBranchOffices())
	return company
}

func (dto TypeTaxpayerDTO) ToModel() model.TypeTaxpayer {
	return model.NewTypeTaxpayer(dto.Name, dto.Code, dto.AdditionalInfo)
}

func (dto BranchOfficeDTO) ToModel() model.BranchOffice {
	branch := model.NewBranchOffice(dto.TradeName, dto.UniqueNumber, dto.Address)
	if dto.PointsOfSales != nil {
		for _, posDTO := range dto.PointsOfSales {
			branch.AddPointOfSale(posDTO.ToModel())
		}
	}
	return branch
}

func (dto PointOfSaleDTO) ToModel() model.PointOfSale {
	env := model.Environment(dto.Environment)
	if env != "PRUEBAS" && env != "PRODUCCION" {
		env = "PRUEBAS" // Default to PRUEBAS if invalid
	}
	pos := model.NewPointOfSale(dto.NamePOS, dto.UniqueNumber, env)
	for _, comprobantDTO := range dto.ComprobantTypes {
		pos.AddComprobantType(comprobantDTO.ToModel())
	}
	return pos
}

func (dto ComprobantTypeDTO) ToModel() model.ComprobantType {
	return model.NewComprobantType(dto.Code, dto.Sequential)
}

// Helper methods for slice conversions
func (dto CompanyDTO) convertBranchOffices() []model.BranchOffice {
	branches := make([]model.BranchOffice, len(dto.BranchOffices))
	for i, branchDTO := range dto.BranchOffices {
		branches[i] = branchDTO.ToModel()
	}
	return branches
}

// Conversion from Model to DTO
func FromModel(company model.Company) CompanyDTO {
	return CompanyDTO{
		CompanyName:          company.GetCompanyName(),
		Address:              company.GetAddress(),
		GovIDNumber:          company.GetGovIDNumber(),
		CompanyEmail:         company.GetCompanyEmail(),
		Currency:             company.GetCurrency(),
		ObligadoContabilidad: company.GetObligadoContabilidad(),
		TypeTaxpayer:         TypeTaxpayerFromModel(company.GetTypeTaxpayer()),
		BranchOffices:        BranchOfficesFromModel(company.GetBranchOffices()),
	}
}

func TypeTaxpayerFromModel(typeTaxpayer model.TypeTaxpayer) TypeTaxpayerDTO {
	return TypeTaxpayerDTO{
		Name:           typeTaxpayer.GetName(),
		Code:           typeTaxpayer.GetCode(),
		AdditionalInfo: typeTaxpayer.GetAdditionalInfo(),
	}
}

func BranchOfficesFromModel(branches []model.BranchOffice) []BranchOfficeDTO {
	dtos := make([]BranchOfficeDTO, len(branches))
	for i, branch := range branches {
		dtos[i] = BranchOfficeFromModel(branch)
	}
	return dtos
}

func BranchOfficeFromModel(branch model.BranchOffice) BranchOfficeDTO {
	return BranchOfficeDTO{
		TradeName:     branch.GetTradeName(),
		UniqueNumber:  branch.GetUniqueNumber(),
		Address:       branch.GetAddress(),
		PointsOfSales: PointsOfSalesFromModel(branch.GetPointsOfSales()),
	}
}

func PointsOfSalesFromModel(points []model.PointOfSale) []PointOfSaleDTO {
	dtos := make([]PointOfSaleDTO, len(points))
	for i, point := range points {
		dtos[i] = PointOfSaleFromModel(point)
	}
	return dtos
}

func PointOfSaleFromModel(point model.PointOfSale) PointOfSaleDTO {
	return PointOfSaleDTO{
		NamePOS:         point.GetNamePOS(),
		UniqueNumber:    point.GetUniqueNumber(),
		Environment:     string(point.GetEnvironment()),
		ComprobantTypes: ComprobantTypesFromModel(point.GetComprobantTypes()),
	}
}

func ComprobantTypesFromModel(comprobants []model.ComprobantType) []ComprobantTypeDTO {
	dtos := make([]ComprobantTypeDTO, len(comprobants))
	for i, comprobant := range comprobants {
		dtos[i] = ComprobantTypeFromModel(comprobant)
	}
	return dtos
}

func ComprobantTypeFromModel(comprobant model.ComprobantType) ComprobantTypeDTO {
	return ComprobantTypeDTO{
		Code:       comprobant.GetCode(),
		Sequential: comprobant.GetSequential(),
	}
}
