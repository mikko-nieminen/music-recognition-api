//package main
//
//import (
//	"fmt"
//	"log"
//
//	audd "github.com/AudDMusic/audd-go"
//)
//
//func main() {
//	client := audd.NewClient("test")
//	defer client.Close()
//
//	result, err := client.Recognize("./Schiller.mp3", nil)
//
//	if err != nil {
//		log.Fatal(err)
//	}
//	if result == nil {
//		fmt.Println("no match")
//		return
//	}
//	fmt.Printf("%s — %s (%s)\n", result.Artist, result.Title, result.ReleaseDate)
//}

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

	"github.com/mikko-nieminen/music-recognition-api/internal/app"
	"github.com/mikko-nieminen/music-recognition-api/internal/logging"
)

func main() {
	ctx := context.Background()
	if err := run(ctx, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, stderr io.Writer) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	logger := logging.New()

	srv := app.NewServer(logger)

	httpServer := &http.Server{
		Addr:    net.JoinHostPort("0.0.0.0", "8080"),
		Handler: srv,
	}

	go func() {
		logger.Info("listening on %s\n", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(stderr, "error listening and serving: %s\n", err)
		}
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		// make a new context for the Shutdown
		shutdownCtx := context.Background()
		shutdownCtx, cancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(stderr, "error shutting down http server: %s\n", err)
		}
	}()
	wg.Wait()

	return nil
}
