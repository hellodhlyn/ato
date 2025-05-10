package authenticators

import (
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestGenerateUserAccessToken_Success(t *testing.T) {
	os.Setenv("ATO_SESSION_SECRET", uuid.New().String())
	defer os.Unsetenv("ATO_SESSION_SECRET")

	token, err := GenerateUserAccessToken()
	require.NoError(t, err)
	require.NotEmpty(t, token)

	err = ValidateUserAccessToken(token)
	require.NoError(t, err)
}

func TestGenerateUserAccessToken_MissingSecret(t *testing.T) {
	os.Unsetenv("ATO_SESSION_SECRET")
	_, err := GenerateUserAccessToken()
	require.Error(t, err)
	require.Contains(t, err.Error(), "ATO_SESSION_SECRET is not set")
}

func TestValidateUserAccessToken_MissingSecret(t *testing.T) {
	os.Unsetenv("ATO_SESSION_SECRET")
	err := ValidateUserAccessToken("sometoken")
	require.Error(t, err)
	require.Contains(t, err.Error(), "ATO_SESSION_SECRET is not set")
}

func TestValidateUserAccessToken_InvalidToken(t *testing.T) {
	os.Setenv("ATO_SESSION_SECRET", uuid.New().String())
	defer os.Unsetenv("ATO_SESSION_SECRET")
	err := ValidateUserAccessToken("invalid-token-value")
	require.Error(t, err)
}

func TestValidateUserAccessToken_ExpiredToken(t *testing.T) {
	os.Setenv("ATO_SESSION_SECRET", uuid.New().String())
	defer os.Unsetenv("ATO_SESSION_SECRET")

	// Create an expired token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iat": time.Now().Add(-8 * 24 * time.Hour).Unix(),
		"exp": time.Now().Add(-7 * 24 * time.Hour).Unix(),
	})

	tokenStr, err := token.SignedString([]byte(os.Getenv("ATO_SESSION_SECRET")))
	require.NoError(t, err)

	err = ValidateUserAccessToken(tokenStr)
	require.Error(t, err)
}
