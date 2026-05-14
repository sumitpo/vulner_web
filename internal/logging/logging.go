// Package logging configures zerolog: human-readable colored stderr plus JSON lines to a file.
package logging

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

// L is the application-wide logger after Init.
var L zerolog.Logger

// Init sets up log sinks from environment variables.
//
// Environment:
//   - LOG_LEVEL: trace|debug|info|warn|error|fatal|panic|disabled (default info)
//   - LOG_FILE: log file path, default logs/app.log; set stdout for console-only
//   - LOG_COLOR: set to 0 to disable ANSI on stderr (file never has color)
func Init() {
	zerolog.TimeFieldFormat = time.RFC3339

	level := zerolog.InfoLevel
	if s := strings.TrimSpace(os.Getenv("LOG_LEVEL")); s != "" {
		if l, err := zerolog.ParseLevel(strings.ToLower(s)); err == nil {
			level = l
		}
	}

	logPath := strings.TrimSpace(os.Getenv("LOG_FILE"))
	if logPath == "" {
		logPath = "logs/app.log"
	}

	var writers []io.Writer

	console := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
	}
	if os.Getenv("LOG_COLOR") == "0" {
		console.NoColor = true
	}
	writers = append(writers, console)

	writeFile := logPath != "" && strings.ToLower(logPath) != "stdout" && strings.ToLower(logPath) != "-"
	if writeFile {
		if dir := filepath.Dir(logPath); dir != "." && dir != "" {
			_ = os.MkdirAll(dir, 0o755)
		}
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			consoleOut := zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339, NoColor: console.NoColor}
			L = zerolog.New(consoleOut).Level(level).With().Timestamp().Logger()
			L.Warn().Err(err).Str("path", logPath).Msg("failed to open log file, falling back to stderr only")
			zerolog.DefaultContextLogger = &L
			return
		}
		writers = append(writers, f)
	}

	multi := io.MultiWriter(writers...)
	L = zerolog.New(multi).Level(level).With().Timestamp().Logger()
	zerolog.DefaultContextLogger = &L
}
