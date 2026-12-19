package app

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

func recognizeRequest(t *testing.T, field string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if field != "" {
		part, err := writer.CreateFormFile(field, "clip.mp3")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, "audio"); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/recognize", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestHandleRecognize(t *testing.T) {
	logger := logging.New(logging.LevelError)

	t.Run("method", func(t *testing.T) {
		handler := handleRecognize(logger, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/recognize", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, expected %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if body := rec.Body.String(); !strings.Contains(body, "method not allowed") {
			t.Fatalf("body = %q, expected method not allowed", body)
		}
	})

	t.Run("invalid multipart", func(t *testing.T) {
		handler := handleRecognize(logger, nil)
		req := httptest.NewRequest(http.MethodPost, "/v1/recognize", strings.NewReader("not a form"))
		req.Header.Set("Content-Type", "text/plain")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
		}
		assertError(t, rec.Body.Bytes(), "invalid multipart form")
	})

	t.Run("missing file", func(t *testing.T) {
		handler := handleRecognize(logger, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, recognizeRequest(t, ""))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
		}
		assertError(t, rec.Body.Bytes(), "missing file field")
	})
}

func assertError(t *testing.T, body []byte, message string) {
	t.Helper()
	var got errorResponse
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decode error body: %v, body %s", err, body)
	}
	if got.Error != message {
		t.Fatalf("error = %q, expected %q", got.Error, message)
	}
}
