package model

// SigningResult represents the result of a signing operation
type SigningResult struct {
	success    bool
	signedFile *SignedFile
	error      string
}

func NewSuccessResult(signedFile SignedFile) SigningResult {
	return SigningResult{
		success:    true,
		signedFile: &signedFile,
		error:      "",
	}
}

func NewErrorResult(errorMsg string) SigningResult {
	return SigningResult{
		success:    false,
		signedFile: nil,
		error:      errorMsg,
	}
}

func (sr SigningResult) IsSuccess() bool {
	return sr.success
}

func (sr SigningResult) GetSignedFile() *SignedFile {
	return sr.signedFile
}

func (sr SigningResult) GetError() string {
	return sr.error
}
