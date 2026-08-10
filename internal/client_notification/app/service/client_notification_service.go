package service

import (
	"bytes"
	"context"
	"electrodocs/internal/client_notification/adapters"
	"electrodocs/internal/client_notification/app/model"
	"electrodocs/internal/client_notification/app/ports"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"codeberg.org/go-pdf/fpdf"
)

type DocumentFile struct {
	FileName string
	Content  []byte
}

type ClientNotificationService struct {
	approvedDocumentsRepo ports.ApprovedDocumentsRepository
	emailSender           ports.NotificationSenderInterface
}

func NewClientNotificationService(
	fileRetriever ports.ApprovedDocumentsRepository,
	emailSender ports.NotificationSenderInterface,
) *ClientNotificationService {
	return &ClientNotificationService{
		approvedDocumentsRepo: fileRetriever,
		emailSender:           emailSender,
	}
}

func (s *ClientNotificationService) NotifyClient(ctx context.Context, request *model.NotificationRequest) (*model.NotificationResult, error) {
	result := model.NewNotificationResult(request.GetRequestID(), false)

	fileContent, err := s.approvedDocumentsRepo.Get(ctx, request.GetFileSignedAuthorized())
	if err != nil {
		result.SetErrorMessage(fmt.Sprintf("Failed to retrieve file: %v", err))
		return result, err
	}

	const maxFileSize = 5 * 1024 * 1024 // 5MB
	if len(fileContent) > maxFileSize {
		result.SetErrorMessage(fmt.Sprintf("File too large: %d bytes (max: %d bytes)", len(fileContent), maxFileSize))
		return result, fmt.Errorf("file size exceeds limit")
	}

	filename := filepath.Base(request.GetFileSignedAuthorized().Path())
	
	// Convertir XML a PDF
	pdfContent, pdfFilename, err := s.convertXMLToPDF(fileContent, filename)
	if err != nil {
		result.SetErrorMessage(fmt.Sprintf("Failed to convert XML to PDF: %v", err))
		return result, err
	}

	// Guardar XML y PDF en carpetas separadas
	err = s.saveAuthorizedFiles(ctx, request, fileContent, pdfContent, filename, pdfFilename)
	if err != nil {
		result.SetErrorMessage(fmt.Sprintf("Failed to save authorized files: %v", err))
		return result, err
	}

	template, err := s.getTemplate(ctx, request.GetTemplate())
	if err != nil {
		result.SetErrorMessage(fmt.Sprintf("Failed to get template: %v", err))
		return result, err
	}

	// Enviar email con ambos archivos (XML y PDF)
	err = s.sendEmailWithMultipleAttachments(
		ctx,
		request.GetClient().GetEmails(),
		template.Subject,
		template.Body,
		template.Sender,
		fileContent, filename,    // XML
		pdfContent, pdfFilename, // PDF
	)
	if err != nil {
		result.SetErrorMessage(fmt.Sprintf("Failed to send email: %v", err))
		return result, err
	}

	result = model.NewNotificationResult(request.GetRequestID(), true)
	return result, nil
}

