package mailer

import (
	"bytes"
	"errors"
	"html/template"

	gomail "gopkg.in/mail.v2"
)

type MailtrapClient struct {
	FromEmail string
	ApiKey    string
}

func NewMailTrapClient(apiKey string, fromEmail string) (*MailtrapClient, error) {
	if apiKey == "" {
		return &MailtrapClient{}, errors.New("api key is required")
	}
	return &MailtrapClient{
		FromEmail: fromEmail,
		ApiKey:    apiKey,
	}, nil
}

func (m *MailtrapClient) Send(templatefile, username, email string, data any, isSandbox bool) (int, error) {
	tmpl, err := template.ParseFS(FS, "templates/"+templatefile)
	if err != nil {
		return -1, err
	}

	subject := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(subject, "subject", data)
	if err != nil {
		return -1, err
	}

	body := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(body, "body", data)
	if err != nil {
		return -1, err
	}

	message := gomail.NewMessage()
	message.SetHeader("From", m.FromEmail)
	message.SetHeader("To", email)
	message.SetHeader("Subject", subject.String())

	message.AddAlternative("text/html", body.String())
	dialer := gomail.NewDialer("sandbox.smtp.mailtrap.io", 2525, "4264c79221464f", "d9af40ee4f2765")
	if err := dialer.DialAndSend(message); err != nil {
		return -1, err
	}

	return 200, nil
}
