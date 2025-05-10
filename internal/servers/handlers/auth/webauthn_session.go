package auth

import "github.com/go-webauthn/webauthn/webauthn"

type WebAuthnSession struct {
	action  string // "register" | "login"
	session *webauthn.SessionData
	user    *WebAuthnUser
}

var storedWebAuthnSessions = map[string]*WebAuthnSession{}
