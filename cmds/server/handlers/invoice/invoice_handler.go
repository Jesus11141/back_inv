package invoice

import (
	"bytes"
	"context"
	"database/sql"
	"electrodocs/internal/invoice_builder/adapters"
	"electrodocs/internal/invoice_builder/app/model"
	"electrodocs/internal/invoice_builder/app/ports"
	"electrodocs/internal/invoice_builder/app/service"
	company_adapters "electrodocs/internal/subscription/adapters"
	company_model "electrodocs/internal/subscription/app/model"
	company_ports "electrodocs/internal/subscription/app/ports"
	company_service "electrodocs/internal/subscription/app/service"
	"encoding/json"
	"io"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type InvoiceHandler struct {
	defaultFormat ports.OutputFormat
	companyRepo   company_ports.CompanyRepository
	db            *sql.DB
}

func NewInvoiceHandler() *InvoiceHandler {
	defaultFormat := getDefaultFormatFromEnv()
	return &InvoiceHandler{
		defaultFormat: defaultFormat,
		companyRepo:   company_adapters.NewMongoCompanyRepository(),
	}
}

func NewInvoiceHandlerWithDB(db *sql.DB) *InvoiceHandler {
	defaultFormat := getDefaultFormatFromEnv()
	return &InvoiceHandler{
		defaultFormat: defaultFormat,
		companyRepo:   company_adapters.NewPostgresCompanyRepository(db),
		db:            db,
	}
}

func getDefaultFormatFromEnv() ports.OutputFormat {
	format := os.Getenv("DEFAULT_INVOICE_FORMAT")
	switch format {
	case "pdf":
		return ports.OutputFormatPDF
	case "xml":
		return ports.OutputFormatXML
	default:
		return ports.OutputFormatPDF
	}
}

type GenerateInvoiceResponse struct {
	Success bool                 `json:"success"`
	Message string               `json:"message,omitempty"`
	Data    *InvoiceResponseData `json:"data,omitempty"`
}

type InvoiceResponseData struct {
	Format         string `json:"format"`
	Filename       string `json:"filename,omitempty"`
	StorageURL     string `json:"storage_url,omitempty"`
	InvoiceID      string `json:"invoice_id,omitempty"`
	CompanyRUC     string `json:"company_ruc,omitempty"`
	BranchOffice   string `json:"branch_office,omitempty"`
	PointOfSale    string `json:"point_of_sale,omitempty"`
	ComprobantCode string `json:"comprobant_code,omitempty"`
}

func (h *InvoiceHandler) GenerateInvoice(w http.ResponseWriter, r *http.Request) {
	log.Printf("✅ InvoiceHandler.GenerateInvoice called - Method: %s, Path: %s", r.Method, r.URL.Path)
	ctx := r.Context()

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("❌ Error reading body: %v", err)
		h.sendErrorResponse(w, "Invalid body", http.StatusBadRequest)
		return
	}
	log.Printf("RAW JSON REQUEST: %s", string(bodyBytes))

	// Re-assign body so decoder can use it
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var requestDTO GenerateInvoiceRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&requestDTO); err != nil {
		log.Printf("❌ Error decoding JSON: %v", err)
		h.sendErrorResponse(w, "Invalid JSON format: "+err.Error(), http.StatusBadRequest)
		return
	}
	log.Printf("✅ Request decoded successfully: CompanyID=%s, Sequential=%d", requestDTO.PointOfSale.CompanyID, requestDTO.PointOfSale.Sequential)

	companyService := company_service.NewCompanyService(
		h.companyRepo,
		nil,
	)

	log.Printf("🔍 Searching company with ID: %s", requestDTO.PointOfSale.CompanyID)
	company, err := companyService.FindCompanyByGovID(ctx, requestDTO.PointOfSale.CompanyID)
	if err != nil {
		log.Printf("❌ Error finding company: %v", err)
		h.sendErrorResponse(w, "Company not found with ID: "+requestDTO.PointOfSale.CompanyID, http.StatusNotFound)
		return
	}
	if company == nil {
		log.Printf("❌ Company is nil for ID: %s", requestDTO.PointOfSale.CompanyID)
		h.sendErrorResponse(w, "Company not found with ID: "+requestDTO.PointOfSale.CompanyID, http.StatusNotFound)
		return
	}
	log.Printf("✅ Company found: %s", company.GetName())

	log.Printf("💾 Guardando cliente en PostgreSQL...")
	if err := h.saveOrUpdateClient(ctx, &requestDTO); err != nil {
		log.Printf("⚠️ Warning: Could not save client: %v", err)
	} else {
		log.Printf("✅ Cliente guardado")
	}

	// Get branch office and point of sale for response
	branchOffice, err := h.getBranchOffice(company, requestDTO.PointOfSale.BranchOfficeID)
	if err != nil {
		log.Printf("❌ Error obteniendo sucursal: %v", err)
		h.sendErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	pointOfSale, err := h.getPointOfSale(branchOffice, requestDTO.PointOfSale.PointOfSaleID)
	if err != nil {
		log.Printf("❌ Error obteniendo punto de venta: %v", err)
		h.sendErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}

	log.Printf("🏗️ Construyendo objeto de factura...")
	invoice, err := h.buildInvoiceFromRequest(company, &requestDTO)
	if err != nil {
		log.Printf("❌ Error construyendo factura: %v", err)
		h.sendErrorResponse(w, err.Error(), http.StatusNotFound)
		return
	}
	log.Printf("✅ Factura construida")

	var format ports.OutputFormat
	switch requestDTO.Format {
	case "pdf":
		format = ports.OutputFormatPDF
	case "xml":
		format = ports.OutputFormatXML
	default:
		format = h.defaultFormat
	}

	log.Printf("📄 Formato seleccionado: %s", format)
	
	if format != ports.OutputFormatXML && format != ports.OutputFormatPDF {
		h.sendErrorResponse(w, "Invalid output format. Must be 'xml' or 'pdf'", http.StatusBadRequest)
		return
	}

	if requestDTO.PointOfSale.CompanyID == "" {
		h.sendErrorResponse(w, "Company ID is required", http.StatusBadRequest)
		return
	}

	if requestDTO.PointOfSale.BranchOfficeID == "" {
		h.sendErrorResponse(w, "Branch Office ID is required", http.StatusBadRequest)
		return
	}

	if requestDTO.PointOfSale.PointOfSaleID == "" {
		h.sendErrorResponse(w, "Point of Sale ID is required", http.StatusBadRequest)
		return
	}

	if requestDTO.Client.Name == "" {
		h.sendErrorResponse(w, "Client name is required", http.StatusBadRequest)
		return
	}

	if len(requestDTO.Details.Items) == 0 {
		h.sendErrorResponse(w, "At least one item is required", http.StatusBadRequest)
		return
	}

	log.Printf("☁️ Configurando Azure Blob Storage...")
	azureBlobStorage, err := adapters.NewAzureBlobStorageFromEnv()
	if err != nil {
		log.Printf("❌ Error creando cliente Azure: %v", err)
		h.sendErrorResponse(w, "Failed to create Azure Blob Storage client: "+err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("✅ Azure Blob Storage configurado")

	// Select the appropriate builder based on format
	var builder ports.InvoiceBuilder
	if format == ports.OutputFormatPDF {
		builder = adapters.NewPDFInvoiceBuilder()
	} else {
		builder = adapters.NewXMLInvoiceBuilder()
	}

	invoiceService := service.NewInvoiceService(
		azureBlobStorage,
		builder,
		h.companyRepo,
	)

	// Generate client-organized file path
	clientID := requestDTO.Client.GovernmentIDNumber
	filename := fmt.Sprintf("%s/facturas/factura_%d.xml", clientID, time.Now().Unix())
	
	documentLocation := model.FileLocation{}
	documentLocation.SetURL(filename)

	log.Printf("🚀 Generando factura...")
	storageURL, err := invoiceService.GenerateInvoice(
		ctx,
		invoice,
		documentLocation,
		format,
	)
	log.Printf("✅ Factura generada: %s", storageURL)

	if err != nil {
		h.sendErrorResponse(w, "Failed to generate invoice: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Guardar registro de factura en BD (Desactivado porque Django ya lo hace)
	// if h.db != nil {
	// 	h.saveFacturaRecord(ctx, company.GetID(), &requestDTO, storageURL)
	// }

	response := GenerateInvoiceResponse{
		Success: true,
		Message: "Invoice generated successfully",
		Data: &InvoiceResponseData{
			Format:         string(format),
			StorageURL:     storageURL,
			InvoiceID:      requestDTO.Details.OrderID,
			CompanyRUC:     company.GetGovIDNumber(),
			BranchOffice:   branchOffice.GetUniqueNumber(),
			PointOfSale:    pointOfSale.GetUniqueNumber(),
			ComprobantCode: "01",
		},
	}

	h.sendJSONResponse(w, response, http.StatusOK)
}

func (h *InvoiceHandler) buildInvoiceFromRequest(company *company_model.Company, requestDTO *GenerateInvoiceRequestDTO) (*model.Invoice, error) {
	// Overwrite company name and address from request if provided
	if requestDTO.PointOfSale.CompanyName != "" {
		company.SetName(requestDTO.PointOfSale.CompanyName)
	}
	if requestDTO.PointOfSale.CompanyAddress != "" {
		company.SetAddress(requestDTO.PointOfSale.CompanyAddress)
	}

	// Get branch office
	branchOffice, err := h.getBranchOffice(company, requestDTO.PointOfSale.BranchOfficeID)
	if err != nil {
		return nil, err
	}

	// Get point of sale
	pointOfSale, err := h.getPointOfSale(branchOffice, requestDTO.PointOfSale.PointOfSaleID)
	if err != nil {
		return nil, err
	}

	// Build PointOfSaleInfo
	pointOfSaleInfo := model.NewPointOfSaleInfo(
		company,
		branchOffice,
		pointOfSale,
	)
	if requestDTO.PointOfSale.Sequential > 0 {
		pointOfSaleInfo.SetExplicitSequential(requestDTO.PointOfSale.Sequential)
	}

	// Build ClientInfo
	fullName := requestDTO.Client.Name
	if requestDTO.Client.LastName != "" {
		fullName = requestDTO.Client.Name + " " + requestDTO.Client.LastName
	}

	clientInfo := model.NewClientInfo(
		requestDTO.Client.ClientID,
		fullName,
		requestDTO.Client.Email,
		requestDTO.Client.Address,
		requestDTO.Client.Phone,
		requestDTO.Client.GovernmentIDType,
		requestDTO.Client.GovernmentIDNumber,
	)

	// Build OrderDetails
	createdAt, err := time.Parse("2006-01-02 15:04:05", requestDTO.Details.CreatedAt)
	if err != nil {
		createdAt = time.Now()
	}

	items := h.convertItems(requestDTO.Details.Items)
	orderDetails := model.NewOrderDetails(
		requestDTO.Details.OrderID,
		createdAt,
		items,
	)

	// Build PaymentInfo
	paymentInfo := h.convertPaymentInfo(requestDTO.Payments)

	// Build Totals
	totals := h.calculateTotals(requestDTO.Totals)

	// Build AdditionalData
	additionalData := h.convertAdditionalData(requestDTO.AdditionalData)

	// Create and return the complete Invoice
	invoice := model.NewInvoice(
		requestDTO.TransactionDate,
		*pointOfSaleInfo,
		clientInfo,
		*orderDetails,
		*paymentInfo,
		*totals,
		additionalData,
	)

	return invoice, nil
}

func (h *InvoiceHandler) convertItems(itemsDTO []ItemDTO) []model.Item {
	items := make([]model.Item, len(itemsDTO))
	for i, itemDTO := range itemsDTO {
		price := h.convertItemPrice(itemDTO.Price)
		items[i] = *model.NewItem(
			itemDTO.ItemID,
			itemDTO.ItemName,
			itemDTO.ItemDescription,
			itemDTO.ItemQuantity,
			price,
		)
	}
	return items
}

func (h *InvoiceHandler) convertItemPrice(priceDTO ItemPriceDTO) *model.ItemPrice {
	// Convert per item (single unit) price details
	singlePrice := model.NewSinglePriceDetail(
		priceDTO.PerItem.SubtotalWithoutTaxes,
		priceDTO.PerItem.DiscountPercentage,
		priceDTO.PerItem.DiscountsValue,
		priceDTO.PerItem.SubtotalIncludeDiscounts,
		priceDTO.PerItem.TaxValue,
		priceDTO.PerItem.Total,
		h.convertTaxes(priceDTO.PerItem.Taxes),
	)

	// Convert total price (for all quantity) details
	totalPrice := model.NewTotalPriceDetail(
		priceDTO.TotalPrice.SubtotalWithoutTaxes,
		priceDTO.TotalPrice.DiscountPercentage,
		priceDTO.TotalPrice.DiscountsValue,
		priceDTO.TotalPrice.SubtotalIncludeDiscounts,
		priceDTO.TotalPrice.TaxValue,
		priceDTO.TotalPrice.Total,
		h.convertTaxes(priceDTO.TotalPrice.Taxes),
	)

	return model.NewItemPrice(*singlePrice, *totalPrice)
}

func (h *InvoiceHandler) convertTaxes(taxesDTO []TaxDTO) []model.Tax {
	taxes := make([]model.Tax, len(taxesDTO))
	for i, taxDTO := range taxesDTO {
		taxes[i] = *model.NewTax(
			taxDTO.TaxName,
			taxDTO.TaxCode,
			taxDTO.TaxPercentage,
			taxDTO.TotalTaxValue,
			taxDTO.BaseAmount,
		)
	}
	return taxes
}

func (h *InvoiceHandler) convertPaymentInfo(paymentsDTO PaymentInfoDTO) *model.PaymentInfo {
	paymentMethods := make([]model.PaymentMethod, len(paymentsDTO.PaymentMethods))
	for i, pm := range paymentsDTO.PaymentMethods {
		paymentMethods[i] = *model.NewPaymentMethod(pm.Method, pm.Amount, map[string]string{})
	}
	return model.NewPaymentInfo(paymentMethods)
}

func (h *InvoiceHandler) calculateTotals(totalsDTO TotalsDTO) *model.Totals {
	allTaxes := h.convertTaxes(totalsDTO.Taxes)
	return model.NewTotals(
		totalsDTO.SubtotalWithoutTaxes,
		totalsDTO.DiscountsValue,
		totalsDTO.SubtotalWithoutTaxes - totalsDTO.DiscountsValue,
		totalsDTO.TaxValue,
		totalsDTO.Total,
		allTaxes,
	)
}

func (h *InvoiceHandler) convertAdditionalData(additionalDataDTO []AdditionalDataDTO) []model.AdditionalData {
	if len(additionalDataDTO) == 0 {
		return []model.AdditionalData{}
	}

	additionalData := make([]model.AdditionalData, len(additionalDataDTO))
	for i, dataDTO := range additionalDataDTO {
		additionalData[i] = *model.NewAdditionalData(dataDTO.Key, dataDTO.Value)
	}
	return additionalData
}

func (h *InvoiceHandler) getBranchOffice(company *company_model.Company, branchOfficeID string) (*company_model.BranchOffice, error) {
	branch := h.findBranchOfficeByID(company, branchOfficeID)
	if branch == nil {
		return nil, fmt.Errorf("branch office not found with ID: %s", branchOfficeID)
	}

	return branch, nil
}

func (h *InvoiceHandler) getPointOfSale(branch_office *company_model.BranchOffice, pointOfSaleID string) (*company_model.PointOfSale, error) {
	branchOfficeID := branch_office.GetUniqueNumber()

	pos := h.findPointOfSaleByID(branch_office, pointOfSaleID)
	if pos == nil {
		return nil, fmt.Errorf("point of sale not found with ID: %s in branch office: %s", pointOfSaleID, branchOfficeID)
	}

	return pos, nil
}

// findBranchOfficeByID searches for a branch office by its unique number or by matching the first one if UUID is provided
func (h *InvoiceHandler) findBranchOfficeByID(company *company_model.Company, branchOfficeID string) *company_model.BranchOffice {
	branchOffices := company.GetBranchOffices()
	for i := range branchOffices {
		if branchOffices[i].GetUniqueNumber() == branchOfficeID {
			return &branchOffices[i]
		}
	}
	// Si no encuentra por código y hay sucursales, retorna la primera (para compatibilidad con UUIDs)
	if len(branchOffices) > 0 {
		return &branchOffices[0]
	}
	return nil
}

// findPointOfSaleByID searches for a point of sale by its unique number within a branch office
func (h *InvoiceHandler) findPointOfSaleByID(branch *company_model.BranchOffice, pointOfSaleID string) *company_model.PointOfSale {
	pointsOfSale := branch.GetPointsOfSales()
	for i := range pointsOfSale {
		if pointsOfSale[i].GetUniqueNumber() == pointOfSaleID {
			return &pointsOfSale[i]
		}
	}
	return nil
}

func (h *InvoiceHandler) sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	response := GenerateInvoiceResponse{
		Success: false,
		Message: message,
	}
	h.sendJSONResponse(w, response, statusCode)
}

func (h *InvoiceHandler) sendJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

func (h *InvoiceHandler) saveOrUpdateClient(ctx context.Context, requestDTO *GenerateInvoiceRequestDTO) error {
	if h.db == nil {
		return nil
	}

	tipo := "cedula"
	if requestDTO.Client.GovernmentIDType == "04" {
		tipo = "ruc"
	} else if requestDTO.Client.GovernmentIDType == "06" {
		tipo = "pasaporte"
	}

	nombreCompleto := requestDTO.Client.Name
	if requestDTO.Client.LastName != "" {
		nombreCompleto = requestDTO.Client.Name + " " + requestDTO.Client.LastName
	}

	query := `
		INSERT INTO clientes (identificacion, nombre, email, telefono, direccion, tipo)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (identificacion) 
		DO UPDATE SET 
			nombre = EXCLUDED.nombre,
			email = EXCLUDED.email,
			telefono = EXCLUDED.telefono,
			direccion = EXCLUDED.direccion
	`

	_, err := h.db.ExecContext(ctx, query,
		requestDTO.Client.GovernmentIDNumber,
		nombreCompleto,
		requestDTO.Client.Email,
		requestDTO.Client.Phone,
		requestDTO.Client.Address,
		tipo,
	)

	return err
}

func (h *InvoiceHandler) saveFacturaRecord(ctx context.Context, companyID string, requestDTO *GenerateInvoiceRequestDTO, storageURL string) {
	query := `
		INSERT INTO facturas (
			company_id, cliente_identificacion, cliente_nombre, secuencial,
			subtotal, iva, total, estado, archivo_xml, fecha_emision
		) VALUES ($1, $2, $3, $4, $5, $6, $7, 'generada', $8, NOW())
	`

	nombreCompleto := requestDTO.Client.Name
	if requestDTO.Client.LastName != "" {
		nombreCompleto = requestDTO.Client.Name + " " + requestDTO.Client.LastName
	}

	_, err := h.db.ExecContext(ctx, query,
		companyID,
		requestDTO.Client.GovernmentIDNumber,
		nombreCompleto,
		requestDTO.Details.OrderID,
		requestDTO.Totals.SubtotalWithoutTaxes,
		requestDTO.Totals.TaxValue,
		requestDTO.Totals.Total,
		storageURL,
	)

	if err != nil {
		log.Printf("⚠️ Error guardando registro de factura: %v", err)
	} else {
		log.Printf("✅ Factura guardada en BD")
	}
}
