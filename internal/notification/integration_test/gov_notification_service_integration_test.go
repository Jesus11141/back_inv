package integration_test

import (
	"context"
	governmentapi "electrodocs/internal/notification/adapters/government_api"
	governmentresponses "electrodocs/internal/notification/adapters/government_responses"
	signedinvoices "electrodocs/internal/notification/adapters/signed_documents"
	"electrodocs/internal/notification/app/model"
	"electrodocs/internal/notification/app/service"
	"testing"
)

// TestGovernmentNotificationService_Integration performs an integration test of the notification service
// with Azure Blob Storage adapters and real government API.
//
// Test data structure:
// - file_signed: Location of the signed invoice to be notified
// - government: Government API endpoint and credentials
// - file_signed_authorized: Location where the authorized response will be stored
func TestGovernmentNotificationService_Integration(t *testing.T) {
	// Test file information from provided JSON structure
	signedInvoiceFilename := "signeddocuments/signed-test-002.xml"
	responseFilename := "approveddocuments/invoice-001-authorized.xml"

	// Create server credentials for Azure Blob Storage (file_signed.server)
	serverCreds := model.ServerCredentials{}
	serverCreds.SetUser("devstoreaccount1")
	serverCreds.SetPass("Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==")
	serverCreds.SetHost("http://127.0.0.1:10000")

	// Setup repositories with Azure Blob Storage
	signedInvoicesRepo, err := signedinvoices.NewBlobStorageDocumentsRepository(serverCreds)
	if err != nil {
		t.Fatalf("Failed to create signed invoices repository: %v", err)
	}

	governmentResponsesRepo, err := governmentresponses.NewBlobStorageGovResponsesRepository(serverCreds)
	if err != nil {
		t.Fatalf("Failed to create government responses repository: %v", err)
	}

	// Create service access data for government API (government section)
	serviceAccessData := model.ServiceAccessData{}
	serviceAccessData.SetURL("https://celcer.sri.gob.ec")
	serviceAccessData.SetUsername("temp")
	serviceAccessData.SetPassword("temppass")

	// Create government API adapter
	governmentAPI := governmentapi.NewGovernmentPublicAPI(serviceAccessData)

	// Create the service with real adapters
	notificationService := service.NewGovernmentNotificationService(
		signedInvoicesRepo,
		governmentAPI,
		governmentResponsesRepo,
	)


	// Create file location for government response (file_signed_authorized)
	responseLocation := model.NewFileLocation(
		responseFilename,
		serverCreds,
	)

	govResponse := model.NewGovermentResponse(
		responseLocation,
		model.FileTypeXML,
	)

	// Create context
	ctx := context.Background()

	// Execute the notification process
	success, err := notificationService.Notify(
		ctx,
		signedInvoiceFilename,
		govResponse,
	)
	if err != nil {
		t.Fatalf("Failed to notify government: %v", err)
	}

	if !success {
		t.Error("Notification was not successful")
	}

	t.Log("Integration test completed successfully")
}

// TestGovernmentAPI_CheckDocumentStatus_Integration performs an integration test
// to check the authorization status of a document with the real SRI government API.
//
// This test verifies:
// - Connection to the SRI authorization service
// - Proper SOAP request formatting
// - Response parsing and unmarshaling
// - Authorization status validation
func TestGovernmentAPI_CheckDocumentStatus_Integration(t *testing.T) {
	// Use a real access key from a previously submitted document
	// This should be a valid claveAcceso from a document that has been submitted to SRI
	// Format: 49 characters (ddmmyyyyttcccccccccccccccccccccccccccccccccccd)
	// Example structure: date(8) + doc_type(2) + ruc(13) + environment(1) + series(6) + sequential(9) + numeric_code(8) + verification_digit(1)
	documentAccessKey := "2310202501176001321000110010030009900641234567814"

	// Create service access data for government API
	serviceAccessData := model.ServiceAccessData{}
	serviceAccessData.SetURL("https://celcer.sri.gob.ec")
	serviceAccessData.SetUsername("temp")     // Not used for authorization endpoint
	serviceAccessData.SetPassword("temppass") // Not used for authorization endpoint

	// Create government API adapter
	governmentAPI := governmentapi.NewGovernmentPublicAPI(serviceAccessData)

	// Call CheckDocumentStatus
	response, err := governmentAPI.CheckDocumentStatus(documentAccessKey)

	// Log the response for debugging
	t.Logf("Response Status: %v", response.Status)
	t.Logf("Response Messages: %v", response.Messages)
	if response.Data != nil {
		t.Logf("Response Data: %+v", response.Data)
	}

	// Verify no error occurred during the request
	if err != nil {
		// Check if it's an expected error (document not found, not authorized, etc.)
		t.Logf("Error occurred (may be expected): %v", err)

		// Verify we still got a response structure
		if len(response.Messages) == 0 {
			t.Error("Expected error messages in response")
		}
	}

	// If successful, verify the response structure
	if response.Status {
		if response.Data == nil {
			t.Error("Expected data in successful response")
		}

		// Try to cast data to Autorizacion type
		if autorizacion, ok := response.Data.(*governmentapi.Autorizacion); ok {
			t.Logf("Authorization Estado: %s", autorizacion.Estado)
			t.Logf("Authorization Number: %s", autorizacion.NumeroAutorizacion)
			t.Logf("Authorization Date: %v", autorizacion.FechaAutorizacion)
			t.Logf("Environment: %s", autorizacion.Ambiente)

			// Verify required fields are present
			if autorizacion.Estado == "" {
				t.Error("Expected Estado field to be populated")
			}
			if autorizacion.NumeroAutorizacion == "" {
				t.Error("Expected NumeroAutorizacion field to be populated")
			}
			if autorizacion.Comprobante == "" {
				t.Error("Expected Comprobante field to be populated")
			}
		} else {
			t.Error("Response data is not of type *Autorizacion")
		}
	}

	t.Log("CheckDocumentStatus integration test completed")
}
