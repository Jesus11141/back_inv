package model

// SignatureLocation represents a digital signature location with credentials and password
type SignatureLocation struct {
	path     string
	password string
	server   ServerCredentials
}

func NewSignatureLocation(url string, password string, server ServerCredentials) SignatureLocation {
	return SignatureLocation{
		path:     url,
		password: password,
		server:   server,
	}
}

func (s SignatureLocation) Path() string {
	return s.path
}

func (s SignatureLocation) Password() string {
	return s.password
}

func (s SignatureLocation) Server() ServerCredentials {
	return s.server
}

func (s SignatureLocation) GetServerUser() string {
	return s.server.GetUser()
}

func (s SignatureLocation) GetServerPass() string {
	return s.server.GetPass()
}

func (s SignatureLocation) GetServerHost() string {
	return s.server.GetHost()
}
