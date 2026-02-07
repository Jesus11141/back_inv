package config

// SRICodeMapper provides mapping between business data and SRI official codes
type SRICodeMapper struct {
	taxCodes   map[float64]TaxCodeMapping
	idTypes    map[string]string
	currencies map[string]string
}

// TaxCodeMapping represents SRI tax code structure
type TaxCodeMapping struct {
	SRICode           string  // "2" for IVA, "3" for ICE, etc.
	SRIPercentageCode string  // "0", "2", "3", "4", "5" for different rates
	TaxPercentage     float64 // Actual percentage
	TaxName           string  // "IVA 15%", "IVA 0%", etc.
}

// NewSRICodeMapper creates a new instance with initialized mappings
func NewSRICodeMapper() *SRICodeMapper {
	return &SRICodeMapper{
		taxCodes:   initTaxCodes(),
		currencies: initCurrencies(),
	}
}

// initTaxCodes initializes tax code mappings based on SRI regulations
func initTaxCodes() map[float64]TaxCodeMapping {
	return map[float64]TaxCodeMapping{
		0.0: {
			SRICode:           "2",
			SRIPercentageCode: "0",
			TaxPercentage:     0.0,
			TaxName:           "IVA 0%",
		},
		5.0: {
			SRICode:           "2",
			SRIPercentageCode: "5",
			TaxPercentage:     5.0,
			TaxName:           "IVA 5%",
		},
		12.0: {
			SRICode:           "2",
			SRIPercentageCode: "2",
			TaxPercentage:     12.0,
			TaxName:           "IVA 12%",
		},
		15.0: {
			SRICode:           "2",
			SRIPercentageCode: "4",
			TaxPercentage:     15.0,
			TaxName:           "IVA 15%",
		},
		// Can be extended for other tax types (ICE, IRBPNR, etc.)
	}
}

// initCurrencies initializes currency code mappings
func initCurrencies() map[string]string {
	return map[string]string{
		"USD":   "DOLAR",
		"DOLAR": "DOLAR",
		"EUR":   "EURO",
	}
}

// GetTaxCodes returns SRI tax codes for a given tax percentage
func (m *SRICodeMapper) GetTaxCodes(taxPercentage float64) (codigo, codigoPorcentaje string) {
	if mapping, exists := m.taxCodes[taxPercentage]; exists {
		return mapping.SRICode, mapping.SRIPercentageCode
	}

	// Default to IVA 15% if not found
	return "2", "4"
}

// GetCurrencyName returns SRI currency name for a currency code
func (m *SRICodeMapper) GetCurrencyName(currencyCode string) string {
	if currency, exists := m.currencies[currencyCode]; exists {
		return currency
	}

	// Default to DOLAR
	return "DOLAR"
}
