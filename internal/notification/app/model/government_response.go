package model

import "time"

type GovernmentResponse struct {
	location FileLocation
	fileType FileType
	signedAt time.Time
}

func NewGovermentResponse(location FileLocation, fileType FileType) GovernmentResponse {
	return GovernmentResponse{
		location: location,
		fileType: fileType,
		signedAt: time.Now(),
	}
}

func (sf GovernmentResponse) GetLocation() FileLocation {
	return sf.location
}

func (sf GovernmentResponse) GetFileType() FileType {
	return sf.fileType
}

func (sf GovernmentResponse) GetSignedAt() time.Time {
	return sf.signedAt
}
