package handlers

import (
	"net/http"
	"os"
)

type ConfigsHandler struct{}

func NewConfigsHandler() *ConfigsHandler {
	return &ConfigsHandler{}
}

// ServeHTTP handles requests for configurations.
//
// GET /api/configs
// [Response Body]
//
//	{
//		"google_maps_api_key": "your_api_key_here"
//	}
func (h *ConfigsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		RespondJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	RespondJSON(w, http.StatusOK, map[string]string{
		"google_maps_api_key": os.Getenv("GOOGLE_MAPS_API_KEY"),
	})
}
