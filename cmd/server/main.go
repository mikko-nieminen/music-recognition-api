package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/AudDMusic/audd-go"

	"github.com/mikko-nieminen/music-recognition-api/internal/app"
	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

const envAuddAPIToken = "AUDD_API_TOKEN"

var errMissingAuddToken = errors.New("env. variable AUDD_API_TOKEN is required")

func main() {
	ctx := context.Background()
	if err := run(ctx, os.Getenv, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	token, err := auddAPIToken(getenv)
	if err != nil {
		return err
	}

	// Check token is valid
	auddClient, err := audd.NewClientStrict(token)
	if err != nil {
		return err
	}
	defer auddClient.Close()

	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	logger := logging.New(logging.LevelDebug)

	srv := app.NewServer(logger, auddClient)

	httpServer := &http.Server{
		Addr:    net.JoinHostPort("0.0.0.0", "8080"),
		Handler: srv,
	}

	go func() {
		logger.Info("Server listening on ", "addr", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(stderr, "error listening and serving: %s\n", err)
		}
	}()
	var wg sync.WaitGroup
	wg.Go(func() {
		<-ctx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(stderr, "error shutting down http server: %s\n", err)
		}
	})
	wg.Wait()

	return nil
}

func auddAPIToken(getenv func(string) string) (string, error) {
	token := getenv(envAuddAPIToken)
	if token == "" {
		return "", errMissingAuddToken
	}
	return token, nil
}
