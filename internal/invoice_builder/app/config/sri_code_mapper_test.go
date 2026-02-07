package config

import (
	"testing"
)

func TestSRICodeMapper_GetTaxCodes(t *testing.T) {
	mapper := NewSRICodeMapper()

	tests := []struct {
		name              string
		taxPercentage     float64
		expectedCodigo    string
		expectedCodigoPct string
	}{
		{
			name:              "IVA 0%",
			taxPercentage:     0.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "0",
		},
		{
			name:              "IVA 5%",
			taxPercentage:     5.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "5",
		},
		{
			name:              "IVA 15%",
			taxPercentage:     15.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "4",
		},
		{
			name:              "Unknown percentage defaults to IVA 15%",
			taxPercentage:     12.0,
			expectedCodigo:    "2",
			expectedCodigoPct: "4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codigo, codigoPct := mapper.GetTaxCodes(tt.taxPercentage)

			if codigo != tt.expectedCodigo {
				t.Errorf("GetTaxCodes() codigo = %v, want %v", codigo, tt.expectedCodigo)
			}

			if codigoPct != tt.expectedCodigoPct {
				t.Errorf("GetTaxCodes() codigoPct = %v, want %v", codigoPct, tt.expectedCodigoPct)
			}
		})
	}
}

func TestSRICodeMapper_GetCurrencyName(t *testing.T) {
	mapper := NewSRICodeMapper()

	tests := []struct {
		name             string
		currencyCode     string
		expectedCurrency string
	}{
		{
			name:             "USD",
			currencyCode:     "USD",
			expectedCurrency: "DOLAR",
		},
		{
			name:             "DOLAR",
			currencyCode:     "DOLAR",
			expectedCurrency: "DOLAR",
		},
		{
			name:             "EUR",
			currencyCode:     "EUR",
			expectedCurrency: "EURO",
		},
		{
			name:             "Unknown currency defaults to DOLAR",
			currencyCode:     "GBP",
			expectedCurrency: "DOLAR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			currency := mapper.GetCurrencyName(tt.currencyCode)

			if currency != tt.expectedCurrency {
				t.Errorf("GetCurrencyName() = %v, want %v", currency, tt.expectedCurrency)
			}
		})
	}
}

func TestNewSRICodeMapper(t *testing.T) {
	mapper := NewSRICodeMapper()

	if mapper == nil {
		t.Fatal("NewSRICodeMapper() returned nil")
	}

	// Verify that all maps are initialized
	if mapper.taxCodes == nil {
		t.Error("taxCodes map is nil")
	}

	if mapper.idTypes == nil {
		t.Error("idTypes map is nil")
	}

	if mapper.currencies == nil {
		t.Error("currencies map is nil")
	}

	// Verify that maps have expected entries
	if len(mapper.taxCodes) == 0 {
		t.Error("taxCodes map is empty")
	}

	if len(mapper.idTypes) == 0 {
		t.Error("idTypes map is empty")
	}

	if len(mapper.currencies) == 0 {
		t.Error("currencies map is empty")
	}
}
