package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/great-magician-01/front-line/internal/store/sqlc"
	"github.com/great-magician-01/front-line/migrations"
)

var schemaPattern = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]{0,62}$")

type Store struct {
	pool   *pgxpool.Pool
	schema string
	q      *sqlcgen.Queries
}

func Open(ctx context.Context, dsn, schema string) (*Store, error) {
	if !schemaPattern.MatchString(schema) {
		return nil, errors.New("invalid database schema identifier")
	}
	baseCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}
	adminConn, err := pgx.ConnectConfig(ctx, baseCfg)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}
	_, err = adminConn.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS \""+schema+"\"")
	if closeErr := adminConn.Close(ctx); err == nil && closeErr != nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("ensure database schema: %w", err)
	}

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse pool config: %w", err)
	}
	poolCfg.MaxConns = 12
	poolCfg.MinConns = 1
	poolCfg.HealthCheckPeriod = time.Minute
	poolCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET search_path TO \""+schema+"\"")
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{pool: pool, schema: schema, q: sqlcgen.New(pool)}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) Migrate(ctx context.Context) error {
	sqlDB := stdlib.OpenDBFromPool(s.pool)
	driver, err := migratepgx.WithInstance(sqlDB, &migratepgx.Config{
		MigrationsTable:       "schema_migrations",
		SchemaName:            s.schema,
		MultiStatementEnabled: true,
	})
	if err != nil {
		return fmt.Errorf("create migration driver: %w", err)
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("create migration source: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer func() {
		_, _ = m.Close()
	}()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

func (s *Store) withTx(ctx context.Context, fn func(pgx.Tx, *sqlcgen.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx, sqlcgen.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func advisoryLock(ctx context.Context, tx pgx.Tx, key string) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", key)
	return err
}

// EnsureAdmin atomically creates the fixed admin account when it is absent.
// It never changes an existing password or revokes sessions.
func (s *Store) EnsureAdmin(ctx context.Context, passwordHash string) (bool, error) {
	return s.ensureAdmin(ctx, passwordHash, nil)
}

// EnsureAdminAndNotify calls notify before commit only when this transaction inserted admin.
// If notify fails, the insert rolls back so another startup can retry initialization.
func (s *Store) EnsureAdminAndNotify(ctx context.Context, passwordHash string, notify func() error) (bool, error) {
	return s.ensureAdmin(ctx, passwordHash, notify)
}

func (s *Store) ensureAdmin(ctx context.Context, passwordHash string, notify func() error) (bool, error) {
	created := false
	err := s.withTx(ctx, func(_ pgx.Tx, q *sqlcgen.Queries) error {
		n, err := q.CreateUserIfMissing(ctx, sqlcgen.CreateUserIfMissingParams{
			ID:           newUUID(),
			Username:     AdminUsername,
			PasswordHash: passwordHash,
		})
		if err != nil {
			return err
		}
		created = n == 1
		if created && notify != nil {
			return notify()
		}
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("initialize admin user: %w", err)
	}
	return created, nil
}

func normalizeErrorSummary(v, fallback string) string {
	v = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, v)), " ")
	if v == "" {
		v = fallback
	}
	r := []rune(v)
	if len(r) > 600 {
		v = string(r[:600])
	}
	return v
}
