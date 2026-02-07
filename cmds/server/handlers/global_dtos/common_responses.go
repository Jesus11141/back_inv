package global_dtos

import "time"

// ErrorDetails represents error information in API responses
type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// BaseResponse provides common fields for all API responses
type BaseResponse struct {
	Success   bool          `json:"success"`
	Message   string        `json:"message"`
	Error     *ErrorDetails `json:"error,omitempty"`
	Timestamp string        `json:"timestamp"`
}

// NewSuccessResponse creates a successful base response
func NewSuccessResponse(message string) BaseResponse {
	return BaseResponse{
		Success:   true,
		Message:   message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// NewErrorResponse creates an error base response
func NewErrorResponse(message string, errorDetails *ErrorDetails) BaseResponse {
	return BaseResponse{
		Success:   false,
		Message:   message,
		Error:     errorDetails,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// NewErrorDetails creates a new ErrorDetails instance
func NewErrorDetails(code, message, details string) *ErrorDetails {
	return &ErrorDetails{
		Code:    code,
		Message: message,
		Details: details,
	}
}
