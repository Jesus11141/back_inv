package model

type TypeTaxpayer struct {
	name           string
	code           string
	additionalInfo string
}

func NewTypeTaxpayer(name, code, additionalInfo string) TypeTaxpayer {
	return TypeTaxpayer{
		name:           name,
		code:           code,
		additionalInfo: additionalInfo,
	}
}

func (t *TypeTaxpayer) GetName() string {
	return t.name
}

func (t *TypeTaxpayer) GetCode() string {
	return t.code
}

func (t *TypeTaxpayer) GetAdditionalInfo() string {
	return t.additionalInfo
}

func (t *TypeTaxpayer) SetName(name string) {
	t.name = name
}

func (t *TypeTaxpayer) SetCode(code string) {
	t.code = code
}

func (t *TypeTaxpayer) SetAdditionalInfo(info string) {
	t.additionalInfo = info
}
