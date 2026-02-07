package adapters

import (
	"context"
	"electrodocs/internal/subscription/app/model"
	"electrodocs/internal/subscription/app/ports"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoCompanyRepository struct {
	client     *mongo.Client
	collection *mongo.Collection
}

type typeTaxpayerDocument struct {
	Name           string `bson:"name"`
	Code           string `bson:"code"`
	AdditionalInfo string `bson:"additional_info"`
}

type comprobantTypeDocument struct {
	Code       string `bson:"code"`
	Sequential int    `bson:"sequential"`
}

type pointOfSaleDocument struct {
	NamePOS         string                   `bson:"name_pos"`
	UniqueNumber    string                   `bson:"number_unique"`
	Environment     string                   `bson:"environment"`
	ComprobantTypes []comprobantTypeDocument `bson:"comprobant_types"`
}

type branchOfficeDocument struct {
	TradeName     string                `bson:"trade_name"`
	UniqueNumber  string                `bson:"unique_number"`
	Address       string                `bson:"address"`
	PointsOfSales []pointOfSaleDocument `bson:"points_of_sales"`
}

type companyDocument struct {
	ID                   string                 `bson:"_id,omitempty"`
	GovID                string                 `bson:"gov_id"`
	Name                 string                 `bson:"name"`
	Email                string                 `bson:"email"`
	Phone                string                 `bson:"phone"`
	Address              string                 `bson:"address"`
	Currency             string                 `bson:"currency"`
	ObligadoContabilidad bool                   `bson:"obligado_contabilidad"`
	TypeTaxpayer         typeTaxpayerDocument   `bson:"type_taxpayer"`
	BranchOffices        []branchOfficeDocument `bson:"branch_offices"`
}

func NewMongoCompanyRepository() ports.CompanyRepository {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// MongoDB Connection
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI environment variable not set")
	}
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal(err)
	}

	dbName := os.Getenv("MONGODB_DATABASE")
	if dbName == "" {
		dbName = "sri_comprobantes"
	}
	collectionName := os.Getenv("MONGODB_COLLECTION")
	if collectionName == "" {
		collectionName = "companies"
	}

	db := mongoClient.Database(dbName)

	return &MongoCompanyRepository{
		collection: db.Collection(collectionName),
		client:     mongoClient,
	}
}

func (r *MongoCompanyRepository) Save(ctx context.Context, company *model.Company) error {
	doc := companyToDocument(company)

	// Usar upsert: si existe lo actualiza, si no existe lo crea
	filter := bson.M{"gov_id": doc.GovID}
	update := bson.M{"$set": doc}
	opts := options.Update().SetUpsert(true)

	_, err := r.collection.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return err
	}

	return nil
}

func (r *MongoCompanyRepository) FindByGovID(ctx context.Context, govID string) (*model.Company, error) {
	var doc companyDocument
	// Find all documents
	err := r.collection.FindOne(ctx, bson.M{"gov_id": govID}).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	if disconnectErr := r.client.Disconnect(context.Background()); disconnectErr != nil {
		log.Printf("Warning: failed to disconnect MongoDB client: %v", disconnectErr)
	}
	return documentToCompany(doc), nil
}

func (r *MongoCompanyRepository) ExistsByGovID(ctx context.Context, govID string) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"gov_id": govID})
	return count > 0, err
}

func companyToDocument(company *model.Company) companyDocument {
	branchOfficeDocs := []branchOfficeDocument{}
	for _, bo := range company.GetBranchOffices() {
		branchOfficeDocs = append(branchOfficeDocs, branchOfficeDocument{
			TradeName:     bo.GetTradeName(),
			UniqueNumber:  bo.GetUniqueNumber(),
			Address:       bo.GetAddress(),
			PointsOfSales: pointOfSalesToDocuments(bo.GetPointsOfSales()),
		})
	}

	tt := company.GetTypeTaxpayer()
	typeTaxpayerDoc := typeTaxpayerDocument{
		Name:           tt.GetName(),
		Code:           tt.GetCode(),
		AdditionalInfo: tt.GetAdditionalInfo(),
	}

	return companyDocument{
		ID:                   company.GetID(),
		GovID:                company.GetGovIDNumber(),
		Name:                 company.GetCompanyName(),
		Email:                company.GetCompanyEmail(),
		Phone:                company.GetCompanyPhone(),
		Address:              company.GetAddress(),
		Currency:             company.GetCurrency(),
		ObligadoContabilidad: company.GetObligadoContabilidad(),
		TypeTaxpayer:         typeTaxpayerDoc,
		BranchOffices:        branchOfficeDocs,
	}
}

