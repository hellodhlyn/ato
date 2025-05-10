package authenticators

import (
	"context"
	"crypto/sha512"
	"strings"
	"testing"

	"github.com/hellodhlyn/ato/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockDB implements db.DBTX using testify's mock
// Only Exec is needed for InsertAPICredential
// (Query/QueryRow can panic if called)
type MockDB struct {
	mock.Mock
}

func (m *MockDB) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	callArgs := m.Called(ctx, sql, args)
	return pgconn.CommandTag{}, callArgs.Error(1)
}
func (m *MockDB) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	panic("not implemented")
}
func (m *MockDB) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	panic("not implemented")
}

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

func TestGenerateAPICredential_Success(t *testing.T) {
	mockQueries := NewMockQueries()
	mockQueries.mockDB.On("Exec", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(pgconn.CommandTag{}, nil)

	token, err := GenerateAPICredential(context.Background(), mockQueries.Queries, []string{"collect:owntracks"})
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(token, "ato_"))
	assert.Len(t, token, 40)

	// Check hash matches what would be stored
	h := sha512.New()
	h.Write([]byte(token))
	hash := h.Sum(nil)

	// Find the Exec call and check the hash argument
	found := false
	for _, call := range mockQueries.mockDB.Calls {
		if call.Method == "Exec" {
			args := call.Arguments.Get(2).([]interface{})
			if len(args) > 0 {
				if hashArg, ok := args[0].([]byte); ok {
					assert.Equal(t, hash, hashArg)
				}
			}
			found = true
		}
	}
	assert.True(t, found, "Exec should be called")
	mockQueries.mockDB.AssertExpectations(t)
}

func TestGenerateAPICredential_NoScopes(t *testing.T) {
	mockQueries := NewMockQueries()
	token, err := GenerateAPICredential(context.Background(), mockQueries.Queries, nil)
	assert.Error(t, err)
	assert.Empty(t, token)
	mockQueries.mockDB.AssertExpectations(t)
}

func TestGenerateAPICredential_InvalidScope(t *testing.T) {
	mockQueries := NewMockQueries()
	token, err := GenerateAPICredential(context.Background(), mockQueries.Queries, []string{"bad:scope"})
	assert.Error(t, err)
	assert.Empty(t, token)
	mockQueries.mockDB.AssertExpectations(t)
}

func TestGenerateAPICredential_DBError(t *testing.T) {
	mockQueries := NewMockQueries()
	mockQueries.mockDB.On("Exec", mock.Anything, mock.AnythingOfType("string"), mock.Anything).
		Return(pgconn.CommandTag{}, assert.AnError)

	token, err := GenerateAPICredential(context.Background(), mockQueries.Queries, []string{"collect:owntracks"})
	assert.Error(t, err)
	assert.Empty(t, token)
	mockQueries.mockDB.AssertExpectations(t)
}

// --- ValidateAPICredential tests ---
type mockDBTX struct {
	queryRowFunc func(ctx context.Context, sql string, args ...interface{}) pgx.Row
}

func (m *mockDBTX) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}
func (m *mockDBTX) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	panic("not implemented")
}
func (m *mockDBTX) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return m.queryRowFunc(ctx, sql, args...)
}

type mockRow struct {
	scanFunc func(dest ...interface{}) error
}

func (m *mockRow) Scan(dest ...interface{}) error {
	return m.scanFunc(dest...)
}

func TestValidateAPICredential_Success(t *testing.T) {
	token := "ato_validtoken"
	h := sha512.New()
	h.Write([]byte(token))
	hash := h.Sum(nil)

	mdb := &mockDBTX{
		queryRowFunc: func(ctx context.Context, sql string, args ...interface{}) pgx.Row {
			return &mockRow{
				scanFunc: func(dest ...interface{}) error {
					*(dest[0].(*int64)) = 1
					*(dest[1].(*[]byte)) = hash
					*(dest[2].(*[]string)) = []string{"collect:owntracks"}
					return nil
				},
			}
		},
	}
	queries := db.New(mdb)

	err := ValidateAPICredential(context.Background(), queries, token, "collect:owntracks")
	assert.NoError(t, err)
}

func TestValidateAPICredential_InvalidToken(t *testing.T) {
	token := "ato_invalidtoken"
	h := sha512.New()
	h.Write([]byte(token))
	_ = h.Sum(nil)

	mdb := &mockDBTX{
		queryRowFunc: func(ctx context.Context, sql string, args ...interface{}) pgx.Row {
			return &mockRow{
				scanFunc: func(dest ...interface{}) error {
					return assert.AnError
				},
			}
		},
	}
	queries := db.New(mdb)

	err := ValidateAPICredential(context.Background(), queries, token, "collect:owntracks")
	assert.Error(t, err)
}

func TestValidateAPICredential_InvalidScope(t *testing.T) {
	token := "ato_validtoken"
	h := sha512.New()
	h.Write([]byte(token))
	hash := h.Sum(nil)

	mdb := &mockDBTX{
		queryRowFunc: func(ctx context.Context, sql string, args ...interface{}) pgx.Row {
			return &mockRow{
				scanFunc: func(dest ...interface{}) error {
					*(dest[0].(*int64)) = 1
					*(dest[1].(*[]byte)) = hash
					*(dest[2].(*[]string)) = []string{"other:scope"}
					return nil
				},
			}
		},
	}
	queries := db.New(mdb)

	err := ValidateAPICredential(context.Background(), queries, token, "collect:owntracks")
	assert.Error(t, err)
}

func TestValidateAPICredential_DBError(t *testing.T) {
	token := "ato_validtoken"
	h := sha512.New()
	h.Write([]byte(token))
	_ = h.Sum(nil)

	mdb := &mockDBTX{
		queryRowFunc: func(ctx context.Context, sql string, args ...interface{}) pgx.Row {
			return &mockRow{
				scanFunc: func(dest ...interface{}) error {
					return assert.AnError
				},
			}
		},
	}
	queries := db.New(mdb)

	err := ValidateAPICredential(context.Background(), queries, token, "collect:owntracks")
	assert.Error(t, err)
}
