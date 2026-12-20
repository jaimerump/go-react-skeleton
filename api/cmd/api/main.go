// Command api is the HTTP API entrypoint. It serves the /healthz health
// contract used by the local-dev stack, the example greeting route, and the
// code-first OpenAPI spec (ADR 0004) at /openapi.json plus docs at /docs.
//
// Run with -dump-openapi to print the generated OpenAPI document to stdout and
// exit without starting the server; scripts/gen-openapi.sh uses this to refresh
// the committed api/openapi.json.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jaimerump/go-react-skeleton/api/internal/config"
	"github.com/jaimerump/go-react-skeleton/api/internal/httpapi"
	"github.com/jaimerump/go-react-skeleton/api/internal/logging"
	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

func main() {
	dumpOpenAPI := flag.Bool("dump-openapi", false, "print the OpenAPI spec to stdout and exit")
	flag.Parse()

	cfg := config.Load()
	logger := logging.New(cfg.LogLevel)

	srv := httpapi.New(logger, httpapi.Services{
		Greeting: greeting.NewService(logger),
	})

	if *dumpOpenAPI {
		spec, err := srv.OpenAPIJSON()
		if err != nil {
			logger.Error("dump openapi", "error", err)
			os.Exit(1)
		}
		fmt.Println(string(spec))
		return
	}

	addr := ":" + getenv("API_PORT", "8000")
	httpServer := &http.Server{Addr: addr, Handler: srv.Handler}

	// Shut the server down cleanly on SIGINT/SIGTERM so container stops are fast.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("api listening", "addr", addr, "app", cfg.AppName)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("api shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("api shutdown failed", "error", err)
		os.Exit(1)
	}
}

// getenv returns the value of key, or fallback if it is unset or empty.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
