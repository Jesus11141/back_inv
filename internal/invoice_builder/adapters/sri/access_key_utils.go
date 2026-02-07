package sri

import (
	"crypto/rand"
	"math/big"
	"strconv"
	"strings"
	"time"
)

func GenerateAccessKey(
	date time.Time,
	documentType string, // "01" = factura
	ruc string,
	environment string, // "1" = pruebas, "2" = producción
	establishment string, // código establecimiento (3 dígitos)
	emissionPoint string, // código punto emisión (3 dígitos)
	sequential string, // número secuencial (9 dígitos)
	emissionType string, // "1" = normal
) string {

	numericCode := generateNumericCode()

	keyWithoutDigit := buildKeyWithoutVerificationDigit(
		date,
		documentType,
		ruc,
		environment,
		establishment,
		emissionPoint,
		sequential,
		numericCode,
		emissionType,
	)

	verificationDigit := calculateVerificationDigit(keyWithoutDigit)

	return keyWithoutDigit + strconv.Itoa(verificationDigit)
}

func generateNumericCode() string {

	min := big.NewInt(10000000)
	max := big.NewInt(99999999)

	diff := new(big.Int).Sub(max, min)
	diff.Add(diff, big.NewInt(1))

	n, err := rand.Int(rand.Reader, diff)
	if err != nil {
		return "12345678" // fallback
	}

	n.Add(n, min)
	return n.String()
}

func buildKeyWithoutVerificationDigit(
	date time.Time,
	documentType,
	ruc,
	environment,
	establishment,
	emissionPoint,
	sequential,
	numericCode,
	emissionType string,
) string {
	formattedDate := date.Format("02012006")

	parts := []string{
		formattedDate,
		padLeft(documentType, 2),
		padLeft(ruc, 13),
		environment,
		padLeft(establishment, 3),
		padLeft(emissionPoint, 3),
		padLeft(sequential, 9),
		padLeft(numericCode, 8),
		emissionType,
	}

	return strings.Join(parts, "")
}

func calculateVerificationDigit(key string) int {
	factors := []int{2, 3, 4, 5, 6, 7}
	total := 0
	factorIndex := 0

	for i := len(key) - 1; i >= 0; i-- {
		digit, _ := strconv.Atoi(string(key[i]))
		total += digit * factors[factorIndex]
		factorIndex = (factorIndex + 1) % len(factors)
	}

	residue := total % 11
	verificationDigit := 11 - residue

	if verificationDigit == 10 {
		return 1
	}
	if verificationDigit == 11 {
		return 0
	}

	return verificationDigit
}

func padLeft(value string, length int) string {
	if len(value) >= length {
		return value
	}
	return strings.Repeat("0", length-len(value)) + value
}
