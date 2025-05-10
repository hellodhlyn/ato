package collects

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/hellodhlyn/ato/internal/collectors/owntracks"
	"github.com/hellodhlyn/ato/internal/db"
	"github.com/hellodhlyn/ato/internal/points"
	"github.com/hellodhlyn/ato/internal/servers/handlers"
	"github.com/jackc/pgx/v5/pgxpool"
)

var RespondJSON = handlers.RespondJSON

type OwnTrackHandler struct {
	queries *db.Queries
	logger  *slog.Logger
}

func NewOwnTrackHandler(pool *pgxpool.Pool, logger *slog.Logger) *OwnTrackHandler {
	return &OwnTrackHandler{
		queries: db.New(pool),
		logger:  logger,
	}
}

// ServeHTTP handles requests for OwnTrack payloads.
func (h *OwnTrackHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	message, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("Failed to read OwnTrack payload", "error", err)
		RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read payload"})
		return
	}

	payload, err := owntracks.ParsePayload(message)
	if err != nil {
		h.logger.Error("Failed to parse OwnTrack payload", "error", err)
		RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	switch payload := payload.(type) {
	case *owntracks.PayloadLocation:
		point := points.NewOwnTracksPoint(payload, message)
		err = h.queries.InsertPoint(r.Context(), db.InsertPointParams{
			Uid:       point.UID,
			Latitude:  point.Latitude,
			Longitude: point.Longitude,
			Altitude:  point.Altitude,
			Source:    point.Source,
			Raw:       point.Raw,
		})
		if err != nil {
			h.logger.Error("Failed to save point", "error", err)
			RespondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save point"})
			return
		}
	}

	RespondJSON(w, http.StatusCreated, map[string]string{"result": "ok"})
}
