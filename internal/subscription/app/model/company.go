package model

type Company struct {
	id                   string
	name                 string
	address              string
	govIDNumber          string
	email                string
	phone                string
	currency             string // "DOLAR", "USD", etc.
	obligadoContabilidad bool   // true = "SI", false = "NO"
	typeTaxpayer         TypeTaxpayer
	branchOffices        []BranchOffice
}

func NewCompany(name, address, govIDNumber, email, phone string) Company {
	return Company{
		name:                 name,
		address:              address,
		govIDNumber:          govIDNumber,
		email:                email,
		phone:                phone,
		currency:             "DOLAR",        // Default currency
		obligadoContabilidad: false,          // Default to NO
		typeTaxpayer:         TypeTaxpayer{}, // Empty TypeTaxpayer
		branchOffices:        make([]BranchOffice, 0),
	}
}

func NewCompanyWithID(id, name, address, govIDNumber, email, phone string) Company {
	return Company{
		id:                   id,
		name:                 name,
		address:              address,
		govIDNumber:          govIDNumber,
		email:                email,
		phone:                phone,
		currency:             "DOLAR",        // Default currency
		obligadoContabilidad: false,          // Default to NO
		typeTaxpayer:         TypeTaxpayer{}, // Empty TypeTaxpayer
		branchOffices:        make([]BranchOffice, 0),
	}
}

func NewCompanyWithTypeTaxpayer(name, address, govIDNumber, companyEmail, phone string, typeTaxpayer TypeTaxpayer) Company {
	return Company{
		name:                 name,
		address:              address,
		govIDNumber:          govIDNumber,
		email:                companyEmail,
		phone:                phone,
		currency:             "DOLAR", // Default currency
		obligadoContabilidad: false,   // Default to NO
		typeTaxpayer:         typeTaxpayer,
		branchOffices:        make([]BranchOffice, 0),
	}
}

func NewCompanyComplete(id, name, address, govIDNumber, companyEmail, phone, currency string, obligadoContabilidad bool, typeTaxpayer TypeTaxpayer, branchOffices []BranchOffice) Company {
	return Company{
		id:                   id,
		name:                 name,
		address:              address,
		govIDNumber:          govIDNumber,
		email:                companyEmail,
		phone:                phone,
		currency:             currency,
		obligadoContabilidad: obligadoContabilidad,
		typeTaxpayer:         typeTaxpayer,
		branchOffices:        branchOffices,
	}
}

func (c *Company) GetID() string {
	return c.id
}

func (c *Company) GetCompanyID() string {
	return c.id
}

func (c *Company) GetName() string {
	return c.name
}

func (c *Company) GetCompanyName() string {
	return c.name
}

func (c *Company) GetAddress() string {
	return c.address
}

func (c *Company) GetCompanyAddress() string {
	return c.address
}

func (c *Company) GetGovIDNumber() string {
	return c.govIDNumber
}

func (c *Company) GetEmail() string {
	return c.email
}

func (c *Company) GetCompanyEmail() string {
	return c.email
}

func (c *Company) GetPhone() string {
	return c.phone
}

func (c *Company) GetCompanyPhone() string {
	return c.phone
}

func (c *Company) GetTypeTaxpayer() TypeTaxpayer {
	return c.typeTaxpayer
}

func (c *Company) GetBranchOffices() []BranchOffice {
	return c.branchOffices
}

func (c *Company) SetID(id string) {
	c.id = id
}

func (c *Company) SetCompanyName(name string) {
	c.name = name
}

func (c *Company) SetName(name string) {
	c.name = name
}

func (c *Company) SetAddress(address string) {
	c.address = address
}

func (c *Company) SetGovIDNumber(govID string) {
	c.govIDNumber = govID
}

func (c *Company) SetEmail(email string) {
	c.email = email
}

func (c *Company) SetCompanyEmail(email string) {
	c.email = email
}

func (c *Company) SetPhone(phone string) {
	c.phone = phone
}

func (c *Company) SetCompanyPhone(phone string) {
	c.phone = phone
}

func (c *Company) SetTypeTaxpayer(typeTaxpayer TypeTaxpayer) {
	c.typeTaxpayer = typeTaxpayer
}

func (c *Company) SetBranchOffices(branches []BranchOffice) {
	c.branchOffices = branches
}

func (c *Company) GetCurrency() string {
	return c.currency
}

func (c *Company) SetCurrency(currency string) {
	c.currency = currency
}

func (c *Company) GetObligadoContabilidad() bool {
	return c.obligadoContabilidad
}

func (c *Company) GetObligadoContabilidadString() string {
	if c.obligadoContabilidad {
		return "SI"
	}
	return "NO"
}

func (c *Company) SetObligadoContabilidad(obligado bool) {
	c.obligadoContabilidad = obligado
}

// Business methods
func (c *Company) AddBranchOffice(branch BranchOffice) {
	c.branchOffices = append(c.branchOffices, branch)
}

func (c *Company) GetBranchOfficeByNumber(number string) *BranchOffice {
	for i := range c.branchOffices {
		if c.branchOffices[i].GetUniqueNumber() == number {
			return &c.branchOffices[i]
		}
	}
	return nil
}
