package auth

import (
	"Social/internal/store"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "test"

var test_claims = jwt.MapClaims{
	"sub": int64(110),
	"exp": time.Now().Add(time.Hour).Unix(),
	"iat": time.Now().Unix(),
	"nbf": time.Now().Unix(),
	"iss": "test-aud",
	"aud": "test-aud",
}

type MockAuthenticator struct{}

func (auth *MockAuthenticator) GenerateToken(user *store.User) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, test_claims)
	return token.SignedString([]byte(secret))
}
func (auth *MockAuthenticator) ValidateToken(token string) (*jwt.Token, error) {
	return jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
}
