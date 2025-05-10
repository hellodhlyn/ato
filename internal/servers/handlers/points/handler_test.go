package points

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hellodhlyn/ato/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRows struct {
	mock.Mock
	points []db.Point
	idx    int
}

func (m *mockRows) Next() bool {
	return m.idx < len(m.points)
}

func (m *mockRows) Scan(dest ...any) error {
	p := m.points[m.idx]
	m.idx++
	// id, uid, latitude, longitude, altitude, source, raw, created_at, updated_at
	*(dest[0].(*int64)) = p.ID
	*(dest[1].(*string)) = p.Uid
	*(dest[2].(*float64)) = p.Latitude
	*(dest[3].(*float64)) = p.Longitude
	*(dest[4].(*float64)) = p.Altitude
	*(dest[5].(*string)) = p.Source
	*(dest[6].(*[]byte)) = p.Raw
	*(dest[7].(*pgtype.Timestamptz)) = p.CreatedAt
	*(dest[8].(*pgtype.Timestamptz)) = p.UpdatedAt
	return nil
}
func (m *mockRows) Close()                                       {}
func (m *mockRows) Err() error                                   { return nil }
func (m *mockRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (m *mockRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (m *mockRows) Values() ([]any, error)                       { return nil, nil }
func (m *mockRows) RawValues() [][]byte                          { return nil }
func (m *mockRows) Conn() *pgx.Conn                              { return nil }

// mockDBTX implements db.DBTX
// Only Query is used for GetPointsFiltered
// We'll use testify's mock to control the return value
// Exec and QueryRow are dummies

type mockDBTX struct {
	mock.Mock
	points   []db.Point
	queryErr error
}

func (m *mockDBTX) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (m *mockDBTX) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if m.queryErr != nil {
		return nil, m.queryErr
	}
	return &mockRows{points: m.points}, nil
}

func (m *mockDBTX) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return nil
}

func TestHandler_ServeHTTP_GetPoints_Success(t *testing.T) {
	timestamp := time.Now().UTC()
	points := []db.Point{{
		Uid:       "user1",
		Latitude:  1.23,
		Longitude: 4.56,
		Altitude:  7.89,
		CreatedAt: pgtype.Timestamptz{Time: timestamp, Valid: true},
	}}
	mdb := &mockDBTX{points: points}
	logger := slog.Default()
	h := &Handler{queries: db.New(mdb), logger: logger}

	req := httptest.NewRequest(http.MethodGet, "/api/points", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body []PointResponse
	err := json.NewDecoder(resp.Body).Decode(&body)
	assert.NoError(t, err)
	assert.Len(t, body, 1)
	assert.Equal(t, "user1", body[0].Uid)
	assert.Equal(t, 1.23, body[0].Latitude)
	assert.Equal(t, 4.56, body[0].Longitude)
	assert.Equal(t, 7.89, body[0].Altitude)
	assert.Equal(t, timestamp.Format(time.RFC3339), body[0].Timestamp)
}

func TestHandler_ServeHTTP_InvalidMethod(t *testing.T) {
	logger := slog.Default()
	h := &Handler{queries: db.New(&mockDBTX{}), logger: logger}

	req := httptest.NewRequest(http.MethodPost, "/api/points", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandler_ServeHTTP_InvalidPath(t *testing.T) {
	logger := slog.Default()
	h := &Handler{queries: db.New(&mockDBTX{}), logger: logger}

	req := httptest.NewRequest(http.MethodGet, "/api/unknown", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandler_ServeHTTP_InvalidSinceParam(t *testing.T) {
	logger := slog.Default()
	h := &Handler{queries: db.New(&mockDBTX{}), logger: logger}

	req := httptest.NewRequest(http.MethodGet, "/api/points?since=invalid", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	assert.Equal(t, "invalid since timestamp", body["error"])
}

func TestHandler_ServeHTTP_InvalidUntilParam(t *testing.T) {
	logger := slog.Default()
	h := &Handler{queries: db.New(&mockDBTX{}), logger: logger}

	req := httptest.NewRequest(http.MethodGet, "/api/points?until=invalid", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	assert.Equal(t, "invalid until timestamp", body["error"])
}

func TestHandler_ServeHTTP_DBError(t *testing.T) {
	mdb := &mockDBTX{queryErr: errors.New("db error")}
	logger := slog.Default()
	h := &Handler{queries: db.New(mdb), logger: logger}

	req := httptest.NewRequest(http.MethodGet, "/api/points", nil)
	rw := httptest.NewRecorder()

	h.ServeHTTP(rw, req)

	resp := rw.Result()
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	assert.Equal(t, "failed to fetch points", body["error"])
}
