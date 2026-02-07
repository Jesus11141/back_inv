package service

import (
	"context"
	"electrodocs/internal/notification/app/model"
	"electrodocs/internal/notification/app/ports"
	"errors"
	"fmt"
	"strings"
)

type GovernmentNotificationService struct {
	signedInvoicesRepository      ports.SignedInvoicesRepository
	governmentPublicAPI           ports.GovernmentPublicAPI
	governmentResponsesRepository ports.GovernmentResponsesRepository
}

func NewGovernmentNotificationService(
	signedFilesRepository ports.SignedInvoicesRepository,
	governmentPublicAPI ports.GovernmentPublicAPI,
	governmentResponsesRepository ports.GovernmentResponsesRepository,
) GovernmentNotificationService {
	return GovernmentNotificationService{
		signedInvoicesRepository:      signedFilesRepository,
		governmentPublicAPI:           governmentPublicAPI,
		governmentResponsesRepository: governmentResponsesRepository,
	}
}

func (s GovernmentNotificationService) Notify(
	ctx context.Context,
	documentPath string,
	govermentRespLocation model.GovernmentResponse,
) (bool, error) {
	fmt.Println("=== GovernmentNotificationService.Notify ===")

	signedInvoice, err := s.signedInvoicesRepository.Get(ctx, documentPath)
	if err != nil {
		return false, fmt.Errorf("failed to get signed invoice: %w", err)
	}

	signedInvoiceModel := model.SignedInvoice{
		Bytes: signedInvoice,
	}

	// Notify the government API
	apiResponse, err := s.governmentPublicAPI.Notify(signedInvoiceModel)
	if err != nil {
		errorMessages := strings.Join(apiResponse.Messages, ", ")
		return false, errors.New(errorMessages)
	}

	// Check if notification was successful
	if !apiResponse.Status {
		errorMessages := strings.Join(apiResponse.Messages, ", ")
		return false, fmt.Errorf("notification failed: %s", errorMessages)
	}

	// Extract document ID from response
	documentID, ok := apiResponse.Data["DocumentId"]

	if !ok || documentID == "" {
		return false, fmt.Errorf("invalid document ID in response")
	}

	fmt.Printf("Document notified successfully. Document ID: %s\n", documentID)

	// Check document authorization status
	checkDocResponse, err := s.governmentPublicAPI.CheckDocumentStatus(documentID)
	if err != nil {
		errorMessages := strings.Join(checkDocResponse.Messages, ", ")
		return false, fmt.Errorf("failed to check document status: %s - %w", errorMessages, err)
	}

	if !checkDocResponse.Status {
		errorMessages := strings.Join(checkDocResponse.Messages, ", ")
		return false, fmt.Errorf("document not authorized: %s", errorMessages)
	}

	// Extract the authorized document XML from response
	authorizedDocumentXML, ok := checkDocResponse.Data.(string)
	if !ok || authorizedDocumentXML == "" {
		return false, fmt.Errorf("invalid authorization data in response: expected string, got %T", checkDocResponse.Data)
	}

	// Store the government response (authorized XML)
	govResponse := []byte(authorizedDocumentXML)
	storingResult, err := s.governmentResponsesRepository.Store(ctx, govermentRespLocation, govResponse)
	if err != nil {
		return false, fmt.Errorf("failed to store government response: %w", err)
	}

	fmt.Printf("Government response stored successfully: %v\n", storingResult)
	return storingResult, nil
}
