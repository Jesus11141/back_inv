package client_notification

import (
	"electrodocs/internal/client_notification/adapters"
	"electrodocs/internal/client_notification/app/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type ClientNotificationHandler struct{}

func NewClientNotificationHandler() *ClientNotificationHandler {
	return &ClientNotificationHandler{}
}

func (h *ClientNotificationHandler) NotifyClient(w http.ResponseWriter, r *http.Request) {
	fmt.Println("[CLIENT_NOTIFICATION] Request received")
	var requestDTO ClientNotificationRequestDTO

	// Parse JSON request
	if err := json.NewDecoder(r.Body).Decode(&requestDTO); err != nil {
		fmt.Printf("[CLIENT_NOTIFICATION] ERROR: Invalid JSON format: %v\n", sanitizeLogMessage(err.Error()))
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}
	fmt.Printf("[CLIENT_NOTIFICATION] Request decoded successfully\n")

	// Convert DTO to domain model
	fmt.Println("[CLIENT_NOTIFICATION] Converting DTO to model...")
	request, err := requestDTO.ToModel()
	if err != nil {
		fmt.Printf("[CLIENT_NOTIFICATION] ERROR: Failed to convert DTO: %v\n", sanitizeLogMessage(err.Error()))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Println("[CLIENT_NOTIFICATION] DTO converted successfully")

	// setup dependencies
	// signed file setup - usar variables de entorno
	fmt.Println("[CLIENT_NOTIFICATION] Creating Azure repository from env...")
	azureSignedDocsRepo, err := adapters.NewBlobStorageApprovedDocumentsRepositoryFromEnv()
	if err != nil {
		fmt.Printf("[CLIENT_NOTIFICATION] ERROR: Failed to create Azure Blob Storage client: %v\n", sanitizeLogMessage(err.Error()))
		http.Error(w, "Failed to create Azure Blob Storage client", http.StatusInternalServerError)
		return
	}
	fmt.Println("[CLIENT_NOTIFICATION] Azure repository created successfully")

	// email setup
	fmt.Println("[CLIENT_NOTIFICATION] Creating SMTP email sender...")
	smtpEmailSender := adapters.NewSMTPEmailSender()
	fmt.Println("[CLIENT_NOTIFICATION] Creating notification service...")
	clientNotificationService := service.NewClientNotificationService(
		azureSignedDocsRepo,
		smtpEmailSender,
	)
	fmt.Println("[CLIENT_NOTIFICATION] Service created successfully")

	// Process notification
	fmt.Println("[CLIENT_NOTIFICATION] Processing notification...")
	result, err := clientNotificationService.NotifyClient(r.Context(), request)
	if err != nil {
		fmt.Printf("[CLIENT_NOTIFICATION] ERROR: Notification failed: %v\n", sanitizeLogMessage(err.Error()))
		responseDTO := FromModel(result)
		w.Header().Set("Content-Type", "application/json")
		if encodeErr := json.NewEncoder(w).Encode(responseDTO); encodeErr != nil {
			fmt.Printf("[CLIENT_NOTIFICATION] ERROR: Failed to encode response: %v\n", encodeErr)
		}
		return
	}
	fmt.Println("[CLIENT_NOTIFICATION] Notification processed successfully")

	fmt.Println("[CLIENT_NOTIFICATION] Sending response...")
	responseDTO := FromModel(result)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(responseDTO); err != nil {
		fmt.Printf("[CLIENT_NOTIFICATION] ERROR: Failed to encode response: %v\n", err)
		return
	}
	fmt.Println("[CLIENT_NOTIFICATION] Response sent successfully")
}

// sanitizeLogMessage removes newlines and carriage returns to prevent log injection
func sanitizeLogMessage(msg string) string {
	msg = strings.ReplaceAll(msg, "\n", " ")
	msg = strings.ReplaceAll(msg, "\r", " ")
	return msg
}
