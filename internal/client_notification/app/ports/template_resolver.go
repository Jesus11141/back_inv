package ports

import "electrodocs/internal/client_notification/app/model"

type TemplateResolver interface {
	ResolveTemplate(templateCode string) (model.EmailTemplate, error)
}
