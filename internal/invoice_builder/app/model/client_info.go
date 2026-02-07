package model

// ClientInfo holds the data for the buyer.
type ClientInfo struct {
	clientId      string
	name          string
	email         string
	clientAddress string
	phone         string
	govIdType     string
	govIdNumber   string
}

func NewClientInfo(clientId, name, email, clientAddress, phone, govIdType, govIdNumber string) ClientInfo {
	return ClientInfo{
		clientId:      clientId,
		name:          name,
		email:         email,
		clientAddress: clientAddress,
		phone:         phone,
		govIdType:     govIdType,
		govIdNumber:   govIdNumber,
	}
}

func (c *ClientInfo) GetClientId() string {
	return c.clientId
}

func (c *ClientInfo) GetName() string {
	return c.name
}

func (c *ClientInfo) GetEmail() string {
	return c.email
}

func (c *ClientInfo) GetClientAddress() string {
	return c.clientAddress
}

func (c *ClientInfo) GetPhone() string {
	return c.phone
}

func (c *ClientInfo) GetGovIdType() string {
	return c.govIdType
}

func (c *ClientInfo) GetGovIdNumber() string {
	return c.govIdNumber
}
