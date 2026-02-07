package adapters

import (
	"bytes"
	"context"
	"electrodocs/internal/invoice_builder/app/model"
	"electrodocs/internal/invoice_builder/app/ports"
	"fmt"
	"strings"

	"codeberg.org/go-pdf/fpdf"
)

type PDFInvoiceBuilder struct{}

func NewPDFInvoiceBuilder() ports.InvoiceBuilder {
	return &PDFInvoiceBuilder{}
}

func (b *PDFInvoiceBuilder) GetFormat() ports.OutputFormat {
	return ports.OutputFormatPDF
}

func (b *PDFInvoiceBuilder) Build(ctx context.Context, invoice *model.Invoice) ([]byte, error) {
	// Create new PDF document
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Set default font
	pdf.SetFont("Arial", "", 12)

	// Build invoice content
	b.addCompanyHeader(pdf, invoice)
	b.addInvoiceDetails(pdf, invoice)
	b.addCustomerInfo(pdf, invoice)
	b.addItemsTable(pdf, invoice)
	b.addTotals(pdf, invoice)
	b.addFooter(pdf, invoice)

	// Check for errors
	if err := pdf.Error(); err != nil {
		return nil, fmt.Errorf("PDF generation error: %w", err)
	}

	// Output to buffer
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	return buf.Bytes(), nil
}

