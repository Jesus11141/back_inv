package model

// Tax represents a single tax applied to an item.
type Tax struct {
	taxName       string
	taxCode       string
	taxPercentage float64
	totalTaxValue float64
	baseAmount    float64
}

func NewTax(taxName, taxCode string, taxPercentage, totalTaxValue, baseAmount float64) *Tax {
	return &Tax{
		taxName:       taxName,
		taxCode:       taxCode,
		taxPercentage: taxPercentage,
		totalTaxValue: totalTaxValue,
		baseAmount:    baseAmount,
	}
}

func (t *Tax) GetTaxName() string {
	return t.taxName
}

func (t *Tax) GetTaxCode() string {
	return t.taxCode
}

func (t *Tax) GetTaxPercentage() float64 {
	return t.taxPercentage
}

func (t *Tax) GetTotalTaxValue() float64 {
	return t.totalTaxValue
}

func (t *Tax) GetBaseAmount() float64 {
	return t.baseAmount
}
