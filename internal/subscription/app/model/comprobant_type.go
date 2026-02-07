package model

type ComprobantType struct {
	code       string
	sequential int
}

func NewComprobantType(code string, sequential int) ComprobantType {
	return ComprobantType{
		code:       code,
		sequential: sequential,
	}
}

// Getters
func (c ComprobantType) GetCode() string {
	return c.code
}

func (c ComprobantType) GetSequential() int {
	return c.sequential
}

// Setters
func (c *ComprobantType) SetCode(code string) {
	c.code = code
}

func (c *ComprobantType) SetSequential(sequential int) {
	c.sequential = sequential
}
