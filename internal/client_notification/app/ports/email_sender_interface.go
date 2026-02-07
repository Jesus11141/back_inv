package ports

import "context"

type NotificationSenderInterface interface {
	SendNotification(ctx context.Context, to []string, subject, body, sender string, attachment []byte, filename string) error
}