func (b *PDFInvoiceBuilder) addCompanyHeader(pdf *fpdf.Fpdf, invoice *model.Invoice) {
	pointOfSale := invoice.GetPointOfSaleInfo()
	if pointOfSale.GetCompanyName() == "" {
		pdf.SetFont("Arial", "", 10)
		pdf.Cell(0, 6, "Error: Point of Sale information missing")
		pdf.Ln(10)
		return
	}

	// --- CUADRO IZQUIERDO: Información de la Empresa ---
	box1X, box1Y, box1W, box1H := 10.0, pdf.GetY(), 95.0, 65.0
	pdf.Rect(box1X, box1Y, box1W, box1H, "D")

	// Company name
	pdf.SetXY(box1X+2, box1Y+3)
	pdf.SetFont("Arial", "B", 10)
	companyName := pointOfSale.GetCompanyName()
	if companyName == "" {
		companyName = "[NOMBRE DE EMPRESA - CONSULTAR BD]"
	}
	pdf.Cell(box1W-4, 4, b.cleanText(companyName))

	// Company details
	pdf.SetFont("Arial", "", 8)
	ruc := pointOfSale.GetRUC()
	address := pointOfSale.GetAddress()
	var companyPhone, companyEmail string
	company := pointOfSale.GetCompany()
	if company != nil {
		companyPhone = company.GetCompanyPhone()
		companyEmail = company.GetCompanyEmail()
	}

	// Usar valores por defecto si no hay datos
	if ruc == "" {
		ruc = "[RUC - CONSULTAR BD]"
	}
	if address == "" {
		address = "[DIRECCION - CONSULTAR BD]"
	}
	if companyPhone == "" {
		companyPhone = "[TELEFONO - CONSULTAR BD]"
	}
	if companyEmail == "" {
		companyEmail = "[EMAIL - CONSULTAR BD]"
	}

	// Régimen
	pdf.SetXY(box1X+2, box1Y+9)
	pdf.Cell(box1W-4, 3, "Contribuyente Negocio Popular - Regimen RIMPE")

	// Dirección Matriz
	pdf.SetXY(box1X+2, box1Y+14)
	pdf.Cell(box1W-4, 3, fmt.Sprintf("Direccion Matriz: %s", b.cleanText(address)))

	// Dirección Sucursal
	pdf.SetXY(box1X+2, box1Y+19)
	pdf.Cell(box1W-4, 3, fmt.Sprintf("Direccion Sucursal: %s", b.cleanText(address)))

	// Obligado a llevar contabilidad
	pdf.SetXY(box1X+2, box1Y+24)
	pdf.Cell(box1W-4, 3, "OBLIGADO A LLEVAR CONTABILIDAD: NO")

	// Email
	pdf.SetXY(box1X+2, box1Y+29)
	pdf.Cell(box1W-4, 3, fmt.Sprintf("Email Emisor: %s", companyEmail))

	// Teléfono
	pdf.SetXY(box1X+2, box1Y+34)
	pdf.Cell(box1W-4, 3, fmt.Sprintf("Telefono Emisor: %s", companyPhone))

	// RUC
	pdf.SetXY(box1X+2, box1Y+39)
	pdf.Cell(box1W-4, 3, fmt.Sprintf("RUC: %s", ruc))

	// --- CUADRO DERECHO: RUC, No. Factura y Autorización ---
	box2X, box2Y, box2W, box2H := box1X+box1W+5.0, box1Y, 90.0, 50.0
	pdf.Rect(box2X, box2Y, box2W, box2H, "D")

	// RUC
	pdf.SetXY(box2X+3, box2Y+4)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(box2W-6, 5, fmt.Sprintf("R.U.C.: %s", ruc))

	// Factura title
	pdf.SetXY(box2X+3, box2Y+10)
	pdf.Cell(box2W-6, 5, "FACTURA ELECTRONICA")

	// Invoice number
	orderDetails := invoice.GetDetails()
	invoiceNumber := (&orderDetails).GetCode()
	pdf.SetXY(box2X+3, box2Y+16)
	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(box2W-6, 6, fmt.Sprintf("No. %s", invoiceNumber))

	// Authorization info
	pdf.SetFont("Arial", "", 8)
	pdf.SetXY(box2X+3, box2Y+26)
	pdf.Cell(box2W-6, 3, "NUMERO DE AUTORIZACION:")
	pdf.SetXY(box2X+3, box2Y+30)
	pdf.Cell(box2W-6, 3, "[Pendiente de generacion]")
	pdf.SetXY(box2X+3, box2Y+34)
	pdf.Cell(box2W-6, 3, "AMBIENTE: PRUEBAS")

	// Branch office and point of sale info
	pdf.SetXY(box2X+3, box2Y+38)
	pointOfSaleCode := pointOfSale.GetPointOfSale().GetUniqueNumber()
	branchOfficeCode := pointOfSale.GetBranchOffice().GetUniqueNumber()
	pdf.Cell(box2W-6, 3, fmt.Sprintf("Estab: %s - PtoEmi: %s", branchOfficeCode, pointOfSaleCode))
	pdf.SetXY(box2X+3, box2Y+42)
	pdf.Cell(box2W-6, 3, "Caja Principal - Ambiente: Pruebas")

	pdf.SetY(box1Y + box1H + 5)

	// --- CUADRO ADICIONAL: Información de Sucursal y Punto de Venta ---
	box3X, box3Y, box3W, box3H := 10.0, pdf.GetY(), 190.0, 25.0
	pdf.Rect(box3X, box3Y, box3W, box3H, "D")

	// Title
	pdf.SetXY(box3X+3, box3Y+3)
	pdf.SetFont("Arial", "B", 9)
	pdf.Cell(box3W-6, 4, "INFORMACION DE SUCURSAL Y PUNTO DE VENTA")

	// Branch office info
	pdf.SetFont("Arial", "", 8)
	pdf.SetXY(box3X+3, box3Y+9)
	pdf.Cell(40, 3, "Sucursal:")
	pdf.SetX(box3X + 45)
	branchName := ""
	branchAddress := ""
	branchNumber := ""
	posName := ""

	if company != nil {
		branchOffices := company.GetBranchOffices()
		if len(branchOffices) > 0 {
			branchName = branchOffices[0].GetTradeName()
			branchAddress = branchOffices[0].GetAddress()
			branchNumber = branchOffices[0].GetUniqueNumber()

			pointsOfSale := branchOffices[0].GetPointsOfSales()
			if len(pointsOfSale) > 0 {
				posName = pointsOfSale[0].GetNamePOS()
			}
		}
	}

	pdf.Cell(60, 3, branchName)
	pdf.SetX(box3X + 110)
	pdf.Cell(40, 3, "Direccion Sucursal:")
	pdf.SetX(box3X + 155)
	pdf.Cell(35, 3, branchAddress)

	// Point of sale info
	pdf.SetXY(box3X+3, box3Y+15)
	pdf.Cell(40, 3, "Punto de Venta:")
	pdf.SetX(box3X + 45)
	pdf.Cell(60, 3, branchNumber)
	pdf.SetX(box3X + 110)
	pdf.Cell(40, 3, "Caja:")
	pdf.SetX(box3X + 155)
	pdf.Cell(35, 3, posName)

	pdf.SetY(box3Y + box3H + 5)
}

