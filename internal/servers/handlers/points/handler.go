package points

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/hellodhlyn/ato/internal/db"
	"github.com/hellodhlyn/ato/internal/servers/handlers"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var RespondJSON = handlers.RespondJSON

type Handler struct {
	queries *db.Queries
	logger  *slog.Logger
}

func NewHandler(pool *pgxpool.Pool, logger *slog.Logger) *Handler {
	return &Handler{
		queries: db.New(pool),
		logger:  logger,
	}
}

// ServeHTTP handles requests for location points.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/api/points" {
		h.getPoints(w, r)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}

type PointResponse struct {
	Uid       string  `json:"uid"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
	Altitude  float64 `json:"alt"`
	Timestamp string  `json:"timestamp"`
}

// GET /api/points
// [Request Params]
//   - since: since timestamp
//   - until: until timestamp
//
// [Response Body]
//
//	[
//	  {
//	    "uid": "1234567890",
//	    "lat": 37.4852,
//	    "lng": 126.883,
//	    "alt": 10,
//	    "timestamp": "2025-03-09T03:09:39Z"
//	  }
//	]
func (h *Handler) getPoints(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	since, err := parseTimestampParam(q, "since")
	if err != nil {
		RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid since timestamp"})
		return
	}

	until, err := parseTimestampParam(q, "until")
	if err != nil {
		RespondJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid until timestamp"})
		return
	}

	points, err := h.queries.GetPointsFiltered(r.Context(), db.GetPointsFilteredParams{
		Since: toPgTimestamp(since),
		Until: toPgTimestamp(until),
	})
	if err != nil {
		h.logger.Error("Failed to fetch points", "error", err)
		RespondJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch points"})
		return
	}

	responses := make([]PointResponse, len(points))
	for i, point := range points {
		responses[i] = PointResponse{
			Uid:       point.Uid,
			Latitude:  point.Latitude,
			Longitude: point.Longitude,
			Altitude:  point.Altitude,
			Timestamp: point.CreatedAt.Time.Format(time.RFC3339),
		}
	}

	RespondJSON(w, http.StatusOK, responses)
}

// parseTimestampParam parses a query parameter as RFC3339 timestamp and returns a time.Time.
func parseTimestampParam(q interface{ Get(string) string }, key string) (*time.Time, error) {
	val := q.Get(key)
	if val == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func toPgTimestamp(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}
