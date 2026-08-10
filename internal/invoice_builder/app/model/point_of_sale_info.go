package model

import (
	"electrodocs/internal/subscription/app/model"
)

// PointOfSaleInfo contains information about the physical location and user who made the sale.
type PointOfSaleInfo struct {
	company            *model.Company
	branchOffice       *model.BranchOffice
	pointOfSale        *model.PointOfSale
	explicitSequential int
}

func NewPointOfSaleInfo(
	company *model.Company,
	branchOffice *model.BranchOffice,
	pointOfSale *model.PointOfSale,
) *PointOfSaleInfo {
	return &PointOfSaleInfo{
		company:      company,
		branchOffice: branchOffice,
		pointOfSale:  pointOfSale,
	}
}

func (p *PointOfSaleInfo) GetSequential() int {
	if p.explicitSequential > 0 {
		return p.explicitSequential
	}
	return p.pointOfSale.GetComprobantTypeByCode("01").GetSequential()
}

func (p *PointOfSaleInfo) SetExplicitSequential(seq int) {
	p.explicitSequential = seq
}

func (p *PointOfSaleInfo) GetCompany() *model.Company {
	return p.company
}

func (p *PointOfSaleInfo) GetBranchOffice() *model.BranchOffice {
	return p.branchOffice
}

func (p *PointOfSaleInfo) GetPointOfSale() *model.PointOfSale {
	return p.pointOfSale
}

func (p *PointOfSaleInfo) GetCompanyId() string {
	if p.company != nil {
		return p.company.GetCompanyID()
	}
	return ""
}

func (p *PointOfSaleInfo) GetCompanyName() string {
	if p.company != nil {
		return p.company.GetCompanyName()
	}
	return ""
}

func (p *PointOfSaleInfo) GetRUC() string {
	if p.company != nil {
		return p.company.GetGovIDNumber()
	}
	return ""
}

func (p *PointOfSaleInfo) GetAddress() string {
	if p.company != nil {
		return p.company.GetAddress()
	}
	return ""
}

func (p *PointOfSaleInfo) GetInvoiceNumber() string {
	// This might need to be generated based on point of sale logic
	// For now, returning a placeholder - this should be implemented based on your business rules
	return "001-001-000000001"
}

// Setters
func (p *PointOfSaleInfo) SetCompany(company *model.Company) {
	p.company = company
}

func (p *PointOfSaleInfo) SetBranchOfficeId(branchOffice *model.BranchOffice) {
	p.branchOffice = branchOffice
}

func (p *PointOfSaleInfo) SetPointOfSaleId(pointOfSale *model.PointOfSale) {
	p.pointOfSale = pointOfSale
}