func (b *PDFInvoiceBuilder) addInvoiceDetails(pdf *fpdf.Fpdf, invoice *model.Invoice) {
	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(0, 6, "DATOS DE LA FACTURA")
	pdf.Ln(8)

	pdf.SetFont("Arial", "", 10)
	pdf.Cell(0, 5, fmt.Sprintf("Fecha de Emision: %s", invoice.GetTransactionDate().Format("02/01/2006")))
	pdf.Ln(10)
}

func (b *PDFInvoiceBuilder) addCustomerInfo(pdf *fpdf.Fpdf, invoice *model.Invoice) {
	customer := invoice.GetClient()

	// --- CUADRO INFERIOR CENTRAL: Información del Cliente ---
	box3X, box3Y, box3W, box3H := 10.0, pdf.GetY(), 190.0, 35.0
	pdf.Rect(box3X, box3Y, box3W, box3H, "D")

	// Title
	pdf.SetXY(box3X+3, box3Y+3)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(box3W-6, 5, "INFORMACION CLIENTE")

	// Customer name
	pdf.SetFont("Arial", "", 9)
	pdf.SetXY(box3X+3, box3Y+9)
	pdf.Cell(60, 4, "Razon Social / Nombres y Apellidos:")
	pdf.SetX(box3X + 65)
	pdf.Cell(100, 4, b.cleanText(customer.GetName()))

	// RUC/CI
	pdf.SetXY(box3X+3, box3Y+15)
	pdf.Cell(30, 4, "RUC / CI:")
	pdf.SetX(box3X + 35)
	pdf.Cell(60, 4, customer.GetGovIdNumber())

	// Fecha Emisión
	pdf.SetX(box3X + 120)
	pdf.Cell(40, 4, fmt.Sprintf("Fecha Emision: %s", invoice.GetTransactionDate().Format("02/01/2006")))

	// Dirección
	pdf.SetXY(box3X+3, box3Y+21)
	pdf.Cell(30, 4, "Direccion:")
	pdf.SetX(box3X + 35)
	pdf.Cell(100, 4, b.cleanText(customer.GetClientAddress()))

	// Teléfono y Email
	pdf.SetXY(box3X+3, box3Y+27)
	pdf.Cell(30, 4, "Telefono:")
	pdf.SetX(box3X + 35)
	pdf.Cell(60, 4, customer.GetPhone())
	pdf.SetX(box3X + 100)
	pdf.Cell(20, 4, "Email:")
	pdf.SetX(box3X + 120)
	pdf.Cell(60, 4, b.cleanText(customer.GetEmail()))

	pdf.SetY(box3Y + box3H + 5)
}

func (b *PDFInvoiceBuilder) addItemsTable(pdf *fpdf.Fpdf, invoice *model.Invoice) {
	// --- TABLA DE DETALLES: Dibuja las celdas con borde ---
	tableY := pdf.GetY() + 5
	pdf.SetXY(10, tableY)

	// Headers de la tabla (con borde 1)
	headerStyle := "1"
	pdf.SetFont("Arial", "B", 8)
	pdf.SetFillColor(230, 230, 230) // Fondo gris claro para los headers
	pdf.CellFormat(20, 7, "Cantidad", headerStyle, 0, "C", true, 0, "")
	pdf.CellFormat(20, 7, "Codigo", headerStyle, 0, "C", true, 0, "")
	pdf.CellFormat(80, 7, "Descripcion / Detalles", headerStyle, 0, "C", true, 0, "")
	pdf.CellFormat(25, 7, "Precio Unit.", headerStyle, 0, "C", true, 0, "")
	pdf.CellFormat(20, 7, "Descuento", headerStyle, 0, "C", true, 0, "")
	pdf.CellFormat(25, 7, "Precio Total", headerStyle, 1, "C", true, 0, "")

	// Filas de datos
	pdf.SetFont("Arial", "", 8)
	details := invoice.GetDetails()
	for _, item := range details.GetItems() {
		itemPrice := item.GetItemPrice()
		singlePrice := itemPrice.GetSinglePriceDetail()
		totalPrice := itemPrice.GetTotalPriceDetail()

		pdf.CellFormat(20, 7, fmt.Sprintf("%.0f", float64(item.GetQuantity())), headerStyle, 0, "C", false, 0, "")
		pdf.CellFormat(20, 7, item.GetCode(), headerStyle, 0, "C", false, 0, "")
		pdf.CellFormat(80, 7, b.cleanText(item.GetDescription()), headerStyle, 0, "L", false, 0, "")
		pdf.CellFormat(25, 7, fmt.Sprintf("%.2f", singlePrice.GetSubtotalWithoutTaxes()), headerStyle, 0, "R", false, 0, "")
		pdf.CellFormat(20, 7, fmt.Sprintf("%.2f", singlePrice.GetDiscountsValue()), headerStyle, 0, "R", false, 0, "")
		pdf.CellFormat(25, 7, fmt.Sprintf("%.2f", totalPrice.GetSubtotalWithoutTaxes()), headerStyle, 1, "R", false, 0, "")
	}

	// Agrega 3 líneas vacías con borde para darle espacio
	for i := 0; i < 3; i++ {
		pdf.CellFormat(190, 7, "", "LR", 1, "L", false, 0, "")
	}
	// Dibuja la línea inferior de la tabla
	pdf.CellFormat(190, 0, "", "T", 1, "L", false, 0, "")

	pdf.Ln(5)
}

