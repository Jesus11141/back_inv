package signing

import (
	"electrodocs/internal/security/config"
	"electrodocs/internal/signing/adapters/documents"
	"electrodocs/internal/signing/adapters/signatures"
	"electrodocs/internal/signing/adapters/signeddocuments"
	"electrodocs/internal/signing/adapters/sri"
	"electrodocs/internal/signing/app/model"
	signingService "electrodocs/internal/signing/app/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ServerCredentialsDTO struct {
	User string `json:"user"`
	Pass string `json:"pass"`
	Host string `json:"host"`
}

type DocumentLocationDTO struct {
	URL    string               `json:"url"`
	Server ServerCredentialsDTO `json:"server"`
}

type SignatureLocationDTO struct {
	URL    string               `json:"url"`
	Pass   string               `json:"pass"`
	Server ServerCredentialsDTO `json:"server"`
}

type SigningRequestDTO struct {
	Document           DocumentLocationDTO  `json:"file"`
	Signature          SignatureLocationDTO `json:"signature"`
	SignedFileLocation DocumentLocationDTO  `json:"location_file_signed"`
	FileType           string               `json:"file_type"`
}

type SigningHandlerResponse struct {
	Success bool                 `json:"success"`
	Message string               `json:"message,omitempty"`
	Data    *SigningResponseData `json:"data,omitempty"`
}

type SigningResponseData struct {
	Format     string `json:"format,omitempty"`
	Filename   string `json:"filename,omitempty"`
	StorageURL string `json:"storage_url,omitempty"`
}

type SigningHandler struct{
	secureConfig *config.SecureConfig
}

func NewSigningHandler() *SigningHandler {
	// Use environment variables for development
	secretManager := &EnvSecretManager{}
	
	return &SigningHandler{
		secureConfig: config.NewSecureConfig(secretManager),
	}
}

// HandleSigning handles the POST /v1/signing request.
func (h *SigningHandler) HandleSigning(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reqDTO SigningRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&reqDTO); err != nil {
		fmt.Printf("ERROR: Invalid request body: %v\n", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	fmt.Printf("Signing request received for file: %s\n", reqDTO.Document.URL)
	fmt.Printf("Setting up document credentials...\n")

	// document setup
	fmt.Printf("Setting up document server credentials...\n")
	documentServerCreds := model.ServerCredentials{}
	documentServerCreds.SetUser(reqDTO.Document.Server.User)
	documentServerCreds.SetPass(reqDTO.Document.Server.Pass)
	documentServerCreds.SetHost(reqDTO.Document.Server.Host)
	fmt.Printf("Creating document location...\n")
	documentLocation := model.NewDocumentLocation(
		reqDTO.Document.URL,
		documentServerCreds,
	)
	fmt.Printf("Document setup complete\n")

	// signature setup with secure config
	fmt.Printf("Getting signature password...\n")
	signaturePassword, err := h.secureConfig.GetSignaturePassword(r.Context())
	if err != nil {
		fmt.Printf("ERROR: Failed to get signature password: %v\n", err)
		http.Error(w, "Failed to get signature password: "+err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Printf("Got signature password\n")
	
	fmt.Printf("Getting signature file...\n")
	signatureFile, err := h.secureConfig.GetSignatureFile(r.Context())
	if err != nil {
		fmt.Printf("ERROR: Failed to get signature file: %v\n", err)
		http.Error(w, "Failed to get signature file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Printf("Got signature file: %s\n", signatureFile)
	
	signatureServerCreds := model.ServerCredentials{}
	signatureServerCreds.SetUser(reqDTO.Signature.Server.User)
	signatureServerCreds.SetPass(reqDTO.Signature.Server.Pass)
	signatureServerCreds.SetHost(reqDTO.Signature.Server.Host)
	signatureLocation := model.NewSignatureLocation(
		signatureFile,
		signaturePassword,
		signatureServerCreds,
	)

	// Extract client ID from original file path and generate signed file path
	clientID := extractClientIDFromPath(reqDTO.Document.URL)
	signedFilename := fmt.Sprintf("%s/signed/signed_%d.xml", clientID, time.Now().Unix())
	
	// signed file setup
	signedFileLocation := model.NewSignedFileLocation(
		signedFilename,
		reqDTO.SignedFileLocation.Server.Host,
		reqDTO.SignedFileLocation.Server.User,
		reqDTO.SignedFileLocation.Server.Pass,
	)

	// service setup
	fmt.Printf("[SIGNING] Creating documents repository from env...\n")
	docRepo, err := documents.NewBlobStorageDocumentsRepositoryFromEnv()
	if err != nil {
		fmt.Printf("[SIGNING] ERROR: Failed to create documents repository: %v\n", err)
		http.Error(w, "Failed to create documents repository: "+err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Printf("[SIGNING] Documents repository created successfully\n")
	
	fmt.Printf("[SIGNING] Creating signatures repository from env...\n")
	signatureRepo, err := signatures.NewBlobStorageSignaturesRepositoryFromEnv()
	if err != nil {
		fmt.Printf("[SIGNING] ERROR: Failed to create signatures repository: %v\n", err)
		http.Error(w, "Failed to create signatures repository: "+err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Printf("[SIGNING] Signatures repository created successfully\n")
	
	fmt.Printf("[SIGNING] Creating signed documents repository from env...\n")
	signedFileRepo, err := signeddocuments.NewBlobStorageSignedDocumentsRepositoryFromEnv()
	if err != nil {
		fmt.Printf("[SIGNING] ERROR: Failed to create signed documents repository: %v\n", err)
		http.Error(w, "Failed to create signed documents repository: "+err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Printf("[SIGNING] Signed documents repository created successfully\n")
	
	fmt.Printf("[SIGNING] Creating XML signer...\n")
	xmlSigner := sri.NewXMLSigner()
	fmt.Printf("[SIGNING] Creating signing service...\n")
	signingService := signingService.NewSigningService(
		docRepo,
		signatureRepo,
		signedFileRepo,
		xmlSigner,
	)
	fmt.Printf("[SIGNING] Signing service created successfully\n")

	signingRequest := model.NewSigningRequest(documentLocation, signatureLocation, signedFileLocation)

	fmt.Printf("Starting signing process...\n")
	err = signingService.SignFile(r.Context(), signingRequest)

	if err != nil {
		fmt.Printf("ERROR: Failed to sign file: %v\n", err)
		http.Error(w, "Failed to sign file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Printf("File signed successfully\n")

	response := SigningHandlerResponse{
		Success: true,
		Message: "File signed successfully",
		Data: &SigningResponseData{
			Format:     "xml",
			StorageURL: signedFilename,
		},
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("Error encoding response: %v\n", err)
	}
}

// extractClientIDFromPath extracts client ID from file path like "clientID/facturas/file.xml"
func extractClientIDFromPath(filePath string) string {
	parts := strings.Split(filePath, "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}
