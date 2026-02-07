package adapters

import (
	"context"
	"electrodocs/internal/invoice_builder/adapters/sri"
	"electrodocs/internal/invoice_builder/app/config"
	"electrodocs/internal/invoice_builder/app/model"
	"electrodocs/internal/invoice_builder/app/ports"
	"encoding/xml"
	"fmt"
	"strconv"
)

type XMLInvoiceBuilder struct {
	codeMapper *config.SRICodeMapper
}

func NewXMLInvoiceBuilder() ports.InvoiceBuilder {
	return &XMLInvoiceBuilder{
		codeMapper: config.NewSRICodeMapper(),
	}
}

func (b *XMLInvoiceBuilder) GetFormat() ports.OutputFormat {
	return ports.OutputFormatXML
}

func (b *XMLInvoiceBuilder) Build(ctx context.Context, invoice *model.Invoice) ([]byte, error) {
	xmlStructure, err := b.convertToXMLStructure(invoice)
	if err != nil {
		return nil, fmt.Errorf("failed to convert invoice to XML structure: %w", err)
	}

	// Extract and set the access key on the invoice
	if factura, ok := xmlStructure.(Factura); ok {
		invoice.SetAccessKey(factura.InfoTributaria.ClaveAcceso)
	}

	content, err := xml.MarshalIndent(xmlStructure, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal invoice to XML: %w", err)
	}

	// Add XML header
	xmlHeader := []byte(xml.Header)
	return append(xmlHeader, content...), nil
}

func (b *XMLInvoiceBuilder) convertToXMLStructure(invoice *model.Invoice) (interface{}, error) {
	pointOfSale := invoice.GetPointOfSaleInfo()
	client := invoice.GetClient()
	details := invoice.GetDetails()
	totals := invoice.GetTotals()
	payments := invoice.GetPayments()

	sequential := pointOfSale.GetPointOfSale().GetComprobantTypeByCode("01").GetSequential()
	fmt.Printf("[XML_BUILDER] Sequential from DB: %d\n", sequential)
	sequentialStr := fmt.Sprintf("%09d", sequential)

	environment := pointOfSale.GetPointOfSale().GetEnvironment()
	fmt.Printf("[XML_BUILDER] Environment from DB: '%s'\n", environment)
	environmentCode := "1" // 1=PRUEBAS, 2=PRODUCCION
	if environment == "PRODUCCION" {
		environmentCode = "2"
		fmt.Printf("[XML_BUILDER] Setting environment code to 2 (PRODUCCION)\n")
	} else {
		fmt.Printf("[XML_BUILDER] Setting environment code to 1 (PRUEBAS)\n")
	}

	return Factura{
		ID:      "comprobante",
		Version: "1.1.0",
		InfoTributaria: InfoTributaria{
			Ambiente:        environmentCode,
			TipoEmision:     "1",
			RazonSocial:     pointOfSale.GetCompanyName(),
			NombreComercial: pointOfSale.GetCompanyName(),
			Ruc:             pointOfSale.GetRUC(),
			ClaveAcceso:     b.generateAccessKey(invoice),
			CodDoc:          "01",
			Estab:           b.getEstablishmentCode(pointOfSale),
			PtoEmi:          b.getEmissionPointCode(pointOfSale),
			Secuencial:      sequentialStr,
			DirMatriz:       pointOfSale.GetAddress(),
		},
		InfoFactura: InfoFactura{
			FechaEmision:       func() string {
				txDate := invoice.GetTransactionDate()
				// Convertir a zona horaria local
				localDate := txDate.Local()
				fmt.Printf("[XML_BUILDER] Transaction date UTC: %v\n", txDate)
				fmt.Printf("[XML_BUILDER] Transaction date Local: %v\n", localDate)
				formatted := localDate.Format("02/01/2006")
				fmt.Printf("[XML_BUILDER] Formatted date: %s\n", formatted)
				return formatted
			}(),
			DirEstablecimiento: pointOfSale.GetAddress(),
			// ContribuyenteEspecial:       "12345", TODO cuando sea obligatorio
			ObligadoContabilidad:        pointOfSale.GetCompany().GetObligadoContabilidadString(),
			TipoIdentificacionComprador: client.GetGovIdType(),
			RazonSocialComprador:        client.GetName(),
			IdentificacionComprador:     client.GetGovIdNumber(),
			TotalSinImpuestos:           b.formatMonetaryValue(totals.GetSubtotalWithoutTaxes()),
			TotalDescuento:              b.formatMonetaryValue(totals.GetDiscountsValue()),
			TotalConImpuestos:           b.convertTaxesToXML(totals.GetTaxes()),
			Propina:                     b.formatMonetaryValue(0),
			ImporteTotal:                b.formatMonetaryValue(totals.GetTotal()),
			Moneda:                      b.getCurrency(&payments),
			Pagos:                       b.convertPaymentsToXML(&payments), // Pass address of payments
		},
		Detalles:      b.convertItemsToXML(details.GetItems()),
		InfoAdicional: b.convertAdditionalDataToXML(invoice.GetAdditionalData()),
	}, nil
}

func (b *XMLInvoiceBuilder) convertTaxesToXML(taxes []model.Tax) []TotalImpuesto {
	result := make([]TotalImpuesto, len(taxes))
	for i, tax := range taxes {
		codigo, codigoPorcentaje := b.codeMapper.GetTaxCodes(tax.GetTaxPercentage())
		result[i] = TotalImpuesto{
			Codigo:           codigo,
			CodigoPorcentaje: codigoPorcentaje,
			BaseImponible:    b.formatMonetaryValue(tax.GetBaseAmount()),
			Valor:            b.formatMonetaryValue(tax.GetTotalTaxValue()),
		}
	}
	return result
}

