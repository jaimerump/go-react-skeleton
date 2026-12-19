// Package httpapi builds the skeleton's HTTP API: the router, base middleware,
// the /healthz health contract, and the example route wired to a service. It is
// shared by cmd/api (which serves it) and the -dump-openapi path (which emits
// the committed spec), so both describe the exact same operations.
//
// Per ADR 0004 the API is code-first OpenAPI via huma v2 over the standard
// library net/http mux (the humago adapter); huma derives the OpenAPI 3.1
// document from the Go types and serves it at /openapi.json (plus /docs).
// Per ADR 0001 handlers stay thin and call into internal/services.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

// Server bundles the fully-wired HTTP handler with the huma API model it was
// built from, so the OpenAPI spec can be emitted without starting the server.
type Server struct {
	Handler http.Handler
	api     huma.API
}

// New builds the API handler with its routes and middleware. The greeting
// service is injected per ADR 0001; add further services as parameters as the
// surface grows.
func New(logger *slog.Logger, greeter *greeting.Service) *Server {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("go-react-skeleton", "0.1.0"))

	// /healthz is the operational health contract used by the compose/Tilt
	// healthcheck. It is intentionally a plain handler, kept out of the product
	// OpenAPI contract.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	registerGreeting(api, greeter)

	handler := recoverMiddleware(logger)(logMiddleware(logger)(mux))
	return &Server{Handler: handler, api: api}
}

// OpenAPIJSON returns the generated OpenAPI 3.1 document as indented JSON, the
// form committed to api/openapi.json (ADR 0004).
func (s *Server) OpenAPIJSON() ([]byte, error) {
	return json.MarshalIndent(s.api.OpenAPI(), "", "  ")
}

// greetingOutput is the response body for the example route.
type greetingOutput struct {
	Body struct {
		Message string `json:"message" example:"Hello, Ada!" doc:"The greeting"`
	}
}

// registerGreeting wires the example operation to the greeting service. It
// demonstrates mapping the service's sentinel error to an HTTP status (ADR
// 0001): ErrEmptyName becomes a 400.
func registerGreeting(api huma.API, greeter *greeting.Service) {
	huma.Register(api, huma.Operation{
		OperationID: "get-greeting",
		Method:      http.MethodGet,
		Path:        "/greeting/{name}",
		Summary:     "Get a greeting",
		Description: "Return a greeting for the given name. The example route of the skeleton.",
		Tags:        []string{"Greetings"},
	}, func(_ context.Context, input *struct {
		Name string `path:"name" doc:"Name to greet"`
	}) (*greetingOutput, error) {
		msg, err := greeter.Greet(input.Name)
		if err != nil {
			if errors.Is(err, greeting.ErrEmptyName) {
				return nil, huma.Error400BadRequest("name must not be empty")
			}
			return nil, err
		}
		resp := &greetingOutput{}
		resp.Body.Message = msg
		return resp, nil
	})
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
