package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

//go:embed sqlite_migrations/*.sql
var sqliteMigrationsFS embed.FS

// ConnectStore auto-selects PostgreSQL (postgres:// or postgresql://) or pure-Go SQLite (empty, sqlite://, or file:).
func ConnectStore(ctx context.Context, databaseURL string) (*Store, error) {
	trimmed := strings.TrimSpace(databaseURL)
	if strings.HasPrefix(trimmed, "postgres://") || strings.HasPrefix(trimmed, "postgresql://") {
		pool, err := Connect(ctx, trimmed)
		if err != nil {
			return nil, err
		}
		return NewStore(pool), nil
	}

	dsn := resolveSQLiteDSN(trimmed)
	if err := ensureSQLiteParentDir(dsn); err != nil {
		return nil, err
	}
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dsn, err)
	}
	sqldb.SetMaxOpenConns(1)

	if err := sqldb.PingContext(ctx); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	for _, pragma := range []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	} {
		if _, err := sqldb.ExecContext(ctx, pragma); err != nil {
			_ = sqldb.Close()
			return nil, fmt.Errorf("exec %s: %w", pragma, err)
		}
	}

	if err := RunSQLiteMigrations(ctx, sqldb); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("run sqlite migrations: %w", err)
	}

	return NewSQLiteStore(sqldb), nil
}

func resolveSQLiteDSN(databaseURL string) string {
	switch {
	case databaseURL == "":
		return "restockpulse.db"
	case strings.HasPrefix(databaseURL, "sqlite://"):
		path := strings.TrimPrefix(databaseURL, "sqlite://")
		if path == "" {
			return "restockpulse.db"
		}
		return path
	default:
		return databaseURL
	}
}

func ensureSQLiteParentDir(dsn string) error {
	if dsn == ":memory:" || strings.Contains(dsn, "mode=memory") {
		return nil
	}
	path := strings.TrimPrefix(dsn, "file:")
	if idx := strings.IndexByte(path, '?'); idx >= 0 {
		path = path[:idx]
	}
	if path == "" || path == ":memory:" {
		return nil
	}
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create sqlite directory %q: %w", dir, err)
	}
	return nil
}

// Connect initializes a pgxpool connection pool and runs embedded SQL migrations.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := RunMigrations(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return pool, nil
}

// RunMigrations executes all embedded Postgres SQL migration files in lexical order.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		sqlBytes, err := fs.ReadFile(migrationsFS, "migrations/"+name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("exec migration %s: %w", name, err)
		}

		if _, err := pool.Exec(ctx,
			`INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT (version) DO NOTHING`,
			name,
		); err != nil {
			return fmt.Errorf("record migration %s: %w", name, err)
		}
	}

	return nil
}

// RunSQLiteMigrations executes all embedded SQLite SQL migration files in lexical order.
func RunSQLiteMigrations(ctx context.Context, sqldb *sql.DB) error {
	entries, err := fs.ReadDir(sqliteMigrationsFS, "sqlite_migrations")
	if err != nil {
		return fmt.Errorf("read sqlite_migrations dir: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		sqlBytes, err := fs.ReadFile(sqliteMigrationsFS, "sqlite_migrations/"+name)
		if err != nil {
			return fmt.Errorf("read sqlite migration %s: %w", name, err)
		}

		if _, err := sqldb.ExecContext(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("exec sqlite migration %s: %w", name, err)
		}

		if _, err := sqldb.ExecContext(ctx,
			`INSERT INTO schema_migrations (version) VALUES ($1) ON CONFLICT (version) DO NOTHING`,
			name,
		); err != nil {
			return fmt.Errorf("record sqlite migration %s: %w", name, err)
		}
	}

	return nil
}
