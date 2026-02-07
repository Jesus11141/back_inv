package ports

import "electrodocs/internal/notification/app/model"

type ServiceResponse struct {
	Data  []byte
	Error error
}

type CheckDocumentStatusResponse struct {
	Status   bool
	Data     any
	Messages []string
}

type GovermentApiResponse struct {
	Status   bool
	Data     map[string]string
	Messages []string
}

type GovernmentPublicAPI interface {
	Notify(invoice model.SignedInvoice) (GovermentApiResponse, error)
	CheckDocumentStatus(docuID string) (CheckDocumentStatusResponse, error)
}
