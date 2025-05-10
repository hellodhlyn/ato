package auth

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/hellodhlyn/ato/internal/db"
	"github.com/hellodhlyn/ato/internal/servers/authenticators"
	"github.com/hellodhlyn/ato/internal/servers/handlers"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ResponseJSON = handlers.RespondJSON

type WebAuthnHandler struct {
	webAuthnService *WebAuthnService
	queries         *db.Queries
	logger          *slog.Logger
}

func NewWebAuthnHandler(pool *pgxpool.Pool, logger *slog.Logger) (*WebAuthnHandler, error) {
	webAuthn, err := NewWebAuthnService()
	if err != nil {
		return nil, err
	}

	return &WebAuthnHandler{
		webAuthnService: webAuthn,
		queries:         db.New(pool),
		logger:          logger,
	}, nil
}

// ServeHTTP handles the user credentials request.
//
// GET /auth/webauthn/challenge
// Returns the challenge for user registration or login.
//
// POST /auth/webauthn/users
// Registers a new user.
//
// POST /auth/webauthn/tokens
// Creates a credential for a user.
func (h *WebAuthnHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if r.Method == "GET" && path == "/auth/webauthn/challenge" {
		h.getChallenge(w, r)
	} else if r.Method == "POST" && path == "/auth/webauthn/users" {
		h.registerUser(w, r)
	} else if r.Method == "POST" && path == "/auth/webauthn/tokens" {
		h.createTokens(w, r)
	} else {
		ResponseJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	}
}

type getChallengeResponse struct {
	Challenge           string                        `json:"challenge,omitempty"`
	RegistrationOptions *protocol.CredentialCreation  `json:"registrationOptions,omitempty"`
	LoginOptions        *protocol.CredentialAssertion `json:"loginOptions,omitempty"`
}

func (h *WebAuthnHandler) getChallenge(w http.ResponseWriter, r *http.Request) {
	credential, err := h.queries.GetUserCredential(r.Context())

	// If user credential is not found, try to register a new one
	if err == pgx.ErrNoRows {
		h.beginRegistration(w, r)
		return
	} else if err != nil {
		h.logger.Error("Failed to get user credentials", "error", err)
		ResponseJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	// If user credential is found, try to Login
	err = h.beginLogin(w, r, &credential)
	if err != nil {
		ResponseJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

func (h *WebAuthnHandler) beginRegistration(w http.ResponseWriter, _ *http.Request) {
	options, challenge, err := h.webAuthnService.BeginUserRegistration()
	if err != nil {
		h.logger.Error("Failed to begin user registration", "error", err)
		ResponseJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	ResponseJSON(w, http.StatusOK, &getChallengeResponse{Challenge: challenge, RegistrationOptions: options})
}

func (h *WebAuthnHandler) registerUser(w http.ResponseWriter, r *http.Request) {
	err := h.webAuthnService.FinishUserRegistration(h.queries, r)
	if err != nil {
		h.logger.Error("Failed to finish user registration", "error", err)
		ResponseJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	ResponseJSON(w, http.StatusCreated, nil)
}

func (h *WebAuthnHandler) beginLogin(w http.ResponseWriter, r *http.Request, credential *db.WebAuthnCredential) error {
	var webAuthnCredential webauthn.Credential
	err := json.Unmarshal(credential.RawData, &webAuthnCredential)
	if err != nil {
		h.logger.Error("Failed to unmarshal user credential", "error", err)
		return err
	}

	user := NewWebAuthnUserWithID(credential.WebAuthnID)
	user.AddCredential(webAuthnCredential)

	options, challenge, err := h.webAuthnService.BeginLogin(r.Context(), user)
	if err != nil {
		h.logger.Error("Failed to begin user login", "error", err)
		return err
	}

	ResponseJSON(w, http.StatusOK, &getChallengeResponse{Challenge: challenge, LoginOptions: options})
	return nil
}

func (h *WebAuthnHandler) createTokens(w http.ResponseWriter, r *http.Request) {
	err := h.webAuthnService.FinishUserLogin(h.queries, r)
	if err != nil {
		h.logger.Error("Failed to finish user login", "error", err)
		ResponseJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	accessToken, err := authenticators.GenerateUserAccessToken()
	if err != nil {
		h.logger.Error("Failed to generate user access token", "error", err)
		ResponseJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	ResponseJSON(w, http.StatusCreated, map[string]string{"accessToken": accessToken})
}
