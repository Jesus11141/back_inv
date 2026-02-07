package model

type ServiceAccessData struct {
	url      string
	username string
	password string
}

func NewServiceAccessData(url, username, password string) *ServiceAccessData {
	return &ServiceAccessData{
		url:      url,
		username: username,
		password: password,
	}
}

func (s *ServiceAccessData) GetURL() string {
	return s.url
}

func (s *ServiceAccessData) SetURL(url string) {
	s.url = url
}

func (s *ServiceAccessData) GetUsername() string {
	return s.username
}

func (s *ServiceAccessData) SetUsername(username string) {
	s.username = username
}

func (s *ServiceAccessData) GetPassword() string {
	return s.password
}

func (s *ServiceAccessData) SetPassword(password string) {
	s.password = password
}
