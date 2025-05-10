package authenticators

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenereteUserAccessToken() (string, error) {
	secret, err := sessionSecret()
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(7 * 24 * time.Hour).Unix(),
	})

	return token.SignedString(secret)
}

func ValidateUserAccessToken(token string) error {
	secret, err := sessionSecret()
	if err != nil {
		return err
	}

	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		return secret, nil
	})
	if err != nil {
		return err
	}
	if !parsedToken.Valid {
		return errors.New("invalid token")
	}

	return nil
}

func sessionSecret() ([]byte, error) {
	secret := os.Getenv("ATO_SESSION_SECRET")
	if secret == "" {
		return nil, errors.New("ATO_SESSION_SECRET is not set")
	}
	return []byte(secret), nil
}
