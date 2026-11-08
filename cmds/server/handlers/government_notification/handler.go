package governmentnotification

import (
	"bytes"
	"context"
	"database/sql"
	"electrodocs/cmds/server/handlers/global_dtos"
	"electrodocs/cmds/server/handlers/government_notification/dtos"
	governmentapi "electrodocs/internal/notification/adapters/government_api"
	governmentresponses "electrodocs/internal/notification/adapters/government_responses"
	signedadapters "electrodocs/internal/notification/adapters/signed_documents"
	"electrodocs/internal/subscription/app/ports"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"electrodocs/internal/notification/app/model"
	"electrodocs/internal/notification/app/service"
)

type Handler struct {
	companyRepo ports.CompanyRepository
	db          *sql.DB
}

func NewGovernmentHandler() *Handler {
	return &Handler{}
}

func NewGovernmentHandlerWithRepo(companyRepo ports.CompanyRepository) *Handler {
	return &Handler{companyRepo: companyRepo}
}

func NewGovernmentHandlerWithDB(companyRepo ports.CompanyRepository, db *sql.DB) *Handler {
	return &Handler{companyRepo: companyRepo, db: db}
}

func replacePathSegment(path, old, new string) string {
	// Simple string replacement for path segments
	if idx := findSegment(path, old); idx >= 0 {
		return path[:idx] + new + path[idx+len(old):]
	}
	return path
}

func findSegment(path, segment string) int {
	// Find the segment in the path
	for i := 0; i < len(path)-len(segment); i++ {
		if path[i:i+len(segment)] == segment {
			return i
		}
	}
	return -1
}

