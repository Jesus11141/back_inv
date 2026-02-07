package adapters

import (
	"bytes"
	"context"
	"crypto/tls"
	"electrodocs/internal/client_notification/app/ports"
	"fmt"
	"io"
	"os"
	"strconv"

	"gopkg.in/gomail.v2"
)

type SMTPEmailSender struct {
	host     string
	port     int
	username string
	password string
	useTLS   bool
}

func NewSMTPEmailSender() ports.NotificationSenderInterface {
	port, err := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if err != nil {
		port = 587 // Default SMTP port
	}

	useTLS := os.Getenv("SMTP_USE_TLS") != "false" // Default to true

	return &SMTPEmailSender{
		host:     os.Getenv("SMTP_HOST"),
		port:     port,
		username: os.Getenv("SMTP_USERNAME"),
		password: os.Getenv("SMTP_PASSWORD"),
		useTLS:   useTLS,
	}
}

func (s *SMTPEmailSender) SendNotification(
	ctx context.Context,
	to []string,
	subject,
	body,
	sender string,
	attachment []byte,
	filename string,
) error {
	// Validate configuration

	if s.host == "" || s.username == "" || s.password == "" {
		return fmt.Errorf("SMTP configuration is incomplete: host, username, and password are required")
	}

	if len(to) == 0 {
		return fmt.Errorf("no recipients specified")
	}

	// Create new message
	m := gomail.NewMessage()
	m.SetHeader("From", sender)
	m.SetHeader("To", to...)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	// Attach file if provided
	if len(attachment) > 0 && filename != "" {
		m.Attach(filename, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := io.Copy(w, bytes.NewReader(attachment))
			return err
		}))
	}

	// Create dialer
	d := gomail.NewDialer(s.host, s.port, s.username, s.password)

	// Configure TLS
	if s.useTLS {
		d.TLSConfig = &tls.Config{
			ServerName: s.host,
			MinVersion: tls.VersionTLS12,
		}
	}

	// Send email with context awareness
	select {
	case <-ctx.Done():
		return fmt.Errorf("email sending cancelled: %w", ctx.Err())
	default:
		if err := d.DialAndSend(m); err != nil {
			return fmt.Errorf("failed to send email: %w", err)
		}
	}

	return nil
}

func (s *SMTPEmailSender) SendNotificationWithMultipleAttachments(
	ctx context.Context,
	to []string,
	subject, body, sender string,
	attachments []struct {
		Content  []byte
		Filename string
	},
) error {
	fmt.Printf("[SMTP] Iniciando envío de email...\n")
	fmt.Printf("[SMTP] Host: %s, Port: %d, Username: %s\n", s.host, s.port, s.username)
	fmt.Printf("[SMTP] Destinatarios: %v\n", to)
	fmt.Printf("[SMTP] Asunto: %s\n", subject)
	fmt.Printf("[SMTP] Adjuntos: %d\n", len(attachments))
	
	if s.host == "" || s.username == "" || s.password == "" {
		fmt.Printf("[SMTP] ERROR: Configuración SMTP incompleta\n")
		return fmt.Errorf("SMTP configuration is incomplete")
	}

	if len(to) == 0 {
		fmt.Printf("[SMTP] ERROR: No hay destinatarios\n")
		return fmt.Errorf("no recipients specified")
	}

	// Create new message
	fmt.Printf("[SMTP] Creando mensaje...\n")
	m := gomail.NewMessage()
	m.SetHeader("From", sender)
	m.SetHeader("To", to...)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)
	fmt.Printf("[SMTP] Mensaje creado exitosamente\n")

	// Attach multiple files
	fmt.Printf("[SMTP] Adjuntando archivos...\n")
	for i, attachment := range attachments {
		if len(attachment.Content) > 0 && attachment.Filename != "" {
			fmt.Printf("[SMTP] Adjuntando archivo %d: %s (%d bytes)\n", i+1, attachment.Filename, len(attachment.Content))
			m.Attach(attachment.Filename, gomail.SetCopyFunc(func(w io.Writer) error {
				_, err := io.Copy(w, bytes.NewReader(attachment.Content))
				return err
			}))
		}
	}
	fmt.Printf("[SMTP] Archivos adjuntados exitosamente\n")

	// Create dialer and send
	fmt.Printf("[SMTP] Creando conexión SMTP...\n")
	d := gomail.NewDialer(s.host, s.port, s.username, s.password)
	if s.useTLS {
		fmt.Printf("[SMTP] Configurando TLS...\n")
		d.TLSConfig = &tls.Config{
			ServerName: s.host,
			MinVersion: tls.VersionTLS12,
		}
	}

	select {
	case <-ctx.Done():
		fmt.Printf("[SMTP] ERROR: Envío cancelado por contexto\n")
		return fmt.Errorf("email sending cancelled: %w", ctx.Err())
	default:
		fmt.Printf("[SMTP] Enviando email...\n")
		err := d.DialAndSend(m)
		if err != nil {
			fmt.Printf("[SMTP] ERROR al enviar: %v\n", err)
			return err
		}
		fmt.Printf("[SMTP] ✅ Email enviado exitosamente\n")
		return nil
	}
}
