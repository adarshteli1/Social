package mailer

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"time"

	"github.com/resend/resend-go/v2"
)

type ResendMailer struct {
	fromEmail string
	apiKey    string
	client    *resend.Client
}

func NewResend(apiKey string, fromEmail string) *ResendMailer {
	client := resend.NewClient(apiKey)
	return &ResendMailer{
		fromEmail: fromEmail,
		apiKey:    apiKey,
		client:    client,
	}
}

func (m *ResendMailer) Send(templatefile, username, email string, data any, isSandbox bool) error {
	tmpl, err := template.ParseFS(FS, "templates/"+templatefile)
	if err != nil {
		return err
	}

	subject := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(subject, "subject", data)
	if err != nil {
		return err
	}

	body := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(body, "body", data)
	if err != nil {
		return err
	}

	if isSandbox {
		log.Printf("Sandbox mode enabled: skipping email send to %v", email)
		return nil
	}

	message := &resend.SendEmailRequest{
		From:    fmt.Sprintf("%s <%s>", FromName, m.fromEmail),
		To:      []string{email},
		Subject: subject.String(),
		Html:    body.String(),
	}

	for i := 0; i < maxRetries; i++ {
		response, err := m.client.Emails.Send(message)
		if err != nil {
			log.Printf("Failed to send email to %v, attempt %d of %d", email, i+1, maxRetries)
			log.Printf("Error: %v", err.Error())
			time.Sleep(time.Second * time.Duration(i+1))
			continue
		}

		log.Printf("Email sent to %v with ID %v", email, response.Id)
		return nil
	}

	return fmt.Errorf("failed to send email after %d attempts", maxRetries)
}
