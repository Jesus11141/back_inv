package model

import "time"

type Invoice struct {
	transactionDate time.Time
	pointOfSale     PointOfSaleInfo
	client          ClientInfo
	details         OrderDetails
	payments        PaymentInfo
	totals          Totals
	additionalData  []AdditionalData
	accessKey       string
}

func NewInvoice(
	transactionDate time.Time,
	pointOfSale PointOfSaleInfo,
	client ClientInfo,
	details OrderDetails,
	payments PaymentInfo,
	totals Totals,
	additionalData []AdditionalData,
) *Invoice {
	return &Invoice{
		transactionDate: transactionDate,
		pointOfSale:     pointOfSale,
		client:          client,
		details:         details,
		payments:        payments,
		totals:          totals,
		additionalData:  additionalData,
	}
}

func (i *Invoice) GetTransactionDate() time.Time {
	return i.transactionDate
}

func (i *Invoice) GetPointOfSaleInfo() PointOfSaleInfo {
	return i.pointOfSale
}

func (i *Invoice) GetClient() ClientInfo {
	return i.client
}

func (i *Invoice) GetDetails() OrderDetails {
	return i.details
}

func (i *Invoice) GetPayments() PaymentInfo {
	return i.payments
}

func (i *Invoice) GetTotals() Totals {
	return i.totals
}

func (i *Invoice) GetAdditionalData() []AdditionalData {
	return i.additionalData
}

func (i *Invoice) SetClient(client ClientInfo) {
	i.client = client
}

func (i *Invoice) GetAccessKey() string {
	return i.accessKey
}

func (i *Invoice) SetAccessKey(accessKey string) {
	i.accessKey = accessKey
}
