package model

// ItemPrice holds the detailed pricing information for a single item.
type ItemPrice struct {
	singlePriceDetail SinglePriceDetail
	totalPriceDetail  TotalPriceDetail
}

func NewItemPrice(singlePriceDetail SinglePriceDetail, totalPriceDetail TotalPriceDetail) *ItemPrice {
	return &ItemPrice{
		singlePriceDetail: singlePriceDetail,
		totalPriceDetail:  totalPriceDetail,
	}
}

func (p *ItemPrice) GetSinglePriceDetail() SinglePriceDetail {
	return p.singlePriceDetail
}

func (p *ItemPrice) GetTotalPriceDetail() TotalPriceDetail {
	return p.totalPriceDetail
}
