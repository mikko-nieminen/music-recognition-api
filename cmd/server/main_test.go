package main

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestAuddAPIToken(t *testing.T) {
	t.Parallel()

	t.Run("reads token", func(t *testing.T) {
		t.Parallel()

		getenv := func(key string) string {
			if key == envAuddAPIToken {
				return "secret"
			}
			return ""
		}

		token, err := auddAPIToken(getenv)
		if err != nil {
			t.Fatalf("auddAPIToken: %v", err)
		}
		if token != "secret" {
			t.Errorf("token = %q, want secret", token)
		}
	})

	t.Run("missing token", func(t *testing.T) {
		t.Parallel()

		_, err := auddAPIToken(func(string) string { return "" })
		if !errors.Is(err, errMissingAuddToken) {
			t.Fatalf("err = %v, want %v", err, errMissingAuddToken)
		}
	})
}

func TestRunReturnsConfigError(t *testing.T) {
	t.Parallel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- run(context.Background(), func(string) string { return "" }, io.Discard)
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, errMissingAuddToken) {
			t.Fatalf("err = %v, want %v", err, errMissingAuddToken)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run blocked instead of returning a config error")
	}
}
