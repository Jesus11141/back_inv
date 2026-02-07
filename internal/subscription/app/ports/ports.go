package ports

import (
	"context"
	"electrodocs/internal/subscription/app/model"
)

type CompanyRepository interface {
	Save(ctx context.Context, company *model.Company) error
	FindByGovID(ctx context.Context, govID string) (*model.Company, error)
	ExistsByGovID(ctx context.Context, govID string) (bool, error)
	IncrementSequential(
		ctx context.Context,
		govID string,
		branchOfficeNumber string,
		pointOfSaleNumber string,
		comprobantCode string,
	) error
}

type CompanyService interface {
	RegisterCompany(ctx context.Context, company *model.Company) error
	FindCompanyByGovID(ctx context.Context, govID string) (*model.Company, error)
}

type NotificationService interface {
	SendWelcomeEmail(ctx context.Context, company *model.Company) error
}

type AuditLogger interface {
	LogCompanyRegistered(ctx context.Context, company *model.Company) error
}
