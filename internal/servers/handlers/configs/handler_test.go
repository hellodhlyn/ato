package configs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandler_ServeHTTP_GetConfigs(t *testing.T) {
	// Set up a test value for the environment variable
	testAPIKey := uuid.New().String()
	os.Setenv("GOOGLE_MAPS_API_KEY", testAPIKey)
	defer os.Unsetenv("GOOGLE_MAPS_API_KEY")

	h := NewHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/configs", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	require.Equal(t, http.StatusOK, resp.StatusCode, "expected status 200")

	var body map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body), "failed to decode response")

	assert.Equal(t, testAPIKey, body["google_maps_api_key"], "google_maps_api_key should match")
}

func TestHandler_ServeHTTP_InvalidMethod(t *testing.T) {
	h := NewHandler()
	req := httptest.NewRequest(http.MethodPost, "/api/configs", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode, "expected status 404 for invalid method")
}

func TestHandler_ServeHTTP_InvalidPath(t *testing.T) {
	h := NewHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/unknown", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode, "expected status 404 for invalid path")
}
