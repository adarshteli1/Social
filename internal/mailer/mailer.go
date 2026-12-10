package mailer

import "embed"

const (
	FromName            = "Social"
	maxRetries          = 3
	UserWelcomeTemplate = "user_invitation.tmpl"
)

//go:embed "templates"
var FS embed.FS

// FOR MAILTRAP testing
type Client interface {
	Send(templatefile, username, email string, data any, IsSandbox bool) (int, error)
}

// type Client interface {
// 	Send(templatefile, username, email string, data any, IsSandbox bool) error
// }
