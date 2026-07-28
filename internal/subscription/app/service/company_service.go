package service

import (
	"context"
	"electrodocs/internal/subscription/app/model"
	"electrodocs/internal/subscription/app/ports"
	"errors"
	"fmt"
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
	company, err := s.companyRepo.FindByGovID(ctx, govID)
	if err == nil && company == nil {
		fmt.Printf("⚠️ Mocking company for govID: %s\n", govID)
		typeTaxpayer := model.NewTypeTaxpayer("", "", "")
		branchOffices := []model.BranchOffice{
			model.NewBranchOfficeWithPoints("001", "001", "QUITUMBE", []model.PointOfSale{
				model.NewPointOfSale("001", "001", model.EnvironmentTest),
			}),
		}
		comp := model.NewCompanyComplete(
			"mock-id", "Mock Company", "QUITUMBE", govID, "", "", "DOLAR", false, typeTaxpayer, branchOffices,
		)
		return &comp, nil
	}
	return company, err
}
