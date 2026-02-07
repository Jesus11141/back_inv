package model

import "time"

// SignedFile represents a successfully signed file with metadata
type SignedFile struct {
	location SignedFileLocation
	fileType FileType
	signedAt time.Time
}

func NewSignedFile(location SignedFileLocation, fileType FileType) SignedFile {
	return SignedFile{
		location: location,
		fileType: fileType,
		signedAt: time.Now(),
	}
}

func (sf SignedFile) GetLocation() SignedFileLocation {
	return sf.location
}

func (sf SignedFile) GetFileType() FileType {
	return sf.fileType
}

func (sf SignedFile) GetSignedAt() time.Time {
	return sf.signedAt
}
