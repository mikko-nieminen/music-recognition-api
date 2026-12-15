package app

import (
	"net/http"

	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

func addRoutes(mux *http.ServeMux, logger *logging.Logger) {
	logger.Debug("addRoutes()")

	mux.Handle("/health", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	mux.Handle("/", http.NotFoundHandler())
}
