package app

import (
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
		})
	}
}
