package model

type Environment string

const (
	EnvironmentTest       Environment = "1" // Prueba
	EnvironmentProduction Environment = "2" // Producción
)

type PointOfSale struct {
	namePOS         string
	numberUnique    string
	environment     Environment
	comprobantTypes []ComprobantType
}

func NewPointOfSale(namePOS, numberUnique string, environment Environment) PointOfSale {
	return PointOfSale{
		namePOS:         namePOS,
		numberUnique:    numberUnique,
		environment:     environment,
		comprobantTypes: make([]ComprobantType, 0),
	}
}

func NewPointOfSaleWithComprobants(namePOS, numberUnique string, environment Environment, comprobantTypes []ComprobantType) PointOfSale {
	return PointOfSale{
		namePOS:         namePOS,
		numberUnique:    numberUnique,
		environment:     environment,
		comprobantTypes: comprobantTypes,
	}
}

func (p *PointOfSale) GetNamePOS() string {
	return p.namePOS
}

func (p *PointOfSale) GetUniqueNumber() string {
	return p.numberUnique
}

func (p *PointOfSale) GetEnvironment() Environment {
	return p.environment
}

func (p *PointOfSale) GetComprobantTypes() []ComprobantType {
	return p.comprobantTypes
}

func (p *PointOfSale) GetComprobantTypeByCode(code string) ComprobantType {
	var foundComprobantType ComprobantType
	for _, comprobantType := range p.comprobantTypes {
		if comprobantType.code == code {
			foundComprobantType = comprobantType
			break
		}
	}
	return foundComprobantType
}

func (p *PointOfSale) SetNamePOS(name string) {
	p.namePOS = name
}

func (p *PointOfSale) SetUniqueNumber(number string) {
	p.numberUnique = number
}

func (p *PointOfSale) SetEnvironment(env Environment) {
	p.environment = env
}

func (p *PointOfSale) SetComprobantTypes(comprobantTypes []ComprobantType) {
	p.comprobantTypes = comprobantTypes
}

func (p *PointOfSale) AddComprobantType(comprobantType ComprobantType) {
	p.comprobantTypes = append(p.comprobantTypes, comprobantType)
}
