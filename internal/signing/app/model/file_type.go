package model

// FileType represents the type of file to be signed
type FileType string

const (
	FileTypePDF FileType = "pdf"
	FileTypeXML FileType = "xml"
)

// String returns the string representation of FileType
func (ft FileType) String() string {
	return string(ft)
}

func (ft FileType) IsValid() bool {
	return ft == FileTypePDF || ft == FileTypeXML
}
