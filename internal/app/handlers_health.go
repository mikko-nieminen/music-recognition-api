package app

import (
	"encoding/json"
	"net/http"

	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

type Response struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func handleHealth(logger *logging.Logger) http.Handler {
	logger.Debug("handleHealth()")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(Response{Status: "ok", Version: "0.2.0"})
	})
}
