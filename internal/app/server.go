package app

import (
	"net/http"

	"github.com/AudDMusic/audd-go"
	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

func NewServer(logger *logging.Logger, audd *audd.Client) http.Handler {
	logger.Debug("NewServer()")

	mux := http.NewServeMux()
	addRoutes(mux, logger, audd)
	var handler http.Handler = mux
	return handler
}
