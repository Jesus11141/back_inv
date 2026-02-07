package adapters

import (
	"electrodocs/internal/invoice_builder/app/model"
	company_model "electrodocs/internal/subscription/app/model"
	"testing"
	"time"
)

func TestReproduction_RUC_9999999999999(t *testing.T) {
	builder := NewXMLInvoiceBuilder().(*XMLInvoiceBuilder)

	// Setup minimal invoice data
	company := company_model.NewCompanyComplete(
		"comp-1", "Test", "Addr", "1723749501001", "email", "phone", "USD", true,
		company_model.NewTypeTaxpayer("", "", ""), []company_model.BranchOffice{},
	)
	branch := company_model.NewBranchOffice("Branch", "001", "Addr")
	pos := company_model.NewPointOfSale("POS", "001", "1")
	pos.AddComprobantType(company_model.NewComprobantType("01", 1))
	branch.AddPointOfSale(pos)
	posInfo := model.NewPointOfSaleInfo(&company, &branch, &pos)

	// THE PROBLEMATIC INPUT
	client := model.NewClientInfo(
		"client-1", "Consumer", "email", "addr", "phone",
		"RUC",           // Type provided by user
		"9999999999999", // ID provided by user
	)

	// Dummy details
	item := model.NewItem("1", "Item", "Desc", 1, model.NewItemPrice(
		*model.NewSinglePriceDetail(10, 0, 0, 10, 0, 10, nil),
		*model.NewTotalPriceDetail(10, 0, 0, 10, 0, 10, nil),
	))
	details := model.NewOrderDetails("order-1", time.Now(), []model.Item{*item})
	payment := model.NewPaymentInfo([]model.PaymentMethod{})
	totals := model.NewTotals(10, 0, 10, 0, 10, nil)

	invoice := model.NewInvoice(time.Now(), *posInfo, client, *details, *payment, *totals, nil)

	// Convert
	xmlStructure, err := builder.convertToXMLStructure(invoice)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	factura := xmlStructure.(Factura)

	// Check what code is generated
	t.Logf("Generated TipoIdentificacionComprador: %s", factura.InfoFactura.TipoIdentificacionComprador)
	t.Logf("Generated IdentificacionComprador: %s", factura.InfoFactura.IdentificacionComprador)

	// Expectation:
	// It should generate "07" (Consumidor Final) for "9999999999999" even if input type was RUC.

	if factura.InfoFactura.TipoIdentificacionComprador == "07" && factura.InfoFactura.IdentificacionComprador == "9999999999999" {
		t.Log("Confirmed: Correctly forced Consumidor Final (07) for 9999999999999")
	} else {
		t.Errorf("Failed: Expected type 07, got %s", factura.InfoFactura.TipoIdentificacionComprador)
	}
}