func (s *ClientNotificationService) convertXMLToPDF(xmlContent []byte, originalFilename string) ([]byte, string, error) {
	// Parsear el XML de la factura
	var factura struct {
		InfoTributaria struct {
			RazonSocial   string `xml:"razonSocial"`
			Ruc           string `xml:"ruc"`
			ClaveAcceso   string `xml:"claveAcceso"`
			Estab         string `xml:"estab"`
			PtoEmi        string `xml:"ptoEmi"`
			Secuencial    string `xml:"secuencial"`
			DirMatriz     string `xml:"dirMatriz"`
		} `xml:"infoTributaria"`
		InfoFactura struct {
			FechaEmision            string `xml:"fechaEmision"`
			RazonSocialComprador    string `xml:"razonSocialComprador"`
			IdentificacionComprador string `xml:"identificacionComprador"`
			DireccionComprador      string `xml:"direccionComprador"`
			TelefonoComprador       string `xml:"telefonoComprador"`
			EmailComprador          string `xml:"emailComprador"`
			TotalSinImpuestos       string `xml:"totalSinImpuestos"`
			TotalDescuento          string `xml:"totalDescuento"`
			ImporteTotal            string `xml:"importeTotal"`
		} `xml:"infoFactura"`
		Detalles struct {
			Detalle []struct {
				CodigoPrincipal   string `xml:"codigoPrincipal"`
				Descripcion       string `xml:"descripcion"`
				Cantidad          string `xml:"cantidad"`
				PrecioUnitario    string `xml:"precioUnitario"`
				Descuento         string `xml:"descuento"`
				PrecioTotalSinImpuesto string `xml:"precioTotalSinImpuesto"`
			} `xml:"detalle"`
		} `xml:"detalles"`
		InfoAdicional struct {
			CampoAdicional []struct {
				Nombre string `xml:"nombre,attr"`
				Texto  string `xml:",chardata"`
			} `xml:"campoAdicional"`
		} `xml:"infoAdicional"`
	}
	
	err := xml.Unmarshal(xmlContent, &factura)
	if err != nil {
		return nil, "", fmt.Errorf("error parsing XML: %w", err)
	}
	
	// Crear PDF con formato de factura real
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	
	// ENCABEZADO
	pdf.SetFont("Arial", "B", 18)
	pdf.SetTextColor(0, 0, 0)
	pdf.Cell(190, 12, "FACTURA ELECTRONICA")
	pdf.Ln(15)
	
	// RECUADRO EMPRESA (Izquierda) y DATOS FACTURA (Derecha)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.5)
	
	// Recuadro empresa
	pdf.Rect(10, 35, 95, 40, "D")
	pdf.SetXY(12, 37)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(90, 6, "DATOS DEL EMISOR")
	pdf.SetXY(12, 43)
	pdf.SetFont("Arial", "", 9)
	pdf.Cell(90, 5, "Empresa: "+factura.InfoTributaria.RazonSocial)
	pdf.SetXY(12, 48)
	pdf.Cell(90, 5, "RUC: "+factura.InfoTributaria.Ruc)
	pdf.SetXY(12, 53)
	pdf.Cell(90, 5, "Direccion: "+factura.InfoTributaria.DirMatriz)
	
	// Recuadro datos factura
	pdf.Rect(110, 35, 85, 40, "D")
	pdf.SetXY(112, 37)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(80, 6, "FACTURA")
	pdf.SetXY(112, 43)
	pdf.SetFont("Arial", "", 9)
	pdf.Cell(80, 5, "No: "+factura.InfoTributaria.Estab+"-"+factura.InfoTributaria.PtoEmi+"-"+factura.InfoTributaria.Secuencial)
	pdf.SetXY(112, 48)
	pdf.Cell(80, 5, "Fecha: "+factura.InfoFactura.FechaEmision)
	pdf.SetXY(112, 53)
	pdf.SetFont("Arial", "", 7)
	pdf.Cell(80, 5, "Autorizacion SRI")
	
	// Extract additional data if present
	direccion := ""
	telefono := ""
	email := ""
	for _, campo := range factura.InfoAdicional.CampoAdicional {
		if campo.Nombre == "Direccion" {
			direccion = campo.Texto
		} else if campo.Nombre == "Telefono" {
			telefono = campo.Texto
		} else if campo.Nombre == "Email" {
			email = campo.Texto
		}
	}

	// RECUADRO CLIENTE (más alto para más datos)
	pdf.Rect(10, 80, 185, 35, "D")
	pdf.SetXY(12, 82)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(180, 6, "DATOS DEL CLIENTE")
	pdf.SetXY(12, 88)
	pdf.SetFont("Arial", "", 9)
	pdf.Cell(90, 5, "Cliente: "+factura.InfoFactura.RazonSocialComprador)
	pdf.SetXY(110, 88)
	pdf.Cell(80, 5, "Identificacion: "+factura.InfoFactura.IdentificacionComprador)
	pdf.SetXY(12, 93)
	pdf.Cell(180, 5, "Direccion: "+direccion)
	pdf.SetXY(12, 98)
	pdf.Cell(90, 5, "Telefono: "+telefono)
	pdf.SetXY(110, 98)
	pdf.Cell(80, 5, "Email: "+email)
	
	// TABLA DE PRODUCTOS (ajustar posición)
	pdf.SetXY(10, 120)
	pdf.SetFont("Arial", "B", 9)
	
	// Encabezados de tabla
	pdf.SetFillColor(220, 220, 220)
	pdf.CellFormat(20, 8, "CANT.", "1", 0, "C", true, 0, "")
	pdf.CellFormat(80, 8, "DESCRIPCION", "1", 0, "C", true, 0, "")
	pdf.CellFormat(25, 8, "P. UNIT.", "1", 0, "C", true, 0, "")
	pdf.CellFormat(25, 8, "DESCUENTO", "1", 0, "C", true, 0, "")
	pdf.CellFormat(25, 8, "TOTAL", "1", 1, "C", true, 0, "")
	
	// Filas de productos
	pdf.SetFont("Arial", "", 8)
	pdf.SetFillColor(255, 255, 255)
	for _, detalle := range factura.Detalles.Detalle {
		pdf.CellFormat(20, 6, detalle.Cantidad, "1", 0, "C", false, 0, "")
		pdf.CellFormat(80, 6, detalle.Descripcion, "1", 0, "L", false, 0, "")
		pdf.CellFormat(25, 6, "$"+detalle.PrecioUnitario, "1", 0, "R", false, 0, "")
		pdf.CellFormat(25, 6, "$"+detalle.Descuento, "1", 0, "R", false, 0, "")
		pdf.CellFormat(25, 6, "$"+detalle.PrecioTotalSinImpuesto, "1", 1, "R", false, 0, "")
	}
	
	// TOTALES (Recuadro derecha)
	y := pdf.GetY() + 10
	pdf.Rect(130, y, 65, 35, "D")
	pdf.SetXY(132, y+2)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(60, 6, "RESUMEN")
	pdf.SetXY(132, y+8)
	pdf.SetFont("Arial", "", 9)
	pdf.Cell(40, 5, "Subtotal:")
	pdf.SetXY(170, y+8)
	pdf.Cell(20, 5, "$"+factura.InfoFactura.TotalSinImpuestos)
	pdf.SetXY(132, y+13)
	pdf.Cell(40, 5, "Descuento:")
	pdf.SetXY(170, y+13)
	pdf.Cell(20, 5, "$"+factura.InfoFactura.TotalDescuento)
	pdf.SetXY(132, y+18)
	pdf.Cell(40, 5, "IVA 15%:")
	// Calcular IVA
	subtotal := factura.InfoFactura.TotalSinImpuestos
	total := factura.InfoFactura.ImporteTotal
	pdf.SetXY(170, y+18)
	pdf.Cell(20, 5, "$"+fmt.Sprintf("%.2f", s.calculateIVA(subtotal, total)))
	pdf.SetXY(132, y+25)
	pdf.SetFont("Arial", "B", 10)
	pdf.Cell(40, 6, "TOTAL:")
	pdf.SetXY(170, y+25)
	pdf.Cell(20, 6, "$"+factura.InfoFactura.ImporteTotal)
	
	// Clave de acceso al final
	pdf.SetXY(10, y+40)
	pdf.SetFont("Arial", "", 7)
	pdf.Cell(190, 4, "Clave de Acceso: "+factura.InfoTributaria.ClaveAcceso)
	
	// Generar PDF en memoria
	var buf bytes.Buffer
	err = pdf.Output(&buf)
	if err != nil {
		return nil, "", fmt.Errorf("error generating PDF: %w", err)
	}
	
	pdfFilename := strings.TrimSuffix(filepath.Base(originalFilename), ".xml") + ".pdf"
	fmt.Printf("Successfully converted XML to PDF: %s -> %s\n", originalFilename, pdfFilename)
	
	return buf.Bytes(), pdfFilename, nil
}

