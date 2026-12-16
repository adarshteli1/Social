package auth

import (
	"Social/internal/store"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTAuthenticator struct {
	secret string
	iss    string
	aud    string
	exp    time.Duration
}

func NewJWTAuthenticator(secret, iss, aud string, exp time.Duration) *JWTAuthenticator {
	return &JWTAuthenticator{secret: secret, iss: iss, aud: aud, exp: exp}
}

func (auth *JWTAuthenticator) GenerateToken(user *store.User) (string, error) {
	claims := jwt.MapClaims{
		"sub": user.UserID,
		"exp": time.Now().Add(auth.exp).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"iss": auth.iss,
		"aud": auth.aud,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(auth.secret))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (auth *JWTAuthenticator) ValidateToken(token string) (*jwt.Token, error) {
	return jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte(auth.secret), nil
	},
		jwt.WithExpirationRequired(),
		jwt.WithAudience(auth.aud), jwt.WithIssuer(auth.iss), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}),
	)
}
