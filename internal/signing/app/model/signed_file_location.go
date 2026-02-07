package model

type SignedFileServerCredentials struct {
	user string
	pass string
	host string
}

type SignedFileLocation struct {
	url    string
	Server SignedFileServerCredentials
}

func NewSignedFileLocation(url, serverHost, serverUser, serverPass string) SignedFileLocation {
	return SignedFileLocation{
		url: url,
		Server: SignedFileServerCredentials{
			user: serverUser,
			pass: serverPass,
			host: serverHost,
		},
	}
}

func (f SignedFileLocation) GetURL() string {
	return f.url
}

func (f SignedFileLocation) GetServerUser() string {
	return f.Server.user
}

func (f SignedFileLocation) GetServerPass() string {
	return f.Server.pass
}

func (f SignedFileLocation) GetServerHost() string {
	return f.Server.host
}

func (f SignedFileLocation) GetServer() SignedFileServerCredentials {
	return f.Server
}

func (s SignedFileServerCredentials) GetUser() string {
	return s.user
}

func (s SignedFileServerCredentials) GetPass() string {
	return s.pass
}

func (s SignedFileServerCredentials) GetHost() string {
	return s.host
}
