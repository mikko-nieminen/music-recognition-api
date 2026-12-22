package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

func TestAddRoutes(t *testing.T) {
	logger := logging.New(logging.LevelError)
	handler := NewServer(logger, nil)

	tests := []struct {
		name     string
		method   string
		path     string
		expected int
	}{
		{name: "health", method: http.MethodGet, path: "/health", expected: http.StatusOK},
		{name: "swagger ui", method: http.MethodGet, path: "/docs/", expected: http.StatusOK},
		{name: "swagger ui", method: http.MethodGet, path: "/docs/missing", expected: http.StatusNotFound},
		{name: "open api spec", method: http.MethodGet, path: "/openapi.json", expected: http.StatusOK},
		{name: "unknown", method: http.MethodGet, path: "/missing", expected: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.expected {
				t.Fatalf("status = %d, expected %d", rec.Code, tt.expected)
			}
			if tt.path == "/openapi.json" {
				var spec map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
					t.Fatalf("decode OpenAPI document: %v", err)
				}
			}
			if tt.path == "/docs/" && rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
				t.Fatalf("content type = %q, expected HTML", rec.Header().Get("Content-Type"))
			}
		})
	}
}
