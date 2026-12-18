package logging

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name  string
		level LogLevel
		want  slog.Level
	}{
		{name: "debug constant", level: LevelDebug, want: slog.LevelDebug},
		{name: "lowercase debug", level: "debug", want: slog.LevelDebug},
		{name: "mixed case debug", level: "Debug", want: slog.LevelDebug},
		{name: "info constant", level: LevelInfo, want: slog.LevelInfo},
		{name: "lowercase info", level: "info", want: slog.LevelInfo},
		{name: "warn constant", level: LevelWarn, want: slog.LevelWarn},
		{name: "lowercase warn", level: "warn", want: slog.LevelWarn},
		{name: "warning alias", level: "WARNING", want: slog.LevelWarn},
		{name: "lowercase warning", level: "warning", want: slog.LevelWarn},
		{name: "error constant", level: LevelError, want: slog.LevelError},
		{name: "lowercase error", level: "error", want: slog.LevelError},
		{name: "empty defaults to info", level: "", want: slog.LevelInfo},
		{name: "unknown defaults to info", level: "verbose", want: slog.LevelInfo},
		{name: "untrimmed value defaults to info", level: " DEBUG", want: slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseLevel(tt.level); got != tt.want {
				t.Errorf("parseLevel(%q) = %v, want %v", tt.level, got, tt.want)
			}
		})
	}
}

func TestLoggerWritesEnabledRecords(t *testing.T) {
	out := captureStdout(t, func() {
		logger := New(LevelDebug)
		logger.Debug("debug-msg", "key", "debug")
		logger.Info("info-msg", "key", "info")
		logger.Warn("warn-msg", "key", "warn")
		logger.Error("error-msg", "key", "error")
	})

	wants := []string{
		"level=DEBUG msg=debug-msg key=debug",
		"level=INFO msg=info-msg key=info",
		"level=WARN msg=warn-msg key=warn",
		"level=ERROR msg=error-msg key=error",
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %q\noutput:\n%s", want, out)
		}
	}
}

func TestLoggerFiltersByLevel(t *testing.T) {
	tests := []struct {
		name         string
		level        LogLevel
		wantInOutput []string
		wantAbsent   []string
	}{
		{
			name:         "info drops debug",
			level:        LevelInfo,
			wantInOutput: []string{"msg=info-msg", "msg=warn-msg", "msg=error-msg"},
			wantAbsent:   []string{"msg=debug-msg"},
		},
		{
			name:         "warn drops debug and info",
			level:        LevelWarn,
			wantInOutput: []string{"msg=warn-msg", "msg=error-msg"},
			wantAbsent:   []string{"msg=debug-msg", "msg=info-msg"},
		},
		{
			name:         "warning alias matches warn",
			level:        "warning",
			wantInOutput: []string{"msg=warn-msg", "msg=error-msg"},
			wantAbsent:   []string{"msg=debug-msg", "msg=info-msg"},
		},
		{
			name:         "error keeps only error",
			level:        LevelError,
			wantInOutput: []string{"msg=error-msg"},
			wantAbsent:   []string{"msg=debug-msg", "msg=info-msg", "msg=warn-msg"},
		},
		{
			name:         "unknown level defaults to info",
			level:        "verbose",
			wantInOutput: []string{"msg=info-msg", "msg=warn-msg", "msg=error-msg"},
			wantAbsent:   []string{"msg=debug-msg"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := captureStdout(t, func() {
				logger := New(tt.level)
				logger.Debug("debug-msg")
				logger.Info("info-msg")
				logger.Warn("warn-msg")
				logger.Error("error-msg")
			})

			for _, want := range tt.wantInOutput {
				if !strings.Contains(out, want) {
					t.Errorf("stdout missing %q\noutput:\n%s", want, out)
				}
			}
			for _, absent := range tt.wantAbsent {
				if strings.Contains(out, absent) {
					t.Errorf("stdout unexpectedly contains %q\noutput:\n%s", absent, out)
				}
			}
		})
	}
}

func TestLoggerPassesAttributes(t *testing.T) {
	out := captureStdout(t, func() {
		logger := New(LevelInfo)
		logger.Info("Server listening on ", "addr", "127.0.0.1:8080")
	})

	if !strings.Contains(out, `msg="Server listening on "`) {
		t.Errorf("stdout missing quoted message\noutput:\n%s", out)
	}
	if !strings.Contains(out, "addr=127.0.0.1:8080") {
		t.Errorf("stdout missing attribute\noutput:\n%s", out)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	orig := os.Stdout
	os.Stdout = w
	t.Cleanup(func() {
		os.Stdout = orig
		r.Close()
	})

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("close pipe writer: %v", err)
	}
	os.Stdout = orig

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	return buf.String()
}
