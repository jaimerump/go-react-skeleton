// Command seed is the one-shot seeding step that runs after migrations and
// before the api/worker in the local-dev stack. In this skeleton it inserts a
// single illustrative row idempotently; real features add their own seed data
// here following the same ON CONFLICT DO NOTHING pattern.
package main

import (
	"context"
	"database/sql"
	"os"
	"time"

	"github.com/jaimerump/go-react-skeleton/api/internal/config"
	"github.com/jaimerump/go-react-skeleton/api/internal/logging"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := config.Load()
	logger := logging.New(cfg.LogLevel)

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		logger.Error("seed requires DATABASE_URL")
		os.Exit(1)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Error("seed: open db", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const stmt = `INSERT INTO example (id, label) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`
	if _, err := db.ExecContext(ctx, stmt, "seed-example", "Hello from the seed step"); err != nil {
		logger.Error("seed: insert example", "error", err)
		os.Exit(1)
	}

	logger.Info("seeding complete")
}
