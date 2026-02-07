package model

// Totals represents the aggregated financial summary of the invoice.
type Totals struct {
	subtotalWithoutTaxes  float64
	discountsValue        float64
	subtotalWithDiscounts float64
	taxValue              float64
	total                 float64
	taxes                 []Tax
}

func NewTotals(
	subtotalWithoutTaxes float64,
	discountsValue float64,
	subtotalWithDiscounts float64,
	taxValue float64,
	total float64,
	taxes []Tax,
) *Totals {
	return &Totals{
		subtotalWithoutTaxes:  subtotalWithoutTaxes,
		discountsValue:        discountsValue,
		subtotalWithDiscounts: subtotalWithDiscounts,
		taxValue:              taxValue,
		total:                 total,
		taxes:                 taxes,
	}
}

func (t *Totals) GetSubtotalWithoutTaxes() float64 {
	return t.subtotalWithoutTaxes
}

func (t *Totals) GetDiscountsValue() float64 {
	return t.discountsValue
}

func (t *Totals) GetSubtotalWithDiscounts() float64 {
	return t.subtotalWithDiscounts
}

func (t *Totals) GetTaxValue() float64 {
	return t.taxValue
}

func (t *Totals) GetTotal() float64 {
	return t.total
}

func (t *Totals) GetTaxes() []Tax {
	return t.taxes
}
