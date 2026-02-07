package model

import (
	"testing"
)

func TestCompany_GetSetCurrency(t *testing.T) {
	company := NewCompany("Test Company", "Address", "1234567890001", "test@test.com", "0999999999")

	// Test default currency
	if currency := company.GetCurrency(); currency != "DOLAR" {
		t.Errorf("Default currency = %v, want DOLAR", currency)
	}

	// Test setting currency
	company.SetCurrency("EUR")
	if currency := company.GetCurrency(); currency != "EUR" {
		t.Errorf("After SetCurrency(EUR), got %v, want EUR", currency)
	}
}

func TestCompany_GetSetObligadoContabilidad(t *testing.T) {
	company := NewCompany("Test Company", "Address", "1234567890001", "test@test.com", "0999999999")

	// Test default value
	if obligado := company.GetObligadoContabilidad(); obligado != false {
		t.Errorf("Default obligadoContabilidad = %v, want false", obligado)
	}

	// Test default string representation
	if obligadoStr := company.GetObligadoContabilidadString(); obligadoStr != "NO" {
		t.Errorf("Default obligadoContabilidad string = %v, want NO", obligadoStr)
	}

	// Test setting to true
	company.SetObligadoContabilidad(true)
	if obligado := company.GetObligadoContabilidad(); obligado != true {
		t.Errorf("After SetObligadoContabilidad(true), got %v, want true", obligado)
	}

	// Test string representation when true
	if obligadoStr := company.GetObligadoContabilidadString(); obligadoStr != "SI" {
		t.Errorf("After setting to true, string = %v, want SI", obligadoStr)
	}

	// Test setting back to false
	company.SetObligadoContabilidad(false)
	if obligadoStr := company.GetObligadoContabilidadString(); obligadoStr != "NO" {
		t.Errorf("After setting to false, string = %v, want NO", obligadoStr)
	}
}

func TestNewCompanyComplete(t *testing.T) {
	typeTaxpayer := NewTypeTaxpayer("Contribuyente Especial", "CE", "Info")
	branchOffices := []BranchOffice{
		NewBranchOffice("Branch 1", "001", "Address 1"),
	}

	company := NewCompanyComplete(
		"comp-123",
		"Test Company",
		"Main Address",
		"1234567890001",
		"test@company.com",
		"0999999999",
		"USD",
		true,
		typeTaxpayer,
		branchOffices,
	)

	// Verify all fields
	if company.GetID() != "comp-123" {
		t.Errorf("ID = %v, want comp-123", company.GetID())
	}

	if company.GetCompanyName() != "Test Company" {
		t.Errorf("Name = %v, want Test Company", company.GetCompanyName())
	}

	if company.GetCurrency() != "USD" {
		t.Errorf("Currency = %v, want USD", company.GetCurrency())
	}

	if company.GetObligadoContabilidad() != true {
		t.Errorf("ObligadoContabilidad = %v, want true", company.GetObligadoContabilidad())
	}

	if company.GetObligadoContabilidadString() != "SI" {
		t.Errorf("ObligadoContabilidadString = %v, want SI", company.GetObligadoContabilidadString())
	}

	if len(company.GetBranchOffices()) != 1 {
		t.Errorf("BranchOffices count = %v, want 1", len(company.GetBranchOffices()))
	}
}

func TestNewCompany_DefaultValues(t *testing.T) {
	company := NewCompany("Test", "Address", "1234567890001", "test@test.com", "0999999999")

	// Verify defaults
	if company.GetCurrency() != "DOLAR" {
		t.Errorf("Default currency = %v, want DOLAR", company.GetCurrency())
	}

	if company.GetObligadoContabilidad() != false {
		t.Errorf("Default obligadoContabilidad = %v, want false", company.GetObligadoContabilidad())
	}

	if company.GetObligadoContabilidadString() != "NO" {
		t.Errorf("Default obligadoContabilidad string = %v, want NO", company.GetObligadoContabilidadString())
	}
}

func TestNewCompanyWithID_DefaultValues(t *testing.T) {
	company := NewCompanyWithID("id-123", "Test", "Address", "1234567890001", "test@test.com", "0999999999")

	// Verify ID is set
	if company.GetID() != "id-123" {
		t.Errorf("ID = %v, want id-123", company.GetID())
	}

	// Verify defaults
	if company.GetCurrency() != "DOLAR" {
		t.Errorf("Default currency = %v, want DOLAR", company.GetCurrency())
	}

	if company.GetObligadoContabilidad() != false {
		t.Errorf("Default obligadoContabilidad = %v, want false", company.GetObligadoContabilidad())
	}
}

func TestNewCompanyWithTypeTaxpayer_DefaultValues(t *testing.T) {
	typeTaxpayer := NewTypeTaxpayer("Special", "SP", "Info")
	company := NewCompanyWithTypeTaxpayer("Test", "Address", "1234567890001", "test@test.com", "0999999999", typeTaxpayer)

	// Verify type taxpayer is set
	tt := company.GetTypeTaxpayer()
	if tt.GetName() != "Special" {
		t.Errorf("TypeTaxpayer name = %v, want Special", tt.GetName())
	}

	// Verify defaults
	if company.GetCurrency() != "DOLAR" {
		t.Errorf("Default currency = %v, want DOLAR", company.GetCurrency())
	}

	if company.GetObligadoContabilidad() != false {
		t.Errorf("Default obligadoContabilidad = %v, want false", company.GetObligadoContabilidad())
	}
}
