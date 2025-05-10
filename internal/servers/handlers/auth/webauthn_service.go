package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/hellodhlyn/ato/internal/db"
)

// WebAuthnService is a service for WebAuthn.
type WebAuthnService struct {
	webAuthn *webauthn.WebAuthn
}

func NewWebAuthnService() (*WebAuthnService, error) {
	serverURL := os.Getenv("ATO_SERVER_URL")
	if serverURL == "" {
		return nil, errors.New("ATO_SERVER_URL is not set")
	}

	parsedURL, err := url.Parse(serverURL)
	if err != nil {
		return nil, err
	}

	webAuthn, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "ATO",
		RPID:          strings.Split(parsedURL.Host, ":")[0],
		RPOrigins:     []string{serverURL},
		Timeouts: webauthn.TimeoutsConfig{
			Login: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: 60 * time.Second,
			},
			Registration: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: 60 * time.Second,
			},
		},
	})
	if err != nil {
		return nil, err
	}

	return &WebAuthnService{
		webAuthn: webAuthn,
	}, nil
}

// BeginUserRegistration generates a challenge for a user to register.
func (a *WebAuthnService) BeginUserRegistration() (*protocol.CredentialCreation, string, error) {
	user, err := NewWebAuthnUser()
	if err != nil {
		return nil, "", err
	}

	options, session, err := a.webAuthn.BeginRegistration(user)
	if err != nil {
		return nil, "", err
	}

	webAuthnSessionStore.Store(session.Challenge, &WebAuthnSession{
		action:  "register",
		session: session,
		user:    user,
	})

	return options, session.Challenge, nil
}

type RegistrationRequest struct {
	Challenge            string                               `json:"challenge"`
	RegistrationResponse *protocol.CredentialCreationResponse `json:"registrationResponse"`
}

// FinishUserRegistration validates the registration response and creates a new user credential.
func (a *WebAuthnService) FinishUserRegistration(queries *db.Queries, r *http.Request) error {
	var registrationRequest RegistrationRequest
	if err := json.NewDecoder(r.Body).Decode(&registrationRequest); err != nil {
		return err
	}

	session, ok := webAuthnSessionStore.Load(registrationRequest.Challenge)
	if !ok || session == nil || session.action != "register" {
		return errors.New("registration session not found")
	}
	webAuthnSessionStore.Delete(registrationRequest.Challenge)

	rawResponse, err := json.Marshal(registrationRequest.RegistrationResponse)
	if err != nil {
		return err
	}

	parsedResponse, err := protocol.ParseCredentialCreationResponseBytes(rawResponse)
	if err != nil {
		return err
	}

	credential, err := a.webAuthn.CreateCredential(session.user, *session.session, parsedResponse)
	if err != nil {
		return err
	}

	rawCredential, err := json.Marshal(credential)
	if err != nil {
		return err
	}

	err = queries.InsertUserCredential(r.Context(), db.InsertUserCredentialParams{
		WebAuthnID:      session.user.WebAuthnID(),
		CredentialID:    credential.ID,
		PublicKey:       credential.PublicKey,
		AttestationType: credential.AttestationType,
		RawData:         rawCredential,
	})
	return err
}

// BeginUserLogin generates a challenge for a user to login.
func (a *WebAuthnService) BeginLogin(ctx context.Context, user *WebAuthnUser) (*protocol.CredentialAssertion, string, error) {
	if user == nil {
		return nil, "", errors.New("user is nil")
	}
	options, session, err := a.webAuthn.BeginLogin(user)
	if err != nil {
		return nil, "", err
	}

	webAuthnSessionStore.Store(session.Challenge, &WebAuthnSession{
		action:  "login",
		session: session,
		user:    user,
	})

	return options, session.Challenge, nil
}

type LoginRequest struct {
	Challenge     string                                `json:"challenge"`
	LoginResponse *protocol.CredentialAssertionResponse `json:"loginResponse"`
}

func (a *WebAuthnService) FinishUserLogin(queries *db.Queries, r *http.Request) error {
	var loginRequest LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&loginRequest); err != nil {
		return err
	}

	session, ok := webAuthnSessionStore.Load(loginRequest.Challenge)
	if !ok || session == nil || session.action != "login" {
		return errors.New("login session not found")
	}
	webAuthnSessionStore.Delete(loginRequest.Challenge)

	rawResponse, err := json.Marshal(loginRequest.LoginResponse)
	if err != nil {
		return err
	}

	parsedResponse, err := protocol.ParseCredentialRequestResponseBytes(rawResponse)
	if err != nil {
		return err
	}

	credential, err := a.webAuthn.ValidateLogin(session.user, *session.session, parsedResponse)
	if err != nil {
		return err
	} else if credential.Authenticator.CloneWarning {
		return errors.New("clone warning")
	}

	rawCredential, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	return queries.UpdateUserCredentialRawData(r.Context(), db.UpdateUserCredentialRawDataParams{
		WebAuthnID: session.user.WebAuthnID(),
		RawData:    rawCredential,
	})
}
