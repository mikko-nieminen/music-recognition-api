package app

import (
	"net/http"

	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

func NewServer(logger *logging.Logger) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, logger)
	var handler http.Handler = mux
	return handler
}
