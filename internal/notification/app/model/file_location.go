package model

type FileLocation struct {
	path   string
	Server ServerCredentials
}

func NewFileLocation(path string, server ServerCredentials) FileLocation {
	return FileLocation{
		path:   path,
		Server: server,
	}
}

func (f FileLocation) Path() string {
	return f.path
}

func (f FileLocation) ServerUser() string {
	return f.Server.user
}

func (f FileLocation) ServerPass() string {
	return f.Server.pass
}

func (f FileLocation) ServerHost() string {
	return f.Server.host
}

func (f FileLocation) GetServer() ServerCredentials {
	return f.Server
}

// SetURL sets the URL
func (f *FileLocation) SetURL(url string) {
	f.path = url
}

// SetServer sets the server credentials
func (f *FileLocation) SetServer(server ServerCredentials) {
	f.Server = server
}
