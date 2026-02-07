package service

import (
	"context"
	"electrodocs/internal/invoice_builder/app/model"
	"electrodocs/internal/invoice_builder/app/ports"
	company_model "electrodocs/internal/subscription/app/model"
	"errors"
	"testing"
	"time"
)

// Mock implementations
type mockFileStorage struct {
	storeFunc func(ctx context.Context, fileName string, content []byte) (string, error)
}

func (m *mockFileStorage) Store(ctx context.Context, fileName string, content []byte) (string, error) {
	if m.storeFunc != nil {
		return m.storeFunc(ctx, fileName, content)
	}
	return "https://storage.example.com/" + fileName, nil
}

type mockInvoiceBuilder struct {
	buildFunc func(ctx context.Context, invoice *model.Invoice) ([]byte, error)
}

func (m *mockInvoiceBuilder) Build(ctx context.Context, invoice *model.Invoice) ([]byte, error) {
	if m.buildFunc != nil {
		return m.buildFunc(ctx, invoice)
	}
	return []byte("mock invoice content"), nil
}

func (m *mockInvoiceBuilder) GetFormat() ports.OutputFormat {
	return ports.OutputFormatXML
}

type mockCompanyRepository struct {
	incrementSequentialFunc func(ctx context.Context, govID, branchOfficeNumber, pointOfSaleNumber, comprobantCode string) error
	incrementCalled         bool
	lastGovID               string
	lastBranchOffice        string
	lastPointOfSale         string
	lastComprobantCode      string
}

func (m *mockCompanyRepository) IncrementSequential(ctx context.Context, govID, branchOfficeNumber, pointOfSaleNumber, comprobantCode string) error {
	m.incrementCalled = true
	m.lastGovID = govID
	m.lastBranchOffice = branchOfficeNumber
	m.lastPointOfSale = pointOfSaleNumber
	m.lastComprobantCode = comprobantCode

	if m.incrementSequentialFunc != nil {
		return m.incrementSequentialFunc(ctx, govID, branchOfficeNumber, pointOfSaleNumber, comprobantCode)
	}
	return nil
}

func (m *mockCompanyRepository) Save(ctx context.Context, company *company_model.Company) error {
	return nil
}

func (m *mockCompanyRepository) FindByGovID(ctx context.Context, govID string) (*company_model.Company, error) {
	return nil, nil
}

func (m *mockCompanyRepository) ExistsByGovID(ctx context.Context, govID string) (bool, error) {
	return false, nil
}

func TestInvoiceService_GenerateInvoice_IncrementsSequential(t *testing.T) {
	// Setup mocks
	mockStorage := &mockFileStorage{}
	mockBuilder := &mockInvoiceBuilder{}
	mockRepo := &mockCompanyRepository{}

	service := NewInvoiceService(mockStorage, mockBuilder, mockRepo)

	// Create test invoice
	company := company_model.NewCompany("Test Company", "Address", "1723749501001", "test@test.com", "0999999999")
	branchOffice := company_model.NewBranchOffice("Branch 1", "001", "Address 1")
	pointOfSale := company_model.NewPointOfSale("POS 1", "002", company_model.Environment("1"))
	comprobantType := company_model.NewComprobantType("01", 3)
	pointOfSale.AddComprobantType(comprobantType)
	branchOffice.AddPointOfSale(pointOfSale)

	pointOfSaleInfo := model.NewPointOfSaleInfo(&company, &branchOffice, &pointOfSale)
	clientInfo := model.NewClientInfo("client-1", "John Doe", "john@test.com", "Address", "0999999999", "CI", "1234567890")

	orderDetails := model.NewOrderDetails("order-1", time.Now(), []model.Item{})
	paymentInfo := model.NewPaymentInfo([]model.PaymentMethod{})
	totals := model.NewTotals(0, 0, 0, 0, 0, []model.Tax{})

	invoice := model.NewInvoice(
		time.Now(),
		*pointOfSaleInfo,
		clientInfo,
		*orderDetails,
		*paymentInfo,
		*totals,
		[]model.AdditionalData{},
	)

	documentLocation := model.FileLocation{}
	documentLocation.SetURL("test/invoice.xml")

	// Execute
	ctx := context.Background()
	_, err := service.GenerateInvoice(ctx, invoice, documentLocation, ports.OutputFormatXML)

	// Verify
	if err != nil {
		t.Fatalf("GenerateInvoice failed: %v", err)
	}

	if !mockRepo.incrementCalled {
		t.Error("IncrementSequential was not called")
	}

	if mockRepo.lastGovID != "1723749501001" {
		t.Errorf("IncrementSequential called with wrong govID: got %v, want 1723749501001", mockRepo.lastGovID)
	}

	if mockRepo.lastBranchOffice != "001" {
		t.Errorf("IncrementSequential called with wrong branchOffice: got %v, want 001", mockRepo.lastBranchOffice)
	}

	if mockRepo.lastPointOfSale != "002" {
		t.Errorf("IncrementSequential called with wrong pointOfSale: got %v, want 002", mockRepo.lastPointOfSale)
	}

	if mockRepo.lastComprobantCode != "01" {
		t.Errorf("IncrementSequential called with wrong comprobantCode: got %v, want 01", mockRepo.lastComprobantCode)
	}
}

func TestInvoiceService_GenerateInvoice_ContinuesOnIncrementError(t *testing.T) {
	// Setup mocks
	mockStorage := &mockFileStorage{}
	mockBuilder := &mockInvoiceBuilder{}
	mockRepo := &mockCompanyRepository{
		incrementSequentialFunc: func(ctx context.Context, govID, branchOfficeNumber, pointOfSaleNumber, comprobantCode string) error {
			return errors.New("database error")
		},
	}

	service := NewInvoiceService(mockStorage, mockBuilder, mockRepo)

	// Create minimal test invoice
	company := company_model.NewCompany("Test", "Addr", "1234567890001", "test@test.com", "099999")
	branchOffice := company_model.NewBranchOffice("Branch", "001", "Addr")
	pointOfSale := company_model.NewPointOfSale("POS", "002", "1")
	pointOfSale.AddComprobantType(company_model.NewComprobantType("01", 1))
	branchOffice.AddPointOfSale(pointOfSale)

	pointOfSaleInfo := model.NewPointOfSaleInfo(&company, &branchOffice, &pointOfSale)
	clientInfo := model.NewClientInfo("c1", "John", "j@test.com", "A", "099", "CI", "123")
	orderDetails := model.NewOrderDetails("o1", time.Now(), []model.Item{})
	paymentInfo := model.NewPaymentInfo([]model.PaymentMethod{})
	totals := model.NewTotals(0, 0, 0, 0, 0, []model.Tax{})

	invoice := model.NewInvoice(time.Now(), *pointOfSaleInfo, clientInfo, *orderDetails, *paymentInfo, *totals, []model.AdditionalData{})

	documentLocation := model.FileLocation{}
	documentLocation.SetURL("test/invoice.xml")

	// Execute
	ctx := context.Background()
	url, err := service.GenerateInvoice(ctx, invoice, documentLocation, ports.OutputFormatXML)

	// Verify - should NOT fail even though increment failed
	if err != nil {
		t.Errorf("GenerateInvoice should not fail when increment fails: %v", err)
	}

	if url == "" {
		t.Error("GenerateInvoice should return URL even when increment fails")
	}

	if !mockRepo.incrementCalled {
		t.Error("IncrementSequential should have been called")
	}
}
