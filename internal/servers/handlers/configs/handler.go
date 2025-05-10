package configs

import (
	"net/http"
	"os"

	"github.com/hellodhlyn/ato/internal/servers/handlers"
)

var RespondJSON = handlers.RespondJSON

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// ServeHTTP handles requests for configurations.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/api/configs" {
		h.getConfigs(w, r)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

// GET /api/configs
// [Response Body]
//
//	{
//		"google_maps_api_key": "your_api_key_here"
//	}
func (h *Handler) getConfigs(w http.ResponseWriter, _ *http.Request) {
	RespondJSON(w, http.StatusOK, map[string]string{
		"google_maps_api_key": os.Getenv("GOOGLE_MAPS_API_KEY"),
	})
}
