package model

type FileLocation struct {
	path   string
	Server ServerCredentials
}

func NewDocumentLocation(path string, server ServerCredentials) FileLocation {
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

func (f *FileLocation) SetURL(url string) {
	f.path = url
}

func (f *FileLocation) SetServer(server ServerCredentials) {
	f.Server = server
}
