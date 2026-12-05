package observability

import (
	"log/slog"
	"os"
)

// Setup makes every log line a JSON object (a "structured log").
func Setup() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))
}
