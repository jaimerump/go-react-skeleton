package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jaimerump/go-react-skeleton/api/internal/services/greeting"
)

// newTestServer builds a Server with a logger that discards output.
func newTestServer() *Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(logger, Services{Greeting: greeting.NewService(logger)})
}

func TestRoutes(t *testing.T) {
	ts := httptest.NewServer(newTestServer().Handler)
	defer ts.Close()

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{name: "healthz", path: "/healthz", wantStatus: http.StatusOK},
		{name: "greeting", path: "/greeting/Ada", wantStatus: http.StatusOK},
		{name: "greeting whitespace is rejected", path: "/greeting/%20", wantStatus: http.StatusBadRequest},
		{name: "openapi spec is served", path: "/openapi.json", wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := http.Get(ts.URL + tt.path)
			if err != nil {
				t.Fatalf("GET %s: %v", tt.path, err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("GET %s: got status %d, want %d", tt.path, resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestHealthzBody(t *testing.T) {
	ts := httptest.NewServer(newTestServer().Handler)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("healthz status: got %q, want %q", body["status"], "ok")
	}
}

func TestGreetingBody(t *testing.T) {
	ts := httptest.NewServer(newTestServer().Handler)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/greeting/Ada")
	if err != nil {
		t.Fatalf("GET /greeting/Ada: %v", err)
	}
	defer resp.Body.Close()

	var body struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Message != "Hello, Ada!" {
		t.Errorf("greeting message: got %q, want %q", body.Message, "Hello, Ada!")
	}
}
