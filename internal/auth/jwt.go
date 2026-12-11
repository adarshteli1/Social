package auth

import "github.com/dgrijalva/jwt-go"

type JWTAuthenticator struct {
	secret string
	iss    string
	aud    string
}

func NewJWTAuthenticator(secret, iss, aud string) *JWTAuthenticator {
	return &JWTAuthenticator{secret: secret, iss: iss, aud: aud}
}

func (auth *JWTAuthenticator) GenerateToken(claims jwt.Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(auth.secret))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (auth *JWTAuthenticator) ValidateToken(string) (*jwt.Token, error) {
	return nil, nil
}
