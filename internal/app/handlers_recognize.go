package app

import (
	"encoding/json"
	"net/http"

	"github.com/AudDMusic/audd-go"
	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

type recognizeResponse struct {
	Artist      string `json:"artist,omitempty"`
	Title       string `json:"title,omitempty"`
	ReleaseDate string `json:"releaseDate,omitempty"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func handleRecognize(logger *logging.Logger, client *audd.Client) http.Handler {
	logger.Debug("handleRecognize()")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			logger.Error("method not allowed", "method", r.Method)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseMultipartForm(32 << 20); err != nil {
			logger.Error("invalid multipart form")
			writeJSONError(w, http.StatusBadRequest, "invalid multipart form")
			return
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			logger.Error("missing file field")
			writeJSONError(w, http.StatusBadRequest, "missing file field")
			return
		}
		defer file.Close()

		rec, err := client.RecognizeContext(r.Context(), file, nil)
		if err != nil {
			logger.Error("recognize failed", "err", err)
			writeJSONError(w, http.StatusBadGateway, "recognition failed")
			return
		}
		if rec == nil {
			logger.Debug("no match found")
			writeJSONError(w, http.StatusNotFound, "no match")
			return
		}

		logger.Debug("recognized", "artist", rec.Artist, "title", rec.Title, "releaseDate", rec.ReleaseDate)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(recognizeResponse{
			Artist:      rec.Artist,
			Title:       rec.Title,
			ReleaseDate: rec.ReleaseDate,
		}); err != nil {
			logger.Error("encode recognize response", "err", err)
		}
	})
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: message})
}
