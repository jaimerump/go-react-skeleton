// Command migrate applies pending goose migrations from api/migrations/ against
// DATABASE_URL, then exits. It is the one-shot "migrations" step in the
// local-dev stack. Using goose as a library (rather than its CLI) keeps the
// dependency surface to the pgx driver the module already uses.
//
// New migration files are scaffolded with scripts/new_migration.sh.
package main

import (
	"database/sql"
	"os"

	"github.com/jaimerump/go-react-skeleton/api/internal/config"
	"github.com/jaimerump/go-react-skeleton/api/internal/logging"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg.LogLevel)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Error("migrate requires DATABASE_URL")
		os.Exit(1)
	}

	dir := getenv("MIGRATIONS_DIR", "migrations")

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Error("migrate: open db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		logger.Error("migrate: set dialect", "error", err)
		os.Exit(1)
	}

	if err := goose.Up(db, dir); err != nil {
		logger.Error("migrate: up", "error", err)
		os.Exit(1)
	}

	logger.Info("migrations applied")
}

// getenv returns the value of key, or fallback if it is unset or empty.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
