package model

// SinglePriceDetail contains pricing information for a single unit
type SinglePriceDetail struct {
	SubtotalWithoutTaxes     float64 `json:"subtotal_without_taxes"`
	DiscountPercentage       float64 `json:"discount_percentage"`
	DiscountsValue           float64 `json:"discounts_value"`
	SubtotalIncludeDiscounts float64 `json:"subtotal_include_discounts"`
	TaxValue                 float64 `json:"tax_value"`
	Total                    float64 `json:"total"`
	Taxes                    []Tax   `json:"taxes"`
}

func NewSinglePriceDetail(subtotalWithoutTaxes, discountPercentage, discountsValue, subtotalIncludeDiscounts, taxValue, total float64, taxes []Tax) *SinglePriceDetail {
	return &SinglePriceDetail{
		SubtotalWithoutTaxes:     subtotalWithoutTaxes,
		DiscountPercentage:       discountPercentage,
		DiscountsValue:           discountsValue,
		SubtotalIncludeDiscounts: subtotalIncludeDiscounts,
		TaxValue:                 taxValue,
		Total:                    total,
		Taxes:                    taxes,
	}
}

func (s *SinglePriceDetail) GetSubtotalWithoutTaxes() float64 {
	return s.SubtotalWithoutTaxes
}

func (s *SinglePriceDetail) GetDiscountPercentage() float64 {
	return s.DiscountPercentage
}

func (s *SinglePriceDetail) GetDiscountsValue() float64 {
	return s.DiscountsValue
}

func (s *SinglePriceDetail) GetSubtotalIncludeDiscounts() float64 {
	return s.SubtotalIncludeDiscounts
}

func (s *SinglePriceDetail) GetTaxValue() float64 {
	return s.TaxValue
}

func (s *SinglePriceDetail) GetTotal() float64 {
	return s.Total
}

func (s *SinglePriceDetail) GetTaxes() []Tax {
	return s.Taxes
}

func (s *SinglePriceDetail) SetSubtotalWithoutTaxes(subtotalWithoutTaxes float64) {
	s.SubtotalWithoutTaxes = subtotalWithoutTaxes
}

func (s *SinglePriceDetail) SetDiscountPercentage(discountPercentage float64) {
	s.DiscountPercentage = discountPercentage
}

func (s *SinglePriceDetail) SetDiscountsValue(discountsValue float64) {
	s.DiscountsValue = discountsValue
}

func (s *SinglePriceDetail) SetSubtotalIncludeDiscounts(subtotalIncludeDiscounts float64) {
	s.SubtotalIncludeDiscounts = subtotalIncludeDiscounts
}

func (s *SinglePriceDetail) SetTaxValue(taxValue float64) {
	s.TaxValue = taxValue
}

func (s *SinglePriceDetail) SetTotal(total float64) {
	s.Total = total
}

func (s *SinglePriceDetail) SetTaxes(taxes []Tax) {
	s.Taxes = taxes
}
