package model

type EmailTemplate struct {
	Subject string
	Body    string
	Sender  string
}

func NewEmailTemplate(subject, body, sender string) EmailTemplate {
	return EmailTemplate{
		Subject: subject,
		Body:    body,
		Sender:  sender,
	}
}
