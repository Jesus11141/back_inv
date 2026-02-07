package subscription

import (
	"electrodocs/cmds/server/handlers/global_dtos"
	"electrodocs/internal/subscription/adapters"
	"electrodocs/internal/subscription/app/service"
	"encoding/json"
	"net/http"
)

// Response DTOs
type CompanyCreationResponse struct {
	global_dtos.BaseResponse
	Data *CompanyResponseData `json:"data,omitempty"`
}

type CompanyResponseData struct {
	CompanyID    string `json:"company_id"`
	CompanyName  string `json:"company_name"`
	GovIDNumber  string `json:"gov_id_number"`
	CompanyEmail string `json:"company_email"`
	Status       string `json:"status"`
}

// SubscriptionHandler handles HTTP requests for subscriptions.
type SubscriptionHandler struct{}

// NewSubscriptionHandler creates a new SubscriptionHandler.
func NewSubscriptionHandler() *SubscriptionHandler {
	return &SubscriptionHandler{}
}

// CreateSubscription handles the creation of a new company subscription.
func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var companyDTO CompanyDTO
	if err := json.NewDecoder(r.Body).Decode(&companyDTO); err != nil {
		response := CompanyCreationResponse{
			BaseResponse: global_dtos.NewErrorResponse(
				"Invalid request format",
				global_dtos.NewErrorDetails("INVALID_JSON", "The request body contains invalid JSON", err.Error()),
			),
		}
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
		return
	}

	company := companyDTO.ToModel()

	mongoCompanyRepository := adapters.NewMongoCompanyRepository()
	emailService := adapters.NewInMemoryEmailAdapter()

	companyService := service.NewCompanyService(
		mongoCompanyRepository,
		emailService,
	)

	if err := companyService.RegisterCompany(r.Context(), &company); err != nil {
		response := CompanyCreationResponse{
			BaseResponse: global_dtos.NewErrorResponse(
				"Failed to register company",
				global_dtos.NewErrorDetails("REGISTRATION_FAILED", "Company registration could not be completed", err.Error()),
			),
		}
		w.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
		return
	}

	// Success response
	response := CompanyCreationResponse{
		BaseResponse: global_dtos.NewSuccessResponse("Company registered successfully"),
		Data: &CompanyResponseData{
			CompanyID:    company.GetGovIDNumber(), // Using GovID as unique identifier
			CompanyName:  company.GetCompanyName(),
			GovIDNumber:  company.GetGovIDNumber(),
			CompanyEmail: company.GetCompanyEmail(),
			Status:       "ACTIVE",
		},
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
