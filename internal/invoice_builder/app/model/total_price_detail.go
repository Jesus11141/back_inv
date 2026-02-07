package model

// TotalPriceDetail contains pricing information for the total quantity
type TotalPriceDetail struct {
	SubtotalWithoutTaxes     float64 `json:"subtotal_without_taxes"`
	DiscountPercentage       float64 `json:"discount_percentage"`
	DiscountsValue           float64 `json:"discounts_value"`
	SubtotalIncludeDiscounts float64 `json:"subtotal_include_discounts"`
	TaxValue                 float64 `json:"tax_value"`
	Total                    float64 `json:"total"`
	Taxes                    []Tax   `json:"taxes"`
}

func NewTotalPriceDetail(subtotalWithoutTaxes, discountPercentage, discountsValue, subtotalIncludeDiscounts, taxValue, total float64, taxes []Tax) *TotalPriceDetail {
	return &TotalPriceDetail{
		SubtotalWithoutTaxes:     subtotalWithoutTaxes,
		DiscountPercentage:       discountPercentage,
		DiscountsValue:           discountsValue,
		SubtotalIncludeDiscounts: subtotalIncludeDiscounts,
		TaxValue:                 taxValue,
		Total:                    total,
		Taxes:                    taxes,
	}
}

func (t *TotalPriceDetail) GetSubtotalWithoutTaxes() float64 {
	return t.SubtotalWithoutTaxes
}

func (t *TotalPriceDetail) GetDiscountPercentage() float64 {
	return t.DiscountPercentage
}

func (t *TotalPriceDetail) GetDiscountsValue() float64 {
	return t.DiscountsValue
}

func (t *TotalPriceDetail) GetSubtotalIncludeDiscounts() float64 {
	return t.SubtotalIncludeDiscounts
}

func (t *TotalPriceDetail) GetTaxValue() float64 {
	return t.TaxValue
}

func (t *TotalPriceDetail) GetTotal() float64 {
	return t.Total
}

func (t *TotalPriceDetail) GetTaxes() []Tax {
	return t.Taxes
}

func (t *TotalPriceDetail) SetSubtotalWithoutTaxes(subtotalWithoutTaxes float64) {
	t.SubtotalWithoutTaxes = subtotalWithoutTaxes
}

func (t *TotalPriceDetail) SetDiscountPercentage(discountPercentage float64) {
	t.DiscountPercentage = discountPercentage
}

func (t *TotalPriceDetail) SetDiscountsValue(discountsValue float64) {
	t.DiscountsValue = discountsValue
}

func (t *TotalPriceDetail) SetSubtotalIncludeDiscounts(subtotalIncludeDiscounts float64) {
	t.SubtotalIncludeDiscounts = subtotalIncludeDiscounts
}

func (t *TotalPriceDetail) SetTaxValue(taxValue float64) {
	t.TaxValue = taxValue
}

func (t *TotalPriceDetail) SetTotal(total float64) {
	t.Total = total
}

func (t *TotalPriceDetail) SetTaxes(taxes []Tax) {
	t.Taxes = taxes
}
