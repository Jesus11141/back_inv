package model

// PaymentInfo holds information about how the invoice was paid.
type PaymentInfo struct {
	paymentMethods []PaymentMethod
}

// PaymentMethod describes a single form of payment.
type PaymentMethod struct {
	method  string
	amount  float64
	details map[string]string
}

func NewPaymentInfo(methods []PaymentMethod) *PaymentInfo {
	return &PaymentInfo{paymentMethods: methods}
}

func (p *PaymentInfo) GetPaymentMethods() []PaymentMethod {
	return p.paymentMethods
}

func NewPaymentMethod(method string, amount float64, details map[string]string) *PaymentMethod {
	return &PaymentMethod{
		method:  method,
		amount:  amount,
		details: details,
	}
}

func (p *PaymentMethod) GetMethod() string {
	return p.method
}

func (p *PaymentMethod) GetAmount() float64 {
	return p.amount
}

func (p *PaymentMethod) GetDetails() map[string]string {
	return p.details
}
