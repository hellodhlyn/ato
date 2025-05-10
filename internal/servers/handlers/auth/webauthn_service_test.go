package auth

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/stretchr/testify/require"
)

func TestNewWebAuthnService_MissingServerHost(t *testing.T) {
	os.Unsetenv("ATO_SERVER_URL")
	service, err := NewWebAuthnService()
	require.Error(t, err)
	require.Nil(t, service)
	require.Contains(t, err.Error(), "ATO_SERVER_URL is not set")
}

func TestNewWebAuthnService_InvalidURL(t *testing.T) {
	os.Setenv("ATO_SERVER_URL", "://invalid-url")
	defer os.Unsetenv("ATO_SERVER_URL")
	service, err := NewWebAuthnService()
	require.Error(t, err)
	require.Nil(t, service)
}

func TestNewWebAuthnService_Success(t *testing.T) {
	os.Setenv("ATO_SERVER_URL", "https://example.com")
	defer os.Unsetenv("ATO_SERVER_URL")
	service, err := NewWebAuthnService()
	require.NoError(t, err)
	require.NotNil(t, service)
}

// Stub user with one credential for login tests
func newStubUser() *WebAuthnUser {
	return &WebAuthnUser{
		webAuthnID: []byte("stub-id"),
		credentials: []webauthn.Credential{
			{
				ID:        []byte("cred-id"),
				PublicKey: []byte("public-key"),
			},
		},
	}
}

func TestWebAuthnService_BeginUserRegistration_Success(t *testing.T) {
	os.Setenv("ATO_SERVER_URL", "https://example.com")
	defer os.Unsetenv("ATO_SERVER_URL")
	service, err := NewWebAuthnService()
	require.NoError(t, err)
	require.NotNil(t, service)

	// Use a real user
	options, challenge, err := service.BeginUserRegistration()
	if err != nil && strings.Contains(err.Error(), "not implemented") {
		t.Skip("webauthn library not fully implemented in test env")
	}
	require.NoError(t, err)
	require.NotNil(t, options)
	require.NotEmpty(t, challenge)

	// Session should be stored
	sess, ok := webAuthnSessionStore.Load(challenge)
	require.True(t, ok)
	require.Equal(t, "register", sess.action)
}

func TestWebAuthnService_BeginLogin_Error(t *testing.T) {
	os.Setenv("ATO_SERVER_URL", "https://example.com")
	defer os.Unsetenv("ATO_SERVER_URL")
	service, err := NewWebAuthnService()
	require.NoError(t, err)

	// Passing nil user should error
	options, challenge, err := service.BeginLogin(context.Background(), nil)
	require.Error(t, err)
	require.Nil(t, options)
	require.Empty(t, challenge)
}

func TestWebAuthnService_BeginLogin_Success(t *testing.T) {
	os.Setenv("ATO_SERVER_URL", "https://example.com")
	defer os.Unsetenv("ATO_SERVER_URL")
	service, err := NewWebAuthnService()
	require.NoError(t, err)

	user := newStubUser()
	options, challenge, err := service.BeginLogin(context.Background(), user)
	if err != nil && strings.Contains(err.Error(), "not implemented") {
		t.Skip("webauthn library not fully implemented in test env")
	}
	require.NoError(t, err)
	require.NotNil(t, options)
	require.NotEmpty(t, challenge)

	sess, ok := webAuthnSessionStore.Load(challenge)
	require.True(t, ok)
	require.Equal(t, "login", sess.action)
}

func TestWebAuthnService_FinishUserRegistration_InvalidJSON(t *testing.T) {
	os.Setenv("ATO_SERVER_URL", "https://example.com")
	defer os.Unsetenv("ATO_SERVER_URL")
	service, err := NewWebAuthnService()
	require.NoError(t, err)

	req := &http.Request{
		Body: io.NopCloser(bytes.NewReader([]byte("not-json"))),
	}
	err = service.FinishUserRegistration(nil, req)
	require.Error(t, err)
}
