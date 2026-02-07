package model

import (
	"fmt"
	"net/mail"
	"time"
)

type ClientInfo struct {
	emails []string
	phone  string
}

type NotificationRequest struct {
	fileSignedAuthorized FileLocation
	client               ClientInfo
	template             string
	requestID            string
	createdAt            time.Time
}

type NotificationResult struct {
	requestID    string
	success      bool
	errorMessage string
	processedAt  time.Time
}

func NewClientInfo(emails []string, phone string) (ClientInfo, error) {
	for _, email := range emails {
		if _, err := mail.ParseAddress(email); err != nil {
			return ClientInfo{}, fmt.Errorf("invalid email format: %s", email)
		}
	}

	return ClientInfo{emails: emails, phone: phone}, nil
}

func NewNotificationRequest(fileLocation FileLocation, client ClientInfo, template string) *NotificationRequest {
	return &NotificationRequest{
		fileSignedAuthorized: fileLocation,
		client:               client,
		template:             template,
		requestID:            generateRequestID(),
		createdAt:            time.Now(),
	}
}

func NewNotificationResult(requestID string, success bool) *NotificationResult {
	return &NotificationResult{
		requestID:   requestID,
		success:     success,
		processedAt: time.Now(),
	}
}

func (c ClientInfo) GetEmails() []string { return c.emails }
func (c ClientInfo) GetPhone() string    { return c.phone }

func (n *NotificationRequest) GetFileSignedAuthorized() FileLocation { return n.fileSignedAuthorized }
func (n *NotificationRequest) GetClient() ClientInfo                 { return n.client }
func (n *NotificationRequest) GetTemplate() string                   { return n.template }
func (n *NotificationRequest) GetRequestID() string                  { return n.requestID }
func (n *NotificationRequest) GetCreatedAt() time.Time               { return n.createdAt }

func (r *NotificationResult) GetRequestID() string      { return r.requestID }
func (r *NotificationResult) GetSuccess() bool          { return r.success }
func (r *NotificationResult) GetErrorMessage() string   { return r.errorMessage }
func (r *NotificationResult) GetProcessedAt() time.Time { return r.processedAt }

func (r *NotificationResult) SetErrorMessage(message string) {
	r.errorMessage = message
	r.success = false
}

func generateRequestID() string {
	return fmt.Sprintf("CN-%d", time.Now().UnixNano())
}
