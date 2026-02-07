package service

import (
	"context"
	"electrodocs/internal/invoice_builder/app/model"
	"electrodocs/internal/invoice_builder/app/ports"
	company_ports "electrodocs/internal/subscription/app/ports"
	"fmt"
)

type invoiceService struct {
	fileStorage ports.FileStorage
	builder     ports.InvoiceBuilder
	companyRepo company_ports.CompanyRepository
}

func NewInvoiceService(
	fileStorage ports.FileStorage,
	builder ports.InvoiceBuilder,
	companyRepo company_ports.CompanyRepository,
) *invoiceService {
	return &invoiceService{
		fileStorage: fileStorage,
		builder:     builder,
		companyRepo: companyRepo,
	}
}

func (s *invoiceService) GenerateInvoice(
	ctx context.Context,
	invoice *model.Invoice,
	documentLocation model.FileLocation,
	format ports.OutputFormat,
) (string, error) {
	content, err := s.builder.Build(ctx, invoice)
	if err != nil {
		return "", fmt.Errorf("failed to build invoice: %w", err)
	}

	// Generate filename from access key
	accessKey := invoice.GetAccessKey()
	if accessKey == "" {
		return "", fmt.Errorf("access key is empty, cannot generate filename")
	}

	// Use the full path from documentLocation
	fileName := documentLocation.Path()
	
	// If no path provided, use access key as filename
	if fileName == "" {
		fileName = accessKey + ".xml"
	}

	url, err := s.fileStorage.Store(ctx, fileName, content)

	if err != nil {
		return "", fmt.Errorf("failed to store invoice: %w", err)
	}

	return url, nil
}
