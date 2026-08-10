package invoice

import (
	"electrodocs/internal/invoice_builder/app/model"
	"electrodocs/internal/invoice_builder/app/ports"
	subscription_model "electrodocs/internal/subscription/app/model"
	"fmt"
	"time"
)

// GenerateInvoiceRequest represents the request structure for invoice generation
type GenerateInvoiceRequest struct {
	Invoice *model.Invoice     `json:"invoice"`
	Format  ports.OutputFormat `json:"format"`
}

// GenerateInvoiceRequestDTO is the main request DTO for invoice generation
// Represents: orden general con info de los puntos de ventas
type GenerateInvoiceRequestDTO struct {
	TransactionDate time.Time           `json:"transaction_date" validate:"required"` // NOT NULL
	Format          string              `json:"format" validate:"required,oneof=xml pdf"`
	PointOfSale     PointOfSaleInfoDTO  `json:"point_of_sale" validate:"required"`
	Client          ClientInfoDTO       `json:"client" validate:"required"`
	Details         OrderDetailsDTO     `json:"details" validate:"required"`
	Payments        PaymentInfoDTO      `json:"payments" validate:"required"`
	Totals          TotalsDTO           `json:"totals" validate:"required"`
	AdditionalData  []AdditionalDataDTO `json:"additional_data,omitempty"` // opcional
	LocationToStore LocationToStoreDTO  `json:"location_to_store" validate:"required"`
}

// PointOfSaleInfoDTO contains physical location info about who made the sale
// Represents: punto de venta con informacion fisica de quien y como realizo la venta
type PointOfSaleInfoDTO struct {
	CompanyID      string `json:"company_id" validate:"required"`       // identificador de la franquicia - NOT NULL
	CompanyName    string `json:"company_name"`
	CompanyAddress string `json:"company_address"`
	BranchOfficeID string `json:"branch_office_id" validate:"required"` // identificador del restaurante - NOT NULL
	PointOfSaleID  string `json:"point_of_sale_id" validate:"required"` // identificador de caja - NOT NULL
	Sequential     int    `json:"sequential,omitempty"`                 // secuencial explícito enviado por el ERP
}

// ClientInfoDTO represents the billing client information
// Represents: cliente de facturacion
type ClientInfoDTO struct {
	ClientID           string                 `json:"client_id" validate:"required"`              // identificador del cliente - NOT NULL
	Name               string                 `json:"name" validate:"required"`                   // nombre del cliente - NOT NULL
	LastName           string                 `json:"last_name,omitempty"`                        // apellido del cliente - NULL
	Address            string                 `json:"address,omitempty"`                          // dirección del cliente - NULL
	Phone              string                 `json:"phone,omitempty"`                            // telefono de comprador - NULL
	Email              string                 `json:"email,omitempty" validate:"omitempty,email"` // correo del comprador - NULL
	GovernmentIDType   string                 `json:"government_id_type" validate:"required"`     // tipo de documento - NOT NULL
	GovernmentIDNumber string                 `json:"government_id_number" validate:"required"`   // identificacion de gobierno - NOT NULL
	AdditionalInfo     map[string]interface{} `json:"additional_info,omitempty"`                  // información adicional - NULL
}

// OrderDetailsDTO contains details about items, prices and modifiers used
// Represents: detalles de los items y precios y modificadores utilizados
type OrderDetailsDTO struct {
	OrderID   string    `json:"order_id" validate:"required"`         // ID de orden generada por el Punto de Ventas - NOT NULL
	CreatedAt string    `json:"created_at" validate:"required"`       // fecha de creacion de orden de venta - NOT NULL
	Items     []ItemDTO `json:"items" validate:"required,min=1,dive"` // detalles de items - NOT NULL (at least 1)
}

// ItemDTO represents a single item in the order
type ItemDTO struct {
	ItemID          string       `json:"item_id" validate:"required"`            // id de items - NOT NULL
	ItemName        string       `json:"item_name" validate:"required"`          // Nombre del items vendido - NOT NULL
	ItemQuantity    int          `json:"item_quantity" validate:"required,gt=0"` // cantidad de items vendido - NOT NULL (must be > 0)
	ItemDescription string       `json:"item_description,omitempty"`             // comentario de items vendido - NULL
	Price           ItemPriceDTO `json:"price" validate:"required"`              // detalles de precios - NOT NULL
}

// ItemPriceDTO contains pricing details for an item
// Represents: detalles de precios
type ItemPriceDTO struct {
	PerItem    SinglePriceDetailDTO `json:"per_item" validate:"required"`    // detalle por unidad - NOT NULL
	TotalPrice TotalPriceDetailDTO  `json:"total_price" validate:"required"` // detalles de totales por cantidad - NOT NULL
}

