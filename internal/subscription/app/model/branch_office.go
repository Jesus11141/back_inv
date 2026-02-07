package model

type BranchOffice struct {
	nombreComercial string
	numberUnique    string
	address         string
	pointsOfSales   []PointOfSale
}

func NewBranchOffice(nombreComercial, numberUnique, address string) BranchOffice {
	return BranchOffice{
		nombreComercial: nombreComercial,
		numberUnique:    numberUnique,
		address:         address,
		pointsOfSales:   make([]PointOfSale, 0),
	}
}

func NewBranchOfficeWithPoints(nombreComercial, numberUnique, address string, pointsOfSales []PointOfSale) BranchOffice {
	return BranchOffice{
		nombreComercial: nombreComercial,
		numberUnique:    numberUnique,
		address:         address,
		pointsOfSales:   pointsOfSales,
	}
}

func (b *BranchOffice) GetTradeName() string {
	return b.nombreComercial
}

func (b *BranchOffice) GetUniqueNumber() string {
	return b.numberUnique
}

func (b *BranchOffice) GetAddress() string {
	return b.address
}

func (b *BranchOffice) GetPointsOfSales() []PointOfSale {
	return b.pointsOfSales
}

func (b *BranchOffice) SetTradeName(nombre string) {

	b.nombreComercial = nombre
}

func (b *BranchOffice) SetUniqueNumber(number string) {
	b.numberUnique = number
}

func (b *BranchOffice) SetAddress(address string) {
	b.address = address
}

func (b *BranchOffice) SetPointsOfSales(points []PointOfSale) {
	b.pointsOfSales = points
}

func (b *BranchOffice) AddPointOfSale(pos PointOfSale) {
	b.pointsOfSales = append(b.pointsOfSales, pos)
}

func (b *BranchOffice) GetPointOfSaleByNumber(number string) *PointOfSale {
	for i := range b.pointsOfSales {
		if b.pointsOfSales[i].GetUniqueNumber() == number {
			return &b.pointsOfSales[i]
		}
	}
	return nil
}
