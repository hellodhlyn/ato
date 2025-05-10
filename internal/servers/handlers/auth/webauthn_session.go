package auth

import (
	"sync"

	"github.com/go-webauthn/webauthn/webauthn"
)

type WebAuthnSession struct {
	action  string // "register" | "login"
	session *webauthn.SessionData
	user    *WebAuthnUser
}

type WebAuthnSessionStore struct {
	sync.Map
}

var webAuthnSessionStore = &WebAuthnSessionStore{}

func (s *WebAuthnSessionStore) Store(challenge string, session *WebAuthnSession) {
	s.Map.Store(challenge, session)
}

func (s *WebAuthnSessionStore) Load(challenge string) (*WebAuthnSession, bool) {
	session, ok := s.Map.Load(challenge)
	if !ok {
		return nil, false
	}

	return session.(*WebAuthnSession), true
}

func (s *WebAuthnSessionStore) Delete(challenge string) {
	s.Map.Delete(challenge)
}
