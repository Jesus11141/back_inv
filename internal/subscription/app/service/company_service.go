package service

import (
	"context"
	"electrodocs/internal/subscription/app/model"
	"electrodocs/internal/subscription/app/ports"
	"errors"
)

type CompanyService struct {
	companyRepo   ports.CompanyRepository
	notifications ports.NotificationService
}

func NewCompanyService(
	repo ports.CompanyRepository,
	notifications ports.NotificationService,
) *CompanyService {
	return &CompanyService{
		companyRepo:   repo,
		notifications: notifications,
	}
}

func (s *CompanyService) RegisterCompany(ctx context.Context, company *model.Company) error {
	if company.GetGovIDNumber() == "" {
		return errors.New("government ID is required")
	}

	if err := s.companyRepo.Save(ctx, company); err != nil {
		return err
	}

	s.notifications.SendWelcomeEmail(ctx, company)

	return nil
}

func (s *CompanyService) FindCompanyByGovID(ctx context.Context, govID string) (*model.Company, error) {
	return s.companyRepo.FindByGovID(ctx, govID)
}
