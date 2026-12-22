package app

import (
	"net/http"

	"github.com/AudDMusic/audd-go"
	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

func addRoutes(mux *http.ServeMux, logger *logging.Logger, audd *audd.Client) {
	logger.Debug("addRoutes()")

	mux.Handle("/", http.NotFoundHandler())
	mux.Handle("/health", handleHealth(logger))

	mux.Handle("/v1/recognize", handleRecognize(logger, audd))
	mux.Handle("/openapi.json", handleOpenAPI())
	mux.Handle("/docs/", handleSwaggerUI())
}
