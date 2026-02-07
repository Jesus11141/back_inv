package adapters

import (
	"context"
	"electrodocs/internal/subscription/app/model"
	"electrodocs/internal/subscription/app/ports"
	"log"
)

type InMemoryEmailAdapter struct {
	sentEmails []EmailMessage
}

func NewInMemoryEmailAdapter() ports.NotificationService {
	return &InMemoryEmailAdapter{
		sentEmails: make([]EmailMessage, 0),
	}
}

func (e *InMemoryEmailAdapter) SendWelcomeEmail(ctx context.Context, company *model.Company) error {
	message := EmailMessage{
		To:      company.GetCompanyEmail(),
		Subject: "Welcome!",
		Body:    "Welcome " + company.GetCompanyName(),
	}

	e.sentEmails = append(e.sentEmails, message)
	log.Printf("Email sent to %s: %s", message.To, message.Subject)

	return nil
}

func (e *InMemoryEmailAdapter) GetSentEmails() []EmailMessage {
	return e.sentEmails
}

type EmailMessage struct {
	To      string
	Subject string
	Body    string
}