func (s *ClientNotificationService) saveAuthorizedFiles(ctx context.Context, request *model.NotificationRequest, xmlContent, pdfContent []byte, xmlFilename, pdfFilename string) error {
	// Extraer clientID del path original
	originalPath := request.GetFileSignedAuthorized().Path()
	clientID := strings.Split(originalPath, "/")[0]
	
	// Crear paths para XML y PDF en carpetas separadas
	xmlPath := fmt.Sprintf("%s/authorized/xml/%s", clientID, xmlFilename)
	pdfPath := fmt.Sprintf("%s/authorized/pdf/%s", clientID, pdfFilename)
	
	fmt.Printf("Saving authorized files:\n")
	fmt.Printf("  XML: %s\n", xmlPath)
	fmt.Printf("  PDF: %s\n", pdfPath)
	
	// Guardar XML en carpeta xml/
	err := s.saveFileToStorage(ctx, request.GetFileSignedAuthorized().GetServer(), xmlPath, xmlContent)
	if err != nil {
		return fmt.Errorf("failed to save XML: %w", err)
	}
	
	// Guardar PDF en carpeta pdf/
	err = s.saveFileToStorage(ctx, request.GetFileSignedAuthorized().GetServer(), pdfPath, pdfContent)
	if err != nil {
		return fmt.Errorf("failed to save PDF: %w", err)
	}
	
	fmt.Printf("Successfully saved authorized files for client %s\n", clientID)
	return nil
}

