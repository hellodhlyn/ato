package authenticators

import (
	"context"
	"crypto/rand"
	"crypto/sha512"
	"fmt"
	"math/big"
	"slices"

	"github.com/hellodhlyn/ato/internal/db"
)

var allowedScopes = []string{"collect:owntracks"}

func GenerateAPICredential(ctx context.Context, queries *db.Queries, scopes []string) (string, error) {
	if len(scopes) == 0 {
		return "", fmt.Errorf("no scopes provided")
	}

	for _, scope := range scopes {
		if !slices.Contains(allowedScopes, scope) {
			return "", fmt.Errorf("invalid scope: %s", scope)
		}
	}

	// Generate a random token (36 chars, alphanumeric) and prefix with "ato_"
	const tokenLength = 36
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	randomString := func(length int) (string, error) {
		b := make([]byte, length)
		for i := range b {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
			if err != nil {
				return "", err
			}
			b[i] = charset[n.Int64()]
		}
		return string(b), nil
	}

	tokenBody, err := randomString(tokenLength)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	token := "ato_" + tokenBody

	// Hash the token with SHA-512
	h := sha512.New()
	h.Write([]byte(token))
	hash := h.Sum(nil)

	// Store in DB
	err = queries.InsertAPICredential(ctx, db.InsertAPICredentialParams{
		ApiTokenHash: hash,
		Scopes:       scopes,
	})
	if err != nil {
		return "", fmt.Errorf("failed to store credential: %w", err)
	}

	return token, nil
}

func ValidateAPICredential(ctx context.Context, queries *db.Queries, token string, scope string) error {
	// Hash the token with SHA-512
	h := sha512.New()
	h.Write([]byte(token))
	hash := h.Sum(nil)

	// Check if the hash exists in the DB
	credential, err := queries.GetAPICredential(ctx, hash)
	if err != nil {
		return fmt.Errorf("failed to get credential: %w", err)
	}

	if credential.ApiTokenHash == nil {
		return fmt.Errorf("invalid token")
	}

	// Check if the scope matches
	if !slices.Contains(credential.Scopes, scope) {
		return fmt.Errorf("invalid scope")
	}
	return nil
}
