// Package db opens the database (SQLite file or PostgreSQL) and applies the embedded SQL migrations.
// The SQL files are the single source of truth for the schema (no GORM AutoMigrate). They are
// written in SQLite syntax; on PostgreSQL the few type names that differ are translated.
package db

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/glebarez/sqlite" // pure-Go SQLite driver for GORM (no cgo needed on Windows)
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// IsPostgresURL reports whether target is a PostgreSQL connection URL rather than a SQLite path.
func IsPostgresURL(target string) bool {
	return strings.HasPrefix(target, "postgres://") || strings.HasPrefix(target, "postgresql://")
}

// IsPostgres reports whether gdb is connected to PostgreSQL.
func IsPostgres(gdb *gorm.DB) bool { return gdb.Dialector.Name() == "postgres" }

func gormConfig() *gorm.Config {
	return &gorm.Config{
		// ParameterizedQueries keeps user data (emails, hashes, text) out of the logs.
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			SlowThreshold: 500 * time.Millisecond, LogLevel: logger.Warn,
			IgnoreRecordNotFoundError: true, ParameterizedQueries: true,
		}),
		NowFunc: func() time.Time { return time.Now().UTC() },
	}
}

// Open connects to target: a postgres:// URL (DATABASE_URL) or a SQLite file path (DB_PATH).
// The URL contains the database password, so it is never logged.
func Open(target string) (*gorm.DB, error) {
	if IsPostgresURL(target) {
		return openPostgres(target)
	}
	if strings.Contains(target, "://") {
		// e.g. a web page address pasted into DATABASE_URL. Do not echo it: it may hold a password.
		return nil, errors.New("DATABASE_URL must start with postgresql:// (copy the connection string from your database provider)")
	}
	return openSQLite(target)
}

func openPostgres(url string) (*gorm.DB, error) {
	// Simple protocol: works through connection poolers (e.g. Neon's) that do not keep
	// prepared statements. Arguments are still sent separately from the SQL text.
	gdb, err := gorm.Open(postgres.New(postgres.Config{DSN: url, PreferSimpleProtocol: true}), gormConfig())
	if err != nil {
		return nil, errors.New("cannot connect to PostgreSQL: check DATABASE_URL") // the driver error may echo the URL
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	// Small pool: free hosted databases allow few connections.
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	return gdb, nil
}

// openSQLite connects with safe defaults: WAL journal, foreign keys on, busy timeout.
func openSQLite(path string) (*gorm.DB, error) {
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, err
		}
	}
	dsn := path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	if strings.HasPrefix(path, "file:") {
		dsn = path + "&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	gdb, err := gorm.Open(sqlite.Open(dsn), gormConfig())
	if err != nil {
		return nil, err
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	// SQLite allows one writer at a time; a single connection avoids "database is locked" errors.
	sqlDB.SetMaxOpenConns(1)
	return gdb, nil
}

// pgTypes translates the SQLite type names used in the migrations to PostgreSQL ones.
var pgTypes = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`\bDATETIME\b`), "TIMESTAMPTZ"},
	{regexp.MustCompile(`\bBLOB\b`), "BYTEA"},
}

// ForPostgres rewrites a migration written in SQLite syntax for PostgreSQL.
func ForPostgres(sql string) string {
	for _, t := range pgTypes {
		sql = t.re.ReplaceAllString(sql, t.repl)
	}
	return sql
}

// Migrate applies every migrations/*.sql file not yet recorded in schema_migrations, in name order.
// Each file runs in its own transaction, so a failed file leaves no half-made tables behind.
func Migrate(gdb *gorm.DB) error {
	pg := IsPostgres(gdb)
	create := `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at DATETIME NOT NULL)`
	if pg {
		create = ForPostgres(create)
	}
	if err := gdb.Exec(create).Error; err != nil {
		return err
	}
	files, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		version := filepath.Base(f)
		var n int64
		if err := gdb.Raw(`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		body, err := migrationsFS.ReadFile(f)
		if err != nil {
			return err
		}
		sql := string(body)
		if pg {
			sql = ForPostgres(sql)
		}
		err = gdb.Transaction(func(tx *gorm.DB) error {
			// No arguments: the drivers run the whole multi-statement file as one script.
			if err := tx.Exec(sql).Error; err != nil {
				return err
			}
			return tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, version, time.Now().UTC()).Error
		})
		if err != nil {
			return fmt.Errorf("migration %s: %w", version, err)
		}
	}
	return nil
}
