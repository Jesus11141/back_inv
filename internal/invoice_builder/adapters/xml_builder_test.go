package adapters

import (
	"electrodocs/internal/invoice_builder/app/model"
	company_model "electrodocs/internal/subscription/app/model"
	"testing"
	"time"
)

func TestXMLInvoiceBuilder_ConvertTaxesToXML(t *testing.T) {
	builder := NewXMLInvoiceBuilder().(*XMLInvoiceBuilder)

	tests := []struct {
		name              string
		taxPercentage     float64
		expectedCodigo    string
		expectedCodigoPct string
	}{
		{
			name:              "IVA 0%",
			taxPercentage:     0.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "0",
		},
		{
			name:              "IVA 5%",
			taxPercentage:     5.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "5",
		},
		{
			name:              "IVA 15%",
			taxPercentage:     15.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taxes := []model.Tax{
				*model.NewTax("IVA", "iva123", tt.taxPercentage, 0.15, 1.00),
			}

			result := builder.convertTaxesToXML(taxes)

			if len(result) != 1 {
				t.Fatalf("Expected 1 tax, got %d", len(result))
			}

			if result[0].Codigo != tt.expectedCodigo {
				t.Errorf("Codigo = %v, want %v", result[0].Codigo, tt.expectedCodigo)
			}

			if result[0].CodigoPorcentaje != tt.expectedCodigoPct {
				t.Errorf("CodigoPorcentaje = %v, want %v", result[0].CodigoPorcentaje, tt.expectedCodigoPct)
			}
		})
	}
}

func TestXMLInvoiceBuilder_ConvertItemTaxesToXML(t *testing.T) {
	builder := NewXMLInvoiceBuilder().(*XMLInvoiceBuilder)

	tests := []struct {
		name              string
		taxPercentage     float64
		expectedCodigo    string
		expectedCodigoPct string
	}{
		{
			name:              "IVA 0%",
			taxPercentage:     0.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "0",
		},
		{
			name:              "IVA 15%",
			taxPercentage:     15.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taxes := []model.Tax{
				*model.NewTax("IVA", "iva123", tt.taxPercentage, 0.15, 1.00),
			}

			result := builder.convertItemTaxesToXML(taxes)

			if len(result) != 1 {
				t.Fatalf("Expected 1 tax, got %d", len(result))
			}

			if result[0].Codigo != tt.expectedCodigo {
				t.Errorf("Codigo = %v, want %v", result[0].Codigo, tt.expectedCodigo)
			}

			if result[0].CodigoPorcentaje != tt.expectedCodigoPct {
				t.Errorf("CodigoPorcentaje = %v, want %v", result[0].CodigoPorcentaje, tt.expectedCodigoPct)
			}

			// Verify tarifa matches the percentage
			expectedTarifa := builder.formatMonetaryValue(tt.taxPercentage)
			if result[0].Tarifa != expectedTarifa {
				t.Errorf("Tarifa = %v, want %v", result[0].Tarifa, expectedTarifa)
			}
		})
	}
}

func TestXMLInvoiceBuilder_GetCurrency(t *testing.T) {
	builder := NewXMLInvoiceBuilder().(*XMLInvoiceBuilder)

	tests := []struct {
		name             string
		currencyCode     string
		expectedCurrency string
	}{
		{
			name:             "USD to DOLAR",
			currencyCode:     "USD",
			expectedCurrency: "DOLAR",
		},
		{
			name:             "DOLAR stays DOLAR",
			currencyCode:     "DOLAR",
			expectedCurrency: "DOLAR",
		},
		{
			name:             "EUR to EURO",
			currencyCode:     "EUR",
			expectedCurrency: "EURO",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create payment method with currency code
			details := map[string]string{
				"currency_code": tt.currencyCode,
			}
			paymentMethod := model.NewPaymentMethod("CASH", 10.0, details)
			paymentInfo := model.NewPaymentInfo([]model.PaymentMethod{*paymentMethod})

			currency := builder.getCurrency(paymentInfo)

			if currency != tt.expectedCurrency {
				t.Errorf("getCurrency() = %v, want %v", currency, tt.expectedCurrency)
			}
		})
	}
}

func TestXMLInvoiceBuilder_GetCurrency_NoCurrencyCode(t *testing.T) {
	builder := NewXMLInvoiceBuilder().(*XMLInvoiceBuilder)

	// Create payment method without currency code
	details := map[string]string{}
	paymentMethod := model.NewPaymentMethod("CASH", 10.0, details)
	paymentInfo := model.NewPaymentInfo([]model.PaymentMethod{*paymentMethod})

	currency := builder.getCurrency(paymentInfo)

	// Should default to DOLAR
	if currency != "DOLAR" {
		t.Errorf("getCurrency() without currency code = %v, want DOLAR", currency)
	}
}

func TestXMLInvoiceBuilder_GetCurrency_NoPaymentMethods(t *testing.T) {
	builder := NewXMLInvoiceBuilder().(*XMLInvoiceBuilder)

	// Create payment info with no methods
	paymentInfo := model.NewPaymentInfo([]model.PaymentMethod{})

	currency := builder.getCurrency(paymentInfo)

	// Should default to DOLAR
	if currency != "DOLAR" {
		t.Errorf("getCurrency() with no payment methods = %v, want DOLAR", currency)
	}
}

