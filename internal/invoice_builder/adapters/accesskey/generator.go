package accesskey

import (
	"fmt"
	"strconv"
	"time"
)

type Generator struct {
	environment  string
	emissionType string
	numericCode  string
}

type Config struct {
	Environment  string
	EmissionType string
	NumericCode  string
}

func NewGenerator(config Config) *Generator {
	return &Generator{
		environment:  config.Environment,
		emissionType: config.EmissionType,
		numericCode:  config.NumericCode,
	}
}

// GenerateParams contains all parameters needed to generate an access key
type GenerateParams struct {
	Date              time.Time // Transaction date
	DocumentType      string    // "01" for invoice, "04" for credit note, etc.
	RUC               string    // 13-digit tax identification number
	EstablishmentCode string    // 3-digit establishment code
	EmissionPointCode string    // 3-digit emission point code
	Sequential        string    // 9-digit sequential number
}

// Generate creates a complete access key with verification digit
func (g *Generator) Generate(params GenerateParams) (string, error) {
	// Validate inputs
	if err := g.validateParams(params); err != nil {
		return "", fmt.Errorf("invalid parameters: %w", err)
	}

	// Format date as ddmmyyyy
	formattedDate := params.Date.Format("02012006")

	// Build series (establishment + emission point)
	series := params.EstablishmentCode + params.EmissionPointCode

	// Pad sequential to 9 digits
	sequential := fmt.Sprintf("%09s", params.Sequential)

	// Build access key without verification digit
	accessKeyNoVerif := formattedDate +
		params.DocumentType +
		params.RUC +
		g.environment +
		series +
		sequential +
		g.numericCode +
		g.emissionType

	// Calculate verification digit
	verificationDigit := g.calculateVerificationDigit(accessKeyNoVerif)

	// Return complete access key
	return accessKeyNoVerif + strconv.Itoa(verificationDigit), nil
}

// validateParams ensures all required parameters are valid
func (g *Generator) validateParams(params GenerateParams) error {
	if len(params.RUC) != 13 {
		return fmt.Errorf("RUC must be 13 digits, got %d", len(params.RUC))
	}
	if len(params.DocumentType) != 2 {
		return fmt.Errorf("document type must be 2 digits, got %d", len(params.DocumentType))
	}
	if len(params.EstablishmentCode) != 3 {
		return fmt.Errorf("establishment code must be 3 digits, got %d", len(params.EstablishmentCode))
	}
	if len(params.EmissionPointCode) != 3 {
		return fmt.Errorf("emission point code must be 3 digits, got %d", len(params.EmissionPointCode))
	}
	if len(g.numericCode) != 8 {
		return fmt.Errorf("numeric code must be 8 digits, got %d", len(g.numericCode))
	}
	return nil
}

// calculateVerificationDigit implements the modulo 11 algorithm
func (g *Generator) calculateVerificationDigit(key string) int {
	factors := []int{2, 3, 4, 5, 6, 7}
	total := 0
	factorIndex := 0

	// Process digits from right to left
	for i := len(key) - 1; i >= 0; i-- {
		digit, _ := strconv.Atoi(string(key[i]))
		total += digit * factors[factorIndex]
		factorIndex = (factorIndex + 1) % len(factors)
	}

	residue := total % 11
	verificationDigit := 11 - residue

	if verificationDigit == 10 {
		return 1
	} else if verificationDigit == 11 {
		return 0
	}
	return verificationDigit
}
