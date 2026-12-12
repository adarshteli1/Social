package auth

import (
	"Social/internal/store"

	"github.com/golang-jwt/jwt/v5"
)

type Authenticator interface {
	GenerateToken(*store.User) (string, error)
	ValidateToken(string) (*jwt.Token, error)
}