func (h *Handler) HandleGovernmentNotification(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var requestDTO dtos.GovernmentNotificationRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&requestDTO); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	fmt.Printf("Government notification request received for signed file: %s\n", requestDTO.SignedFile.URL)

	// setup dependencies
	// signed file setup
	azureSignedDocsRepo, err := signedadapters.NewBlobStorageDocumentsRepositoryFromEnv()
	if err != nil {
		http.Error(w, "Failed to create Azure Blob Storage client: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// government api setup
	serviceAccessData := model.ServiceAccessData{}
	sriURL := os.Getenv("SRI_URL")
	if sriURL == "" {
		sriURL = "https://celcer.sri.gob.ec"
	}
	serviceAccessData.SetURL(sriURL)
	serviceAccessData.SetUsername(os.Getenv("SRI_USERNAME"))
	serviceAccessData.SetPassword(os.Getenv("SRI_PASSWORD"))
	sriAPI := governmentapi.NewGovernmentPublicAPI(serviceAccessData)

	// approved document setup
	governmentResponsesRepo, err := governmentresponses.NewBlobStorageGovResponsesRepositoryFromEnv()
	if err != nil {
		http.Error(w, "Failed to create approved documents repository: "+err.Error(), http.StatusInternalServerError)
		return
	}

	notifyService := service.NewGovernmentNotificationService(
		azureSignedDocsRepo,
		sriAPI,
		governmentResponsesRepo,
	)

	// Generate client-organized authorized file path
	clientID := extractClientIDFromPath(requestDTO.SignedFile.URL)
	authorizedFilename := fmt.Sprintf("%s/authorized/xml/authorized_%d.xml", clientID, time.Now().Unix())
	
	emptyCreds := model.ServerCredentials{}
	responseLocation := model.NewFileLocation(
		authorizedFilename,
		emptyCreds,
	)

	govResponse := model.NewGovermentResponse(
		responseLocation,
		model.FileTypeXML,
	)

	// Respuesta inmediata al frontend
	response := global_dtos.BaseResponse{
		Success:   true,
		Message:   "Factura enviada al SRI. Procesando en segundo plano...",
		Error:     &global_dtos.ErrorDetails{},
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("Error encoding response: %v\n", err)
	}

	// Procesar en background (goroutine)
	go func() {
		ctx := context.Background()
		fmt.Printf("[BACKGROUND] Iniciando proceso SRI para archivo: %s\n", requestDTO.SignedFile.URL)
		
		success, err := notifyService.Notify(
			ctx,
			requestDTO.SignedFile.URL,
			govResponse,
		)

		if err != nil {
			fmt.Printf("[BACKGROUND] Error en proceso SRI: %v\n", err)
			
			// Detectar error de secuencial duplicado y auto-incrementar
			if strings.Contains(err.Error(), "ERROR SECUENCIAL REGISTRADO") {
				fmt.Printf("[BACKGROUND] Detectado secuencial duplicado, incrementando automáticamente...\n")
				fmt.Printf("[DEBUG] RUC='%s', Branch='%s', POS='%s', Code='%s'\n", requestDTO.CompanyRUC, requestDTO.BranchOffice, requestDTO.PointOfSale, requestDTO.ComprobantCode)
				if h.companyRepo != nil {
					companyRUC := requestDTO.CompanyRUC
					branchOffice := requestDTO.BranchOffice
					pointOfSale := requestDTO.PointOfSale
					comprobantCode := requestDTO.ComprobantCode
					
					if companyRUC != "" && branchOffice != "" && pointOfSale != "" && comprobantCode != "" {
						if err := h.companyRepo.IncrementSequential(ctx, companyRUC, branchOffice, pointOfSale, comprobantCode); err != nil {
							fmt.Printf("[BACKGROUND] Error auto-incrementando secuencial: %v\n", err)
						} else {
							fmt.Printf("[BACKGROUND] Secuencial auto-incrementado. Reintente generar la factura.\n")
						}
					}
				}
			}
			
			// Notificar webhook de error
			h.notifyDjangoWebhook(requestDTO.Metadata, "RECHAZADA", err.Error(), "")
			
		} else if success {
			fmt.Printf("[BACKGROUND] Proceso SRI completado exitosamente\n")
			
			// Incrementar secuencial solo después de autorización exitosa del SRI
			if h.companyRepo != nil {
				companyRUC := requestDTO.CompanyRUC
				branchOffice := requestDTO.BranchOffice
				pointOfSale := requestDTO.PointOfSale
				comprobantCode := requestDTO.ComprobantCode
				
				if companyRUC == "" || branchOffice == "" || pointOfSale == "" || comprobantCode == "" {
					fmt.Printf("[BACKGROUND] Advertencia: datos incompletos para incrementar secuencial\n")
				} else {
					if err := h.companyRepo.IncrementSequential(ctx, companyRUC, branchOffice, pointOfSale, comprobantCode); err != nil {
						fmt.Printf("[BACKGROUND] Error incrementando secuencial: %v\n", err)
					} else {
						fmt.Printf("[BACKGROUND] Secuencial incrementado exitosamente\n")
					}
				}
			}
			
			// Actualizar estado de factura en BD
			if h.db != nil {
				h.updateFacturaEstado(ctx, requestDTO.SignedFile.URL, "autorizada", authorizedFilename)
			}
			
			// Notificar automáticamente al cliente
			clientID := extractClientIDFromPath(requestDTO.SignedFile.URL)
			h.notifyClientAutomatically(clientID, authorizedFilename)
			
			// Notificar webhook de exito
			h.notifyDjangoWebhook(requestDTO.Metadata, "AUTORIZADA", "Autorizado exitosamente", authorizedFilename)
		}
	}()
}

// extractClientIDFromPath extracts client ID from file path like "clientID/signed/file.xml"
func extractClientIDFromPath(filePath string) string {
	parts := strings.Split(filePath, "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}

func (h *Handler) notifyClientAutomatically(clientID, authorizedFile string) {
	fmt.Printf("[BACKGROUND] Iniciando notificación automática para cliente: %s\n", clientID)
	
	if h.db == nil {
		fmt.Printf("[BACKGROUND] DB no disponible, notificación omitida\n")
		return
	}
	
	// Consultar email del cliente desde la BD
	var email string
	query := `SELECT COALESCE(email, '') FROM clientes WHERE identificacion = $1`
	err := h.db.QueryRow(query, clientID).Scan(&email)
	if err != nil {
		fmt.Printf("[BACKGROUND] Error consultando cliente: %v\n", err)
		return
	}
	
	if email == "" {
		fmt.Printf("[BACKGROUND] Cliente sin email: %s\n", clientID)
		return
	}
	
	baseURL := os.Getenv("API_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	
	// Preparar notificación
	notificationData := map[string]interface{}{
		"file_signed_authorized": map[string]interface{}{
			"url": authorizedFile,
			"server": map[string]string{
				"user": os.Getenv("AZURE_STORAGE_ACCOUNT"),
				"pass": os.Getenv("AZURE_STORAGE_KEY"),
				"host": os.Getenv("AZURE_STORAGE_HOST"),
			},
		},
		"client": map[string]interface{}{
			"emails": email,
			"phone":  "",
		},
		"template": "v1",
	}
	
	fmt.Printf("[BACKGROUND] Preparando petición HTTP a /internal/notifier/client...\n")
	// Enviar notificación
	notificationJSON, err := json.Marshal(notificationData)
	if err != nil {
		fmt.Printf("[BACKGROUND] Error serializando JSON: %v\n", err)
		return
	}
	fmt.Printf("[BACKGROUND] JSON: %s\n", string(notificationJSON))
	resp, err := http.Post(fmt.Sprintf("%s/internal/notifier/client", baseURL), "application/json", strings.NewReader(string(notificationJSON)))
	if err != nil {
		fmt.Printf("[BACKGROUND] Error enviando notificación: %v\n", err)
		return
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Printf("[BACKGROUND] Error cerrando response body: %v\n", closeErr)
		}
	}()
	
	fmt.Printf("[BACKGROUND] Status Code: %d\n", resp.StatusCode)
	if resp.StatusCode != 200 {
		fmt.Printf("[BACKGROUND] ERROR: Respuesta no exitosa del servidor\n")
		return
	}
	
	fmt.Printf("[BACKGROUND] Notificación enviada exitosamente a: %s\n", email)
}

func (h *Handler) updateFacturaEstado(ctx context.Context, archivoXML, estado, archivoAutorizado string) {
	query := `
		UPDATE facturas 
		SET estado = $1, 
		    sri_estado = 'AUTORIZADA',
		    archivo_xml = $2,
		    fecha_autorizacion = NOW()
		WHERE archivo_xml LIKE '%' || $3 || '%'
	`
	
	// Extraer nombre de archivo del path completo
	parts := strings.Split(archivoXML, "/")
	filename := parts[len(parts)-1]
	
	_, err := h.db.ExecContext(ctx, query, estado, archivoAutorizado, filename)
	if err != nil {
		fmt.Printf("[BACKGROUND] Error actualizando estado de factura: %v\n", err)
	} else {
		fmt.Printf("[BACKGROUND] Estado de factura actualizado a: %s\n", estado)
	}
}

func (h *Handler) notifyDjangoWebhook(metadata map[string]string, status string, message string, authorizedFile string) {
	if metadata == nil {
		fmt.Printf("[BACKGROUND] Webhook no enviado: sin metadata\n")
		return
	}
	tenantID := metadata["tenant_id"]
	invoiceID := metadata["invoice_id"]
	if tenantID == "" || invoiceID == "" {
		fmt.Printf("[BACKGROUND] Webhook no enviado: faltan campos en metadata\n")
		return
	}

	erpURL := os.Getenv("ERP_BACKEND_URL")
	if erpURL == "" {
		erpURL = "http://localhost:8000"
	}

	url := fmt.Sprintf("%s/api/facturacion/webhook/sri/", erpURL)
	docType := metadata["doc_type"]
	if docType == "" {
		docType = "invoice"
	}

	payload := map[string]interface{}{
		"tenant_id":       tenantID,
		"invoice_id":      invoiceID,
		"doc_type":        docType,
		"status":          status,
		"message":         message,
		"authorized_file": authorizedFile,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("[BACKGROUND] Error calling Django webhook: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	fmt.Printf("[BACKGROUND] Django webhook notificado exitosamente para invoice_id=%s, Status: %d\n", invoiceID, resp.StatusCode)
}
