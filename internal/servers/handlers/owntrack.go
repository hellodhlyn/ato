package handlers

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/hellodhlyn/ato/internal/db"
	"github.com/hellodhlyn/ato/internal/owntrack"
	"github.com/hellodhlyn/ato/internal/points"
	"github.com/jackc/pgx/v5"
)

type OwnTrackHandler struct {
	queries *db.Queries
	logger  *slog.Logger
}

func NewOwnTrackHandler(conn *pgx.Conn, logger *slog.Logger) *OwnTrackHandler {
	return &OwnTrackHandler{
		queries: db.New(conn),
		logger:  logger,
	}
}

func (h *OwnTrackHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	message, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("Failed to read OwnTrack payload", "error", err)
		RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read payload"})
		return
	}

	payload, err := owntrack.ParsePayload(message)
	if err != nil {
		h.logger.Error("Failed to parse OwnTrack payload", "error", err)
		RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}

	switch payload := payload.(type) {
	case *owntrack.PayloadLocation:
		point := points.NewOwntrackPoint(payload, message)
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