// SinglePriceDetailDTO represents pricing details per unit
// Represents: detalle por unidad
type SinglePriceDetailDTO struct {
	SubtotalWithoutTaxes     float64  `json:"subtotal_without_taxes" validate:"required,gte=0"`     // Pvp - NOT NULL
	DiscountPercentage       float64  `json:"discount_percentage" validate:"gte=0,lte=100"`         // porcentaje de descuento (0-100)
	DiscountsValue           float64  `json:"discounts_value" validate:"gte=0"`                     // valor del descuento
	SubtotalIncludeDiscounts float64  `json:"subtotal_include_discounts" validate:"required,gte=0"` // subtotal con descuentos
	TaxValue                 float64  `json:"tax_value" validate:"gte=0"`                           // valor de impuestos
	Total                    float64  `json:"total" validate:"required,gte=0"`                      // total - NOT NULL
	Taxes                    []TaxDTO `json:"taxes" validate:"dive"`                                // impuestos aplicados
}

// TotalPriceDetailDTO represents total pricing details for item quantity
// Represents: detalles de totales por la cantidad de items
type TotalPriceDetailDTO struct {
	SubtotalWithoutTaxes     float64  `json:"subtotal_without_taxes" validate:"required,gte=0"`     // subtotal sin impuestos - NOT NULL
	DiscountPercentage       float64  `json:"discount_percentage" validate:"gte=0,lte=100"`         // porcentaje de descuento (0-100)
	DiscountsValue           float64  `json:"discounts_value" validate:"gte=0"`                     // valor del descuento
	SubtotalIncludeDiscounts float64  `json:"subtotal_include_discounts" validate:"required,gte=0"` // subtotal con descuentos
	TaxValue                 float64  `json:"tax_value" validate:"gte=0"`                           // valor de impuestos
	Total                    float64  `json:"total" validate:"required,gte=0"`                      // total - NOT NULL
	Taxes                    []TaxDTO `json:"taxes" validate:"dive"`                                // impuestos aplicados
}

// TaxDTO represents tax information
type TaxDTO struct {
	TaxName       string  `json:"tax_name" validate:"required"`                     // porcentaje de iva aplicado - NOT NULL
	TaxCode       string  `json:"tax_code" validate:"required"`                     // código del impuesto - NOT NULL
	TaxPercentage float64 `json:"tax_percentage" validate:"required,gte=0,lte=100"` // porcentaje (0-100) - NOT NULL
	TotalTaxValue float64 `json:"total_tax_value" validate:"required,gte=0"`        // valor de impuesto - NOT NULL
	BaseAmount    float64 `json:"base_amount" validate:"required,gte=0"`            // Base Imponible - NOT NULL
}

type PaymentInfoDTO struct {
	PaymentMethods []PaymentMethodDTO `json:"payment_methods" validate:"required,min=1,dive"`
}