func (b *PDFInvoiceBuilder) addTotals(pdf *fpdf.Fpdf, invoice *model.Invoice) {
	// --- CUADRO INFERIOR DERECHO: Totales ---
	box5X, box5Y, box5W := 120.0, pdf.GetY(), 80.0
	pdf.SetXY(box5X, box5Y)

	totals := invoice.GetTotals()
	taxes := totals.GetTaxes()
	taxLabel := "IVA:"
	if len(taxes) > 0 {
		taxLabel = fmt.Sprintf("%s:", taxes[0].GetTaxName())
	}

	// Subtotal 0%
	pdf.SetFont("Arial", "", 9)
	pdf.CellFormat(box5W-25, 5, "Subtotal 0%", "1", 0, "L", false, 0, "")
	pdf.CellFormat(25, 5, fmt.Sprintf("$ %.2f", totals.GetSubtotalWithoutTaxes()), "1", 1, "R", false, 0, "")

	// IVA
	pdf.SetX(box5X)
	pdf.CellFormat(box5W-25, 5, taxLabel, "1", 0, "L", false, 0, "")
	pdf.CellFormat(25, 5, fmt.Sprintf("$ %.2f", totals.GetTaxValue()), "1", 1, "R", false, 0, "")

	// VALOR TOTAL (Resaltado)
	pdf.SetX(box5X)
	pdf.SetFont("Arial", "B", 10)
	pdf.SetFillColor(240, 240, 240)
	pdf.CellFormat(box5W-25, 6, "TOTAL", "1", 0, "L", true, 0, "")
	pdf.CellFormat(25, 6, fmt.Sprintf("$ %.2f", totals.GetTotal()), "1", 1, "R", true, 0, "")

	pdf.Ln(10)
}

func (b *PDFInvoiceBuilder) addFooter(pdf *fpdf.Fpdf, invoice *model.Invoice) {
	pdf.SetFont("Arial", "", 8)

	// Show placeholder access key (should be generated by SRI integration)
	pdf.Cell(0, 4, "Clave de Acceso: [Pendiente de generacion]")
	pdf.Ln(6)

	// Add authorization status
	pdf.SetFont("Arial", "I", 8)
	pdf.Cell(0, 4, "Documento pendiente de autorizacion por el SRI")
}

func (b *PDFInvoiceBuilder) truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// Clean special characters for PDF compatibility
func (b *PDFInvoiceBuilder) cleanText(text string) string {
	// Replace common Spanish characters
	replacements := map[string]string{
		"á": "a", "é": "e", "í": "i", "ó": "o", "ú": "u",
		"Á": "A", "É": "E", "Í": "I", "Ó": "O", "Ú": "U",
		"ñ": "n", "Ñ": "N", "ü": "u", "Ü": "U",
	}

	result := text
	for old, new := range replacements {
		result = strings.ReplaceAll(result, old, new)
	}
	return result
}
