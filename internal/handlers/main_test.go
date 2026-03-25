package handlers

import (
	"os"
	"testing"

	"paprika-backend/internal/logger"
	"paprika-backend/internal/testutil"
	"paprika-backend/internal/validation"

	"gorm.io/gorm"
)

// testDB is shared across all integration tests in this package.
var testDB *gorm.DB

func TestMain(m *testing.M) {
	// Init auth, validator, logger (required by handlers)
	testutil.InitAuth()
	validation.Init()
	logger.Init()

	// Connect to test DB — skips if unavailable
	testDB = setupDB()

	os.Exit(m.Run())
}

// setupDB connects to the test database.
// Returns nil if DB is unavailable (individual tests must skip in that case).
func setupDB() *gorm.DB {
	// We cannot call t.Skip() in TestMain, so we use a sentinel.
	// Individual tests call requireDB(t) which skips if testDB == nil.
	db, err := connectTestDB()
	if err != nil {
		return nil
	}
	return db
}

// requireDB skips the test if the test database is not available.
func requireDB(t *testing.T) {
	t.Helper()
	if testDB == nil {
		t.Skip("skipping integration test: test DB not available (set TEST_DB_* env vars)")
	}
}

// clean truncates relevant tables before each test for isolation.
func clean(t *testing.T) {
	t.Helper()
	testutil.TruncateAll(t, testDB)
}
