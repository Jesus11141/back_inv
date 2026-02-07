package client_notification

import (
	"electrodocs/internal/client_notification/app/model"
	"strings"
)

type ServerCredentialsDTO struct {
	User string `json:"user"`
	Pass string `json:"pass"`
	Host string `json:"host"`
}

type FileLocationDTO struct {
	URL    string               `json:"url"`
	Server ServerCredentialsDTO `json:"server"`
}

type ClientInfoDTO struct {
	Emails string `json:"emails"` // Comma-separated emails
	Phone  string `json:"phone"`
}

type ClientNotificationRequestDTO struct {
	FileSignedAuthorized FileLocationDTO `json:"file_signed_authorized"`
	Client               ClientInfoDTO   `json:"client"`
	Template             string          `json:"template"`
}

type ClientNotificationResponseDTO struct {
	RequestID    string `json:"request_id"`
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	ProcessedAt  string `json:"processed_at"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// ToModel converts DTO to domain model
func (dto *ClientNotificationRequestDTO) ToModel() (*model.NotificationRequest, error) {
	// Parse emails from comma-separated string
	emailList := strings.Split(dto.Client.Emails, ",")
	for i, email := range emailList {
		emailList[i] = strings.TrimSpace(email)
	}

	// Create domain objects
	serverCreds := model.NewServerCredentials(
		dto.FileSignedAuthorized.Server.User,
		dto.FileSignedAuthorized.Server.Pass,
		dto.FileSignedAuthorized.Server.Host,
	)
	fileLocation := model.NewFileLocation(dto.FileSignedAuthorized.URL, serverCreds)

	clientInfo, err := model.NewClientInfo(emailList, dto.Client.Phone)
	if err != nil {
		return nil, err
	}

	return model.NewNotificationRequest(fileLocation, clientInfo, dto.Template), nil
}

// FromModel converts domain model to DTO
func FromModel(result *model.NotificationResult) ClientNotificationResponseDTO {
	message := "Client notification sent successfully"
	if !result.GetSuccess() {
		message = "Client notification failed"
	}

	return ClientNotificationResponseDTO{
		RequestID:    result.GetRequestID(),
		Success:      result.GetSuccess(),
		Message:      message,
		ProcessedAt:  result.GetProcessedAt().Format("2006-01-02T15:04:05Z07:00"),
		ErrorMessage: result.GetErrorMessage(),
	}
}
