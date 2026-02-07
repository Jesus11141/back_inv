package model

// Item represents a single product or service in the order.
type Item struct {
	code        string
	name        string
	quantity    int
	description string
	itemPrice   ItemPrice
}

func NewItem(code, itemName, itemDescription string, itemQuantity int, itemPrice *ItemPrice) *Item {
	var price ItemPrice
	if itemPrice != nil {
		price = *itemPrice
	}
	return &Item{
		code:        code,
		name:        itemName,
		quantity:    itemQuantity,
		description: itemDescription,
		itemPrice:   price,
	}
}

func (i *Item) GetCode() string {
	return i.code
}

func (i *Item) GetName() string {
	return i.name
}

func (i *Item) GetQuantity() int {
	return i.quantity
}

func (i *Item) GetDescription() string {
	return i.description
}

func (i *Item) GetItemPrice() ItemPrice {
	return i.itemPrice
}

func (i *Item) SetCode(code string) {
	i.code = code
}

func (i *Item) SetName(name string) {
	i.name = name
}

func (i *Item) SetQuantity(quantity int) {
	i.quantity = quantity
}

func (i *Item) SetDescription(description string) {
	i.description = description
}

func (i *Item) SetItemPrice(itemPrice ItemPrice) {
	i.itemPrice = itemPrice
}