// pointOfSalesToDocuments converts a slice of domain model PointOfSale objects
// into their corresponding MongoDB document representations.
//
// This function iterates through each PointOfSale in the input slice and transforms
// it into a pointOfSaleDocument structure suitable for MongoDB persistence. It also
// converts all associated ComprobantType objects for each point of sale.
//
// Parameters:
//   - points: A slice of model.PointOfSale domain objects to be converted into
//     MongoDB document format.
//
// Returns:
//   - A slice of pointOfSaleDocument structs containing the converted data,
//     ready for MongoDB storage. The returned slice has the same length as
//     the input slice.
func pointOfSalesToDocuments(points []model.PointOfSale) []pointOfSaleDocument {
	docs := make([]pointOfSaleDocument, len(points))
	for i, pos := range points {
		comprobantTypes := make([]comprobantTypeDocument, len(pos.GetComprobantTypes()))
		for j, ct := range pos.GetComprobantTypes() {
			comprobantTypes[j] = comprobantTypeDocument{
				Code:       ct.GetCode(),
				Sequential: ct.GetSequential(),
			}
		}
		docs[i] = pointOfSaleDocument{
			NamePOS:         pos.GetNamePOS(),
			UniqueNumber:    pos.GetUniqueNumber(),
			Environment:     string(pos.GetEnvironment()),
			ComprobantTypes: comprobantTypes,
		}
	}
	return docs
}

func documentToCompany(doc companyDocument) *model.Company {
	// Create TypeTaxpayer first
	typeTaxpayer := model.NewTypeTaxpayer(doc.TypeTaxpayer.Name, doc.TypeTaxpayer.Code, doc.TypeTaxpayer.AdditionalInfo)

	// Create branch offices
	branchOffices := []model.BranchOffice{}
	for _, boDoc := range doc.BranchOffices {
		bo := model.NewBranchOffice(boDoc.TradeName, boDoc.UniqueNumber, boDoc.Address)
		for _, posDoc := range boDoc.PointsOfSales {
			pos := model.NewPointOfSale(posDoc.NamePOS, posDoc.UniqueNumber, model.Environment(posDoc.Environment))
			for _, ctDoc := range posDoc.ComprobantTypes {
				ct := model.NewComprobantType(ctDoc.Code, ctDoc.Sequential)
				pos.AddComprobantType(ct)
			}
			bo.AddPointOfSale(pos)
		}
		branchOffices = append(branchOffices, bo)
	}

	// Use the updated constructor with all parameters
	company := model.NewCompanyComplete(
		doc.ID,                   // id
		doc.Name,                 // name
		doc.Address,              // address
		doc.GovID,                // govIDNumber
		doc.Email,                // companyEmail
		doc.Phone,                // phone
		doc.Currency,             // currency
		doc.ObligadoContabilidad, // obligadoContabilidad
		typeTaxpayer,             // typeTaxpayer
		branchOffices,            // branchOffices
	)

	return &company
}

// IncrementSequential atomically increments the sequential number for a specific comprobant type
func (r *MongoCompanyRepository) IncrementSequential(
	ctx context.Context,
	govID string,
	branchOfficeNumber string,
	pointOfSaleNumber string,
	comprobantCode string,
) error {
	// Filter to find the company and nested documents
	filter := bson.M{
		"gov_id": govID,
	}

	// Update using $inc with array filters to target the specific nested document
	update := bson.M{
		"$inc": bson.M{
			"branch_offices.$[branch].points_of_sales.$[pos].comprobant_types.$[comp].sequential": 1,
		},
	}

	// Array filters to match the specific branch, point of sale, and comprobant type
	arrayFilters := options.Update().SetArrayFilters(options.ArrayFilters{
		Filters: []interface{}{
			bson.M{"branch.unique_number": branchOfficeNumber},
			bson.M{"pos.number_unique": pointOfSaleNumber},
			bson.M{"comp.code": comprobantCode},
		},
	})

	result, err := r.collection.UpdateOne(ctx, filter, update, arrayFilters)
	if err != nil {
		return fmt.Errorf("failed to increment sequential: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("no matching document found for govID: %s, branch: %s, pos: %s, comprobant: %s",
			govID, branchOfficeNumber, pointOfSaleNumber, comprobantCode)
	}

	return nil
}