func (s *ClientNotificationService) saveFileToStorage(ctx context.Context, serverCreds model.ServerCredentials, filePath string, content []byte) error {
	// Usar el repositorio para guardar el archivo
	return s.approvedDocumentsRepo.(*adapters.BlobStorageApprovedDocumentsRepository).Store(ctx, filePath, content)
}

func (s *ClientNotificationService) sendEmailWithMultipleAttachments(
	ctx context.Context,
	emails []string,
	subject, body, sender string,
	xmlContent []byte, xmlFilename string,
	pdfContent []byte, pdfFilename string,
) error {
	// Usar el adaptador con múltiples adjuntos
	smtpSender := s.emailSender.(*adapters.SMTPEmailSender)
	
	attachments := []struct {
		Content  []byte
		Filename string
	}{
		{Content: xmlContent, Filename: xmlFilename},
		{Content: pdfContent, Filename: pdfFilename},
	}
	
	return smtpSender.SendNotificationWithMultipleAttachments(ctx, emails, subject, body, sender, attachments)
}

func (s *ClientNotificationService) calculateIVA(subtotalStr, totalStr string) float64 {
	// Función auxiliar para calcular el IVA
	var subtotal, total float64
	fmt.Sscanf(subtotalStr, "%f", &subtotal)
	fmt.Sscanf(totalStr, "%f", &total)
	return total - subtotal
}

func (s *ClientNotificationService) getTemplate(ctx context.Context, templateID string) (*model.EmailTemplate, error) {
	smtpFrom := os.Getenv("SMTP_FROM")
	if smtpFrom == "" {
		smtpFrom = "noreply@empresa.com"
	}
	
	return &model.EmailTemplate{
		Subject: "Su Factura Electrónica - Autorizada por el SRI",
		Body:    "Estimado cliente,<br><br>Su factura electrónica ha sido procesada y autorizada por el SRI.<br><br>Adjunto encontrará su comprobante en formato PDF.<br><br>Saludos cordiales,<br>Equipo de Facturación",
		Sender:  smtpFrom,
	}, nil
}