func (b *XMLInvoiceBuilder) convertItemsToXML(items []model.Item) []Detalle {
	result := make([]Detalle, len(items))
	for i, item := range items {
		itemPrice := item.GetItemPrice()
		singlePrice := itemPrice.GetSinglePriceDetail()
		totalPrice := itemPrice.GetTotalPriceDetail()
		itemCode := item.GetCode()
		if len(itemCode) > 25 {
			itemCode = itemCode[:25]
		}
		result[i] = Detalle{
			CodigoPrincipal:        itemCode,
			CodigoAuxiliar:         itemCode,
			Descripcion:            item.GetName(),
			Cantidad:               b.formatMonetaryValue(float64(item.GetQuantity())),
			PrecioUnitario:         b.formatMonetaryValue((&singlePrice).GetSubtotalWithoutTaxes()),
			Descuento:              b.formatMonetaryValue((&singlePrice).GetDiscountsValue()),
			PrecioTotalSinImpuesto: b.formatMonetaryValue((&totalPrice).GetSubtotalWithoutTaxes()),
			Impuestos:              b.convertItemTaxesToXML((&singlePrice).GetTaxes()),
		}
	}
	return result
}

func (b *XMLInvoiceBuilder) convertItemTaxesToXML(taxes []model.Tax) []Impuesto {
	result := make([]Impuesto, len(taxes))
	for i, tax := range taxes {
		codigo, codigoPorcentaje := b.codeMapper.GetTaxCodes(tax.GetTaxPercentage())
		result[i] = Impuesto{
			Codigo:           codigo,
			CodigoPorcentaje: codigoPorcentaje,
			Tarifa:           b.formatMonetaryValue(tax.GetTaxPercentage()),
			BaseImponible:    b.formatMonetaryValue(tax.GetBaseAmount()),
			Valor:            b.formatMonetaryValue(tax.GetTotalTaxValue()),
		}
	}
	return result
}

func (b *XMLInvoiceBuilder) convertAdditionalDataToXML(additionalData []model.AdditionalData) *InfoAdicional {
	if len(additionalData) == 0 {
		return nil
	}
	result := make([]CampoAdicional, len(additionalData))
	for i, data := range additionalData {
		result[i] = CampoAdicional{
			Nombre: data.GetKey(),
			Value:  data.GetValue(),
		}
	}
	return &InfoAdicional{CampoAdicional: result}
}

func (b *XMLInvoiceBuilder) convertPaymentsToXML(payments *model.PaymentInfo) []Pago {
	paymentMethods := payments.GetPaymentMethods()
	result := make([]Pago, len(paymentMethods))

	for i, method := range paymentMethods {
		result[i] = Pago{
			FormaPago: b.mapPaymentMethodCode(method.GetMethod()),
			Total:     b.formatMonetaryValue(method.GetAmount()),
		}
	}

	return result
}

func (b *XMLInvoiceBuilder) mapPaymentMethodCode(transactionType string) string {
	paymentCodeMap := map[string]string{
		"OTROS CON UTILIZACIÓN DEL SISTEMA FINANCIERO": "01",
		"SIN UTILIZACION DEL SISTEMA FINANCIERO":       "01",
		"TARJETA DE CREDITO":                           "19",
		"TARJETA DE DEBITO":                            "16",
	}

	if code, exists := paymentCodeMap[transactionType]; exists {
		return code
	}

	// Default to "01" if not found
	return "01"
}

func (b *XMLInvoiceBuilder) generateAccessKey(invoice *model.Invoice) string {
	pointOfSaleInfo := invoice.GetPointOfSaleInfo()

	ruc := pointOfSaleInfo.GetRUC()

	environment := pointOfSaleInfo.GetPointOfSale().GetEnvironment()
	environmentCode := "1" // 1=PRUEBAS, 2=PRODUCCION
	if environment == "PRODUCCION" {
		environmentCode = "2"
	}
	
	branchOfficeUniqueNumber := pointOfSaleInfo.GetBranchOffice().GetUniqueNumber()
	posUniqueNumber := pointOfSaleInfo.GetPointOfSale().GetUniqueNumber()
	sequential := pointOfSaleInfo.GetPointOfSale().GetComprobantTypeByCode("01").GetSequential()
	sequentialStr := strconv.Itoa(sequential)

	// Usar fecha local en lugar de UTC
	localDate := invoice.GetTransactionDate().Local()

	return sri.GenerateAccessKey(
		localDate,
		"01",
		ruc,
		environmentCode,
		branchOfficeUniqueNumber,
		posUniqueNumber,
		sequentialStr,
		"1",
	)
}

func (b *XMLInvoiceBuilder) getEstablishmentCode(pointOfSaleInfo model.PointOfSaleInfo) string {
	return pointOfSaleInfo.GetBranchOffice().GetUniqueNumber()
}

func (b *XMLInvoiceBuilder) getEmissionPointCode(pointOfSaleInfo model.PointOfSaleInfo) string {
	return pointOfSaleInfo.GetPointOfSale().GetUniqueNumber()
}

// getCurrency extracts currency from payment info and maps to SRI format
func (b *XMLInvoiceBuilder) getCurrency(payments *model.PaymentInfo) string {
	methods := payments.GetPaymentMethods()
	if len(methods) > 0 {
		// Get currency from first payment method details
		if currencyCode, exists := methods[0].GetDetails()["currency_code"]; exists {
			return b.codeMapper.GetCurrencyName(currencyCode)
		}
	}
	// Default to DOLAR if not found
	return "DOLAR"
}

// formatMonetaryValue formats a float64 value to a string with 2 decimal places
func (b *XMLInvoiceBuilder) formatMonetaryValue(value float64) string {
	return fmt.Sprintf("%.2f", value)
}