type PaymentMethodDTO struct {
	Method string  `json:"method" validate:"required"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

type TotalsDTO struct {
	SubtotalWithoutTaxes float64  `json:"subtotal_without_taxes" validate:"required,gte=0"`
	DiscountsValue       float64  `json:"discounts_value" validate:"gte=0"`
	TaxValue             float64  `json:"tax_value" validate:"gte=0"`
	Total                float64  `json:"total" validate:"required,gte=0"`
	Taxes                []TaxDTO `json:"taxes" validate:"dive"`
}

// PaymentTotalDTO represents payment totals by currency/method
type PaymentTotalDTO struct {
	CurrencyCode             string  `json:"currency_code" validate:"required"`            // código de moneda - NOT NULL
	SubtotalWithoutTaxes     float64 `json:"subtotal_without_taxes" validate:"gte=0"`      // subtotal sin impuestos
	DiscountPercentage       float64 `json:"discount_percentage" validate:"gte=0,lte=100"` // porcentaje de descuento (0-100)
	DiscountsValue           float64 `json:"discounts_value" validate:"gte=0"`             // valor del descuento
	SubtotalIncludeDiscounts float64 `json:"subtotal_include_discounts" validate:"gte=0"`  // subtotal con descuentos
	TaxesPercentage          float64 `json:"taxes_percentage" validate:"gte=0,lte=100"`    // porcentaje de impuestos (0-100)
	TaxValue                 float64 `json:"tax_value" validate:"gte=0"`                   // valor de impuestos
	TotalBeforeSale          float64 `json:"total_before_sale" validate:"gte=0"`           // total antes de venta
	Total                    float64 `json:"total" validate:"required,gte=0"`              // total final - NOT NULL
	TransactionType          string  `json:"transaction_type" validate:"required"`         // tipo de transacción - NOT NULL
}

// DiscountDTO represents discount information
type DiscountDTO struct {
	Name                     string  `json:"name" validate:"required"`                    // nombre del descuento - NOT NULL
	PercentageDiscount       bool    `json:"percentage_discount"`                         // es descuento porcentual
	AmountDiscount           bool    `json:"amount_discount"`                             // es descuento por monto
	CurrencyCode             string  `json:"currency_code" validate:"required"`           // código de moneda - NOT NULL
	TotalBeforeSale          float64 `json:"total_before_sale" validate:"gte=0"`          // total antes de venta
	SubtotalWithoutDiscounts float64 `json:"subtotal_without_discounts" validate:"gte=0"` // subtotal sin descuentos
	Percentage               float64 `json:"percentage" validate:"gte=0,lte=100"`         // porcentaje (0-100)
	Total                    float64 `json:"total" validate:"gte=0"`                      // total del descuento
	TotalWithTaxes           float64 `json:"total_with_taxes" validate:"gte=0"`           // total con impuestos
}

// AdditionalDataDTO represents optional additional key-value data
// Represents: información adicional opcional
type AdditionalDataDTO struct {
	Key   string `json:"key" validate:"required"`   // clave - NOT NULL
	Value string `json:"value" validate:"required"` // valor - NOT NULL
}

// LocationToStoreDTO contains storage location information
type LocationToStoreDTO struct {
	URL    string    `json:"url" validate:"required"`    // URL del archivo - NOT NULL
	Server ServerDTO `json:"server" validate:"required"` // credenciales del servidor - NOT NULL
}

// ServerDTO contains server credentials for storage
type ServerDTO struct {
	Host string `json:"host" validate:"required,url"` // host del servidor - NOT NULL (must be valid URL)
	User string `json:"user" validate:"required"`     // usuario - NOT NULL
	Pass string `json:"pass" validate:"required"`     // contraseña - NOT NULL
}

// Validation helper method
func (dto GenerateInvoiceRequestDTO) Validate() error {
	// Add validation logic here if needed
	return nil
}

// Conversion method to transform DTO to the existing model structure
func (dto *GenerateInvoiceRequestDTO) ToGenerateInvoiceRequest(company *subscription_model.Company) (*GenerateInvoiceRequest, error) {
	invoice, err := dto.toInvoiceModel(company)
	if err != nil {
		return nil, err
	}

	return &GenerateInvoiceRequest{
		Invoice: invoice,
	}, nil
}

func (dto GenerateInvoiceRequestDTO) toInvoiceModel(company *subscription_model.Company) (*model.Invoice, error) {
	fullName := dto.Client.Name
	if dto.Client.LastName != "" {
		fullName = dto.Client.Name + " " + dto.Client.LastName
	}

	client := model.NewClientInfo(
		dto.Client.ClientID,
		fullName,
		dto.Client.Email,
		dto.Client.Address,
		dto.Client.Phone,
		dto.Client.GovernmentIDType,
		dto.Client.GovernmentIDNumber,
	)

	// Validate required IDs
	if dto.PointOfSale.CompanyID == "" {
		return nil, fmt.Errorf("company ID is required")
	}
	if dto.PointOfSale.BranchOfficeID == "" {
		return nil, fmt.Errorf("branch office ID is required")
	}
	if dto.PointOfSale.PointOfSaleID == "" {
		return nil, fmt.Errorf("point of sale ID is required")
	}

	// Find branch office from company
	var branchOffice *subscription_model.BranchOffice
	for _, branch := range company.GetBranchOffices() {
		if branch.GetUniqueNumber() == dto.PointOfSale.BranchOfficeID {
			branchOffice = &branch
			break
		}
	}
	if branchOffice == nil {
		return nil, fmt.Errorf("branch office not found with ID: %s", dto.PointOfSale.BranchOfficeID)
	}

	// Find point of sale from branch office
	var pointOfSaleObj *subscription_model.PointOfSale
	for _, pos := range branchOffice.GetPointsOfSales() {
		if pos.GetUniqueNumber() == dto.PointOfSale.PointOfSaleID {
			pointOfSaleObj = &pos
			break
		}
	}
	if pointOfSaleObj == nil {
		return nil, fmt.Errorf("point of sale not found with ID: %s in branch office: %s",
			dto.PointOfSale.PointOfSaleID, dto.PointOfSale.BranchOfficeID)
	}

	// Convert point of sale information using the fetched objects
	pointOfSale := model.NewPointOfSaleInfo(
		company,
		branchOffice,
		pointOfSaleObj,
	)
	if dto.PointOfSale.Sequential > 0 {
		pointOfSale.SetExplicitSequential(dto.PointOfSale.Sequential)
	}

	// Convert created_at string to time.Time
	createdAt, err := time.Parse("2006-01-02 15:04:05", dto.Details.CreatedAt)
	if err != nil {
		// Fallback to current time if parsing fails
		createdAt = time.Now()
	}

	// Convert order details
	orderDetails := model.NewOrderDetails(
		dto.Details.OrderID,
		createdAt,
		dto.convertItems(dto.Details.Items),
	)

	// Convert payment information - map to PaymentMethod structure
	paymentInfo := dto.convertPaymentInfoToMethods()

	// Calculate totals from the payment data
	totals := dto.calculateTotalsFromPayments()

	// Convert additional data
	additionalData := dto.convertAdditionalData()

	// Create and return the Invoice model
	return model.NewInvoice(
		dto.TransactionDate,
		*pointOfSale,
		client,
		*orderDetails,
		*paymentInfo,
		*totals,
		additionalData,
	), nil
}

// Convert PaymentInfo to match model's PaymentMethod[] expectation
func (dto GenerateInvoiceRequestDTO) convertPaymentInfoToMethods() *model.PaymentInfo {
	var methods []model.PaymentMethod
	for _, pm := range dto.Payments.PaymentMethods {
		method := model.NewPaymentMethod(pm.Method, pm.Amount, map[string]string{})
		if method != nil {
			methods = append(methods, *method)
		}
	}
	return model.NewPaymentInfo(methods)
}

// Calculate totals from payment data since model expects Totals object
func (dto GenerateInvoiceRequestDTO) calculateTotalsFromPayments() *model.Totals {
	allTaxes := dto.convertTaxes(dto.Totals.Taxes)
	return model.NewTotals(
		dto.Totals.SubtotalWithoutTaxes,
		dto.Totals.DiscountsValue,
		dto.Totals.SubtotalWithoutTaxes - dto.Totals.DiscountsValue,
		dto.Totals.TaxValue,
		dto.Totals.Total,
		allTaxes,
	)
}

// Helper method to convert items with proper price mapping
func (dto GenerateInvoiceRequestDTO) convertItems(itemsDTO []ItemDTO) []model.Item {
	items := make([]model.Item, len(itemsDTO))
	for i, itemDTO := range itemsDTO {
		items[i] = *model.NewItem(
			itemDTO.ItemID,
			itemDTO.ItemName,
			itemDTO.ItemDescription,
			itemDTO.ItemQuantity,
			dto.convertItemPrice(itemDTO.Price),
		)
	}
	return items
}

// Convert ItemPriceDTO to model price structure
func (dto GenerateInvoiceRequestDTO) convertItemPrice(priceDTO ItemPriceDTO) *model.ItemPrice {
	// Convert per item price details
	perItemPrice := model.NewSinglePriceDetail(
		priceDTO.PerItem.SubtotalWithoutTaxes,
		priceDTO.PerItem.DiscountPercentage,
		priceDTO.PerItem.DiscountsValue,
		priceDTO.PerItem.SubtotalIncludeDiscounts,
		priceDTO.PerItem.TaxValue,
		priceDTO.PerItem.Total,
		dto.convertTaxes(priceDTO.PerItem.Taxes),
	)

	// Convert total price details
	totalPrice := model.NewTotalPriceDetail(
		priceDTO.TotalPrice.SubtotalWithoutTaxes,
		priceDTO.TotalPrice.DiscountPercentage,
		priceDTO.TotalPrice.DiscountsValue,
		priceDTO.TotalPrice.SubtotalIncludeDiscounts,
		priceDTO.TotalPrice.TaxValue,
		priceDTO.TotalPrice.Total,
		dto.convertTaxes(priceDTO.TotalPrice.Taxes),
	)

	return model.NewItemPrice(*perItemPrice, *totalPrice)
}

func (dto GenerateInvoiceRequestDTO) convertTaxes(taxesDTO []TaxDTO) []model.Tax {
	taxes := make([]model.Tax, len(taxesDTO))
	for i, taxDTO := range taxesDTO {
		taxes[i] = *model.NewTax( // Fixed: consistent with expected return type
			taxDTO.TaxName,
			taxDTO.TaxCode,
			taxDTO.TaxPercentage,
			taxDTO.TotalTaxValue,
			taxDTO.BaseAmount,
		)
	}
	return taxes
}

// Convert additional data
func (dto GenerateInvoiceRequestDTO) convertAdditionalData() []model.AdditionalData {
	additionalData := make([]model.AdditionalData, len(dto.AdditionalData))
	for i, data := range dto.AdditionalData {
		additionalData[i] = *model.NewAdditionalData(data.Key, data.Value) // Fixed: consistent with expected return type
	}
	return additionalData
}
