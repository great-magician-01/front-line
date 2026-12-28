package store_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/great-magician-01/front-line/internal/store"
	"github.com/great-magician-01/front-line/internal/testsupport"
	"github.com/great-magician-01/front-line/internal/validation"
	"github.com/great-magician-01/front-line/migrations"
)

// TestMigrationV1ToV2UpgradeWithData verifies upgrading an existing v1 schema that
// already contains payload JSONB data through 000002 (and its down/rollback path).
func TestMigrationV1ToV2UpgradeWithData(t *testing.T) {
	cfg := testsupport.RequireDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	schema := fmt.Sprintf("front_line_it_mig_%d", time.Now().UnixNano())
	conn, err := pgx.Connect(ctx, cfg.DSN())
	if err != nil {
		t.Fatalf("connect for schema setup: %v", err)
	}
	if _, err := conn.Exec(ctx, `CREATE SCHEMA "`+schema+`"`); err != nil {
		conn.Close(ctx)
		t.Fatalf("create schema: %v", err)
	}
	conn.Close(ctx)
	// Registered first so it runs last (LIFO cleanup).
	t.Cleanup(func() {
		c, err := pgx.Connect(context.Background(), cfg.DSN())
		if err != nil {
			return
		}
		defer c.Close(context.Background())
		_, _ = c.Exec(context.Background(), `DROP SCHEMA IF EXISTS "`+schema+`" CASCADE`)
	})

	pgxCfg, err := pgx.ParseConfig(cfg.DSN())
	if err != nil {
		t.Fatalf("parse pgx config: %v", err)
	}
	pgxCfg.RuntimeParams["search_path"] = schema
	sqlDB := stdlib.OpenDB(*pgxCfg)
	t.Cleanup(func() { _ = sqlDB.Close() })

	driver, err := migratepgx.WithInstance(sqlDB, &migratepgx.Config{
		MigrationsTable:       "schema_migrations",
		SchemaName:            schema,
		MultiStatementEnabled: true,
	})
	if err != nil {
		t.Fatalf("migrate driver: %v", err)
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatalf("iofs source: %v", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		t.Fatalf("migrator: %v", err)
	}
	t.Cleanup(func() { _, _ = m.Close() })

	if err := m.Migrate(1); err != nil {
		t.Fatalf("migrate to v1: %v", err)
	}

	st, err := store.Open(ctx, cfg.DSN(), schema)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(st.Close)

	// Seed v1-shaped rows including the legacy NOT NULL payload column.
	editionID := "11111111-1111-4111-8111-111111111111"
	sectionID := "22222222-2222-4222-8222-222222222222"
	itemID := "33333333-3333-4333-8333-333333333333"
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO editions (id, edition_date) VALUES ($1::uuid, '2026-12-20')`, []any{editionID}},
		{`INSERT INTO edition_versions (generation_id, edition_id, status, content_status, content_hash, payload, lead_title) VALUES ('gen-v1-legacy', $1::uuid, 'published', 'complete', 'hash-v1', '{"legacy":true}'::jsonb, '旧版简报')`, []any{editionID}},
		{`UPDATE editions SET current_version_id = 'gen-v1-legacy' WHERE id = $1::uuid`, []any{editionID}},
		{`INSERT INTO edition_sections (id, version_id, kind, status) VALUES ($1::uuid, 'gen-v1-legacy', 'ai', 'ready')`, []any{sectionID}},
		{`INSERT INTO edition_items (id, version_id, section_id, client_item_key, title) VALUES ($1::uuid, 'gen-v1-legacy', $2::uuid, 'item-1', '保留的历史事件')`, []any{itemID, sectionID}},
	} {
		if _, err := sqlDB.ExecContext(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("seed v1 row: %v", err)
		}
	}

	// Upgrade v1 -> v2 (000002 up).
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("upgrade to v2: %v", err)
	}
	ver, dirty, err := m.Version()
	if err != nil || ver != 2 || dirty {
		t.Fatalf("expected clean version 2, got v=%d dirty=%v err=%v", ver, dirty, err)
	}

	var payloadCols int
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT count(*) FROM information_schema.columns WHERE table_schema = $1 AND table_name = 'edition_versions' AND column_name = 'payload'`,
		schema).Scan(&payloadCols); err != nil || payloadCols != 0 {
		t.Fatalf("payload column should be dropped: count=%d err=%v", payloadCols, err)
	}
	var delType string
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT confdeltype FROM pg_constraint WHERE conname = 'follow_up_runs_result_ref_fkey' AND connamespace = $1::regnamespace`,
		schema).Scan(&delType); err != nil || delType != "a" {
		t.Fatalf("result FK should be NO ACTION ('a'), got %q err=%v", delType, err)
	}

	edition, err := st.GetPublishedEdition(ctx, "2026-12-20")
	if err != nil || edition.GenerationID != "gen-v1-legacy" || len(edition.Sections) != 1 || edition.Sections[0].Items[0].Title != "保留的历史事件" {
		t.Fatalf("legacy published data lost after migration: %+v err=%v", edition, err)
	}

	// Exercise 000002 down one step and re-apply up one step.
	if err := m.Steps(-1); err != nil {
		t.Fatalf("rollback one step to v1: %v", err)
	}
	payloadCols = 0
	if err := sqlDB.QueryRowContext(ctx,
		`SELECT count(*) FROM information_schema.columns WHERE table_schema = $1 AND table_name = 'edition_versions' AND column_name = 'payload'`,
		schema).Scan(&payloadCols); err != nil || payloadCols != 1 {
		t.Fatalf("down migration should restore payload column: count=%d err=%v", payloadCols, err)
	}
	if err := m.Steps(1); err != nil {
		t.Fatalf("re-apply 000002 up: %v", err)
	}

	// Store layer works on upgraded schema.
	p, vp := validation.NormalizeUpload(basePayload("2026-12-21", "gen-after-mig"))
	if vp != nil {
		t.Fatalf("normalize upload: %v", vp)
	}
	if _, err := st.UploadEdition(ctx, p); err != nil {
		t.Fatalf("upload after migration: %v", err)
	}
	if _, _, err := st.ListPublishedEditions(ctx, 10, 0); err != nil {
		t.Fatalf("list after migration: %v", err)
	}
}
