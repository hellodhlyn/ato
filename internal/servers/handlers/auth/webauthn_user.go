package auth

import (
	"crypto/rand"

	"github.com/go-webauthn/webauthn/webauthn"
)

// WebAuthnUser is a user for WebAuthn.
type WebAuthnUser struct {
	webAuthnID  []byte
	credentials []webauthn.Credential
}

func NewWebAuthnUser() (*WebAuthnUser, error) {
	webAuthnID := make([]byte, 64)
	_, err := rand.Read(webAuthnID)
	if err != nil {
		return nil, err
	}

	return &WebAuthnUser{
		webAuthnID: webAuthnID,
	}, nil
}

func NewWebAuthnUserWithID(webAuthnID []byte) *WebAuthnUser {
	return &WebAuthnUser{
		webAuthnID: webAuthnID,
	}
}

func (u *WebAuthnUser) WebAuthnID() []byte {
	return u.webAuthnID
}

func (u *WebAuthnUser) WebAuthnName() string {
	return "ATO User"
}

func (u *WebAuthnUser) WebAuthnDisplayName() string {
	return "ATO User"
}

func (u *WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.credentials
}

func (u *WebAuthnUser) AddCredential(credential webauthn.Credential) {
	u.credentials = append(u.credentials, credential)
}
