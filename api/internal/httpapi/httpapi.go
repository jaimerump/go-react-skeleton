// Package httpapi builds the skeleton's HTTP API: the router, base middleware,
// the /healthz health contract, and the domain routes wired to their services.
// It is shared by cmd/api (which serves it) and the -dump-openapi path (which
// emits the committed spec), so both describe the exact same operations.
//
// Per ADR 0004 the API is code-first OpenAPI via huma v2 over the standard
// library net/http mux (the humago adapter); huma derives the OpenAPI 3.1
// document from the Go types and serves it at /openapi.json (plus /docs).
// Per ADR 0001 handlers stay thin and call into internal/services.
//
// Adding a domain: give it a field on Services, a register<Domain> call in New,
// and a sibling file (e.g. greeting.go) holding that function and its types.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

// Services holds the service-layer dependencies the API's routes call into.
// Add one field per domain as the API grows; New reads them when registering
// routes. Passing a struct (rather than positional params) keeps New's
// signature stable as domains are added.
type Services struct {
	Greeting *greeting.Service
}

// Server bundles the fully-wired HTTP handler with the huma API model it was
// built from, so the OpenAPI spec can be emitted without starting the server.
type Server struct {
	Handler http.Handler
	api     huma.API
}

// New builds the API handler with its routes and middleware. Services carries
// the injected service-layer dependencies (ADR 0001).
func New(logger *slog.Logger, svc Services) *Server {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("go-react-skeleton", "0.1.0"))

	// /healthz is the operational health contract used by the compose/Tilt
	// healthcheck. It is intentionally a plain handler, kept out of the product
	// OpenAPI contract.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// One register<Domain> call per domain; each lives in its own file.
	registerGreeting(api, svc.Greeting)

	handler := recoverMiddleware(logger)(logMiddleware(logger)(mux))
	return &Server{Handler: handler, api: api}
}

// OpenAPIJSON returns the generated OpenAPI 3.1 document as indented JSON, the
// form committed to api/openapi.json (ADR 0004).
func (s *Server) OpenAPIJSON() ([]byte, error) {
	return json.MarshalIndent(s.api.OpenAPI(), "", "  ")
}

// statusRecorder captures the response status code for request logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logMiddleware logs one line per request: method, path, status, and duration.
func logMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			logger.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration", time.Since(start).String(),
			)
		})
	}
}

// recoverMiddleware turns a panic in a downstream handler into a logged 500 so
// one bad request can't take the server down.
func recoverMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered", "error", rec, "path", r.URL.Path)
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
