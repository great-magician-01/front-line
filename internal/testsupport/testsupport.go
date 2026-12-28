package testsupport

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"

	"github.com/great-magician-01/front-line/internal/config"
	"github.com/great-magician-01/front-line/internal/store"
)

// RequireDB loads the repository .env and skips unless FRONTLINE_DB_TESTS=1.
func RequireDB(t *testing.T) config.Config {
	t.Helper()
	if os.Getenv("FRONTLINE_DB_TESTS") != "1" {
		t.Skip("set FRONTLINE_DB_TESTS=1 to run PostgreSQL integration tests against isolated schemas")
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve repository root")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
	if err := godotenv.Load(filepath.Join(root, ".env")); err != nil {
		t.Fatalf("load repository .env: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	return cfg
}

// OpenStore opens an empty isolated schema, applies migrations and drops the schema on cleanup.
func OpenStore(t *testing.T, cfg config.Config) *store.Store {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	schema := fmt.Sprintf("front_line_it_%d_%s", time.Now().UnixNano(), uuid.NewString()[:8])
	st, err := store.Open(ctx, cfg.DSN(), schema)
	if err != nil {
		t.Fatalf("open isolated store: %v", err)
	}
	if err := st.Migrate(ctx); err != nil {
		st.Close()
		dropSchema(t, cfg, schema)
		t.Fatalf("migrate isolated store: %v", err)
	}
	t.Cleanup(func() {
		st.Close()
		dropSchema(t, cfg, schema)
	})
	return st
}

func dropSchema(t *testing.T, cfg config.Config, schema string) {
	t.Helper()
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		conn, err := pgx.Connect(ctx, cfg.DSN())
		if err == nil {
			_, lastErr = conn.Exec(ctx, "DROP SCHEMA IF EXISTS \""+schema+"\" CASCADE")
			_ = conn.Close(ctx)
		} else {
			lastErr = err
		}
		cancel()
		if lastErr == nil {
			return
		}
	}
	t.Errorf("drop isolated test schema %s failed after retries: %v", schema, lastErr)
}
