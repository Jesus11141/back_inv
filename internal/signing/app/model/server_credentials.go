package model

type ServerCredentials struct {
	user string
	pass string
	host string
}

func (s ServerCredentials) GetUser() string {
	return s.user
}

func (s ServerCredentials) GetPass() string {
	return s.pass
}

func (s ServerCredentials) GetHost() string {
	return s.host
}

func (s *ServerCredentials) SetUser(user string) {
	s.user = user
}

func (s *ServerCredentials) SetPass(pass string) {
	s.pass = pass
}

func (s *ServerCredentials) SetHost(host string) {
	s.host = host
}
