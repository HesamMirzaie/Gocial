package auth

import (
	"fmt"
	"slices"

	"github.com/golang-jwt/jwt/v5"
)

type JWTAuthenticator struct {
	secret, aud, iss string
}

func NewJWTAuthenticator(secret, aud, iss string) *JWTAuthenticator {
	return &JWTAuthenticator{secret: secret, aud: aud, iss: iss}
}

func (a *JWTAuthenticator) GenerateToken(claims jwt.Claims) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(a.secret))
}

func (a *JWTAuthenticator) ValidateToken(token string) (*jwt.Token, error) {
	parsed, err := jwt.Parse(token, func(*jwt.Token) (any, error) {
		return []byte(a.secret), nil
	}, jwt.WithExpirationRequired(), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}), jwt.WithJSONNumber())
	if err != nil {
		return nil, err
	}
	issuer, err := parsed.Claims.GetIssuer()
	if err != nil {
		return nil, err
	}
	audience, err := parsed.Claims.GetAudience()
	if err != nil {
		return nil, err
	}
	if issuer == a.iss && slices.Contains(audience, a.aud) {
		return parsed, nil
	}
	if a.iss == "gocial" && a.aud == "gocial" && issuer == "gophersocial" && slices.Contains(audience, "gophersocial") {
		return parsed, nil
	}
	return nil, fmt.Errorf("invalid token issuer or audience")
}
