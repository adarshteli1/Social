package mailer

import (
	"bytes"
	"errors"
	"html/template"

	gomail "gopkg.in/mail.v2"
)

type MailtrapClient struct {
	MailHostName string
	MailUsername string
	MailPassword string
	FromEmail    string
}

func NewMailTrapClient(MailHostName, MailUsername, MailPassword, fromEmail string) (*MailtrapClient, error) {
	if MailHostName == "" || MailUsername == "" || MailPassword == "" || fromEmail == "" {
		return nil, errors.New("mailtrap SMTP configuration is incomplete")
	}
	return &MailtrapClient{
		MailHostName: MailHostName,
		MailUsername: MailUsername,
		MailPassword: MailPassword,
		FromEmail:    fromEmail,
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
	dialer := gomail.NewDialer(m.MailHostName, 2525, m.MailUsername, m.MailPassword)
	if err := dialer.DialAndSend(message); err != nil {
		return -1, err
	}

	return 200, nil
}
