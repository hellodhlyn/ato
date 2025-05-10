package collects

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hellodhlyn/ato/internal/collectors/owntracks"
	"github.com/hellodhlyn/ato/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockDB is a mock implementation of db.DBTX
type MockDB struct {
	mock.Mock
}

func (m *MockDB) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	args := m.Called(ctx, sql, arguments)
	return pgconn.CommandTag{}, args.Error(1)
}

func (m *MockDB) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	args := m.Called(ctx, sql, arguments)
	return args.Get(0).(pgx.Rows), args.Error(1)
}

func (m *MockDB) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	args := m.Called(ctx, sql, arguments)
	return args.Get(0).(pgx.Row)
}

// MockQueries wraps MockDB to implement the Queries interface
type MockQueries struct {
	*db.Queries
	mockDB *MockDB
}

func NewMockQueries() *MockQueries {
	mockDB := &MockDB{}
	return &MockQueries{
		Queries: db.New(mockDB),
		mockDB:  mockDB,
	}
}

func TestOwnTrackHandler_ServeHTTP(t *testing.T) {
	dummyAlt := 100

	tests := []struct {
		name           string
		payload        any
		setupMock      func(*MockDB)
		expectedStatus int
	}{
		{
			name: "valid location payload",
			payload: &owntracks.PayloadLocation{
				Type: "location",
				Lat:  37.579617,
				Lon:  126.977041,
				Alt:  &dummyAlt,
				Tst:  1234567890,
			},
			setupMock: func(m *MockDB) {
				m.On("Exec", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
					Return(pgconn.CommandTag{}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:    "invalid payload",
			payload: "invalid json",
			setupMock: func(m *MockDB) {
				// No mock setup needed for invalid payload
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "database error",
			payload: &owntracks.PayloadLocation{
				Type: "location",
				Lat:  37.579617,
				Lon:  126.977041,
				Alt:  &dummyAlt,
				Tst:  1234567890,
			},
			setupMock: func(m *MockDB) {
				m.On("Exec", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
					Return(pgconn.CommandTag{}, pgx.ErrTxClosed)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mock
			mockQueries := NewMockQueries()
			tt.setupMock(mockQueries.mockDB)

			// Create handler
			handler := &OwnTrackHandler{
				queries: mockQueries.Queries,
				logger:  slog.Default(),
			}

			// Create request
			var body []byte
			var err error
			if str, ok := tt.payload.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.payload)
				assert.NoError(t, err)
			}

			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
			w := httptest.NewRecorder()

			// Handle request
			handler.ServeHTTP(w, req)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]string
			err = json.NewDecoder(w.Body).Decode(&response)
			assert.NoError(t, err)

			// Verify mock expectations
			mockQueries.mockDB.AssertExpectations(t)
		})
	}
}
