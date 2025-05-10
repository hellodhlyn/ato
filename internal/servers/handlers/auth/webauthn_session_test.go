package auth

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebAuthnSessionStore_StoreAndLoad(t *testing.T) {
	store := &WebAuthnSessionStore{}
	challenge := uuid.New().String()
	session := &WebAuthnSession{
		action:  "register",
		session: nil, // can be nil for this test
		user:    nil, // can be nil for this test
	}

	store.Store(challenge, session)
	loaded, ok := store.Load(challenge)
	require.True(t, ok, "expected to load session, got not found")
	assert.Same(t, session, loaded, "loaded session does not match stored session")
}

func TestWebAuthnSessionStore_LoadNotFound(t *testing.T) {
	store := &WebAuthnSessionStore{}
	_, ok := store.Load(uuid.New().String())
	assert.False(t, ok, "expected not to find session for missing challenge")
}

func TestWebAuthnSessionStore_Delete(t *testing.T) {
	store := &WebAuthnSessionStore{}
	challenge := uuid.New().String()
	session := &WebAuthnSession{action: "login"}
	store.Store(challenge, session)

	store.Delete(challenge)
	_, ok := store.Load(challenge)
	assert.False(t, ok, "expected session to be deleted")
}