func TestXMLInvoiceBuilder_ConvertToXMLStructure_DynamicFields(t *testing.T) {
	builder := NewXMLInvoiceBuilder().(*XMLInvoiceBuilder)

	// Create a company with specific settings
	company := company_model.NewCompanyComplete(
		"comp-123",
		"Test Company",
		"Main Address",
		"1723749501001",
		"test@company.com",
		"0999999999",
		"USD",
		true, // obligadoContabilidad = true
		company_model.NewTypeTaxpayer("", "", ""),
		[]company_model.BranchOffice{},
	)

	// Create branch office and point of sale
	branchOffice := company_model.NewBranchOffice("Branch 1", "001", "Address 1")
	pointOfSale := company_model.NewPointOfSale("POS 1", "002", company_model.Environment("1"))
	comprobantType := company_model.NewComprobantType("01", 1)
	pointOfSale.AddComprobantType(comprobantType)
	branchOffice.AddPointOfSale(pointOfSale)

	// Create invoice components
	pointOfSaleInfo := model.NewPointOfSaleInfo(&company, &branchOffice, &pointOfSale)
	clientInfo := model.NewClientInfo("client-1", "John Doe", "john@test.com", "Address", "0999999999", "CI", "1234567890")

	// Create item with 15% tax
	tax := model.NewTax("IVA 15%", "iva123", 15.0, 0.15, 1.00)
	singlePrice := model.NewSinglePriceDetail(1.00, 0, 0, 1.00, 0.15, 1.15, []model.Tax{*tax})
	totalPrice := model.NewTotalPriceDetail(1.00, 0, 0, 1.00, 0.15, 1.15, []model.Tax{*tax})
	itemPrice := model.NewItemPrice(*singlePrice, *totalPrice)
	item := model.NewItem("item-1", "Test Item", "Description", 1, itemPrice)

	orderDetails := model.NewOrderDetails("order-1", time.Now(), []model.Item{*item})

	// Create payment with USD currency
	paymentDetails := map[string]string{
		"currency_code": "USD",
	}
	paymentMethod := model.NewPaymentMethod("CASH", 1.15, paymentDetails)
	paymentInfo := model.NewPaymentInfo([]model.PaymentMethod{*paymentMethod})

	totals := model.NewTotals(1.00, 0, 1.00, 0.15, 1.15, []model.Tax{*tax})

	invoice := model.NewInvoice(
		time.Now(),
		*pointOfSaleInfo,
		clientInfo,
		*orderDetails,
		*paymentInfo,
		*totals,
		[]model.AdditionalData{},
	)

	// Convert to XML structure
	xmlStructure, err := builder.convertToXMLStructure(invoice)
	if err != nil {
		t.Fatalf("convertToXMLStructure() returned error: %v", err)
	}
	factura, ok := xmlStructure.(Factura)
	if !ok {
		t.Fatal("Failed to convert to Factura type")
	}

	// Verify dynamic fields
	t.Run("ObligadoContabilidad from company", func(t *testing.T) {
		if factura.InfoFactura.ObligadoContabilidad != "SI" {
			t.Errorf("ObligadoContabilidad = %v, want SI", factura.InfoFactura.ObligadoContabilidad)
		}
	})

	t.Run("TipoIdentificacionComprador from client", func(t *testing.T) {
		// CI should map to "05"
		if factura.InfoFactura.TipoIdentificacionComprador != "05" {
			t.Errorf("TipoIdentificacionComprador = %v, want 05", factura.InfoFactura.TipoIdentificacionComprador)
		}
	})

	t.Run("Moneda from payment", func(t *testing.T) {
		// USD should map to "DOLAR"
		if factura.InfoFactura.Moneda != "DOLAR" {
			t.Errorf("Moneda = %v, want DOLAR", factura.InfoFactura.Moneda)
		}
	})

	t.Run("Tax codes from percentage", func(t *testing.T) {
		if len(factura.InfoFactura.TotalConImpuestos) == 0 {
			t.Fatal("No taxes in InfoFactura")
		}

		// 15% should map to codigo="2", codigoPorcentaje="4"
		if factura.InfoFactura.TotalConImpuestos[0].Codigo != "2" {
			t.Errorf("Tax Codigo = %v, want 2", factura.InfoFactura.TotalConImpuestos[0].Codigo)
		}

		if factura.InfoFactura.TotalConImpuestos[0].CodigoPorcentaje != "4" {
			t.Errorf("Tax CodigoPorcentaje = %v, want 4", factura.InfoFactura.TotalConImpuestos[0].CodigoPorcentaje)
		}
	})
}

func TestNewXMLInvoiceBuilder(t *testing.T) {
	builder := NewXMLInvoiceBuilder()

	if builder == nil {
		t.Fatal("NewXMLInvoiceBuilder() returned nil")
	}

	xmlBuilder, ok := builder.(*XMLInvoiceBuilder)
	if !ok {
		t.Fatal("NewXMLInvoiceBuilder() did not return *XMLInvoiceBuilder")
	}

	if xmlBuilder.codeMapper == nil {
		t.Error("codeMapper is nil")
	}
}
