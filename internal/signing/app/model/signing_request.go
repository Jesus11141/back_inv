package model

// SigningRequest represents a complete signing request
type SigningRequest struct {
	fileToSign         FileLocation
	signature          SignatureLocation
	signedFileLocation SignedFileLocation
	fileType           FileType
}

// NewSigningRequest creates a new SigningRequest
func NewSigningRequest(fileToSign FileLocation, signature SignatureLocation, signedFileLocation SignedFileLocation) SigningRequest {
	return SigningRequest{
		fileToSign:         fileToSign,
		signature:          signature,
		signedFileLocation: signedFileLocation,
		fileType:           inferFileType(fileToSign.Path()),
	}
}

func (sr SigningRequest) GetFileToSign() FileLocation {
	return sr.fileToSign
}

func (sr SigningRequest) GetSignature() SignatureLocation {
	return sr.signature
}

func (sr SigningRequest) GetSignedFileLocation() SignedFileLocation {
	return sr.signedFileLocation
}

func (sr SigningRequest) GetFileType() FileType {
	return sr.fileType
}

// inferFileType attempts to determine file type from URL extension
func inferFileType(url string) FileType {
	if len(url) >= 4 {
		extension := url[len(url)-4:]
		switch extension {
		case ".pdf":
			return FileTypePDF
		case ".xml":
			return FileTypeXML
		}
	}
	return FileTypePDF // default fallback
}
