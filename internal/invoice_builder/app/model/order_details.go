package model

import "time"

// OrderDetails contains the list of items and order metadata.
type OrderDetails struct {
	code      string
	createdAt time.Time
	items     []Item
}

func NewOrderDetails(code string, createdAt time.Time, items []Item) *OrderDetails {
	return &OrderDetails{
		code:      code,
		createdAt: createdAt,
		items:     items,
	}
}

func (d *OrderDetails) GetCode() string {
	return d.code
}

func (d *OrderDetails) GetCreatedAt() time.Time {
	return d.createdAt
}

func (d *OrderDetails) GetItems() []Item {
	return d.items
}

func (d *OrderDetails) SetCode(code string) {
	d.code = code
}

func (d *OrderDetails) SetCreatedAt(createdAt time.Time) {
	d.createdAt = createdAt
}

func (d *OrderDetails) SetItems(items []Item) {
	d.items = items
}
