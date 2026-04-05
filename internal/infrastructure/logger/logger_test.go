package logger

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/wurlinney/test-backend-wurlinney/internal/config"
)

func TestSetup_DebugLevel(t *testing.T) {
	cfg := config.LoggerConfig{Level: "debug", Format: "json"}
	log := Setup(cfg)
	if log == nil {
		t.Fatal("Setup returned nil")
	}
	if !log.Enabled(context.Background(), slog.LevelDebug) {
		t.Error("debug level should be enabled")
	}
}

func TestSetup_InfoLevel(t *testing.T) {
	cfg := config.LoggerConfig{Level: "info", Format: "json"}
	log := Setup(cfg)
	if log == nil {
		t.Fatal("Setup returned nil")
	}
	if !log.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("info level should be enabled")
	}
	if log.Enabled(context.Background(), slog.LevelDebug) {
		t.Error("debug level should not be enabled at info level")
	}
}

func TestSetup_WarnLevel(t *testing.T) {
	cfg := config.LoggerConfig{Level: "warn", Format: "text"}
	log := Setup(cfg)
	if log == nil {
		t.Fatal("Setup returned nil")
	}
	if !log.Enabled(context.Background(), slog.LevelWarn) {
		t.Error("warn level should be enabled")
	}
	if log.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("info level should not be enabled at warn level")
	}
}

func TestSetup_ErrorLevel(t *testing.T) {
	cfg := config.LoggerConfig{Level: "error", Format: "json"}
	log := Setup(cfg)
	if !log.Enabled(context.Background(), slog.LevelError) {
		t.Error("error level should be enabled")
	}
	if log.Enabled(context.Background(), slog.LevelWarn) {
		t.Error("warn level should not be enabled at error level")
	}
}

func TestSetup_DefaultLevel(t *testing.T) {
	cfg := config.LoggerConfig{Level: "unknown", Format: "json"}
	log := Setup(cfg)
	if !log.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("default level (info) should be enabled for unknown level string")
	}
}

func TestSetup_TextFormat(t *testing.T) {
	cfg := config.LoggerConfig{Level: "info", Format: "text"}
	log := Setup(cfg)
	if log == nil {
		t.Fatal("Setup returned nil for text format")
	}
}

func TestSetup_JSONFormat(t *testing.T) {
	cfg := config.LoggerConfig{Level: "info", Format: "json"}
	log := Setup(cfg)
	if log == nil {
		t.Fatal("Setup returned nil for json format")
	}
}

func TestWithAttrs(t *testing.T) {
	ctx := context.Background()

	ctx = WithAttrs(ctx, slog.String("request_id", "abc-123"))
	ctx = WithAttrs(ctx, slog.String("user_id", "user-456"))

	attrs, ok := ctx.Value(ctxKey{}).([]slog.Attr)
	if !ok {
		t.Fatal("expected attrs in context")
	}
	if len(attrs) != 2 {
		t.Fatalf("attrs len: got %d, want 2", len(attrs))
	}
	if attrs[0].Key != "request_id" || attrs[0].Value.String() != "abc-123" {
		t.Errorf("attrs[0]: got %v, want request_id=abc-123", attrs[0])
	}
	if attrs[1].Key != "user_id" || attrs[1].Value.String() != "user-456" {
		t.Errorf("attrs[1]: got %v, want user_id=user-456", attrs[1])
	}
}

func TestWithAttrs_EmptyContext(t *testing.T) {
	ctx := context.Background()
	ctx = WithAttrs(ctx, slog.String("key", "value"))

	attrs, ok := ctx.Value(ctxKey{}).([]slog.Attr)
	if !ok || len(attrs) != 1 {
		t.Fatalf("expected 1 attr, got %v", attrs)
	}
}

func TestContextHandler_Enabled(t *testing.T) {
	base := slog.NewJSONHandler(nil, &slog.HandlerOptions{Level: slog.LevelWarn})
	h := &contextHandler{inner: base}

	if h.Enabled(context.Background(), slog.LevelInfo) {
		t.Error("info should not be enabled at warn level")
	}
	if !h.Enabled(context.Background(), slog.LevelWarn) {
		t.Error("warn should be enabled at warn level")
	}
}

func TestContextHandler_WithAttrs(t *testing.T) {
	base := slog.NewJSONHandler(nil, &slog.HandlerOptions{Level: slog.LevelInfo})
	h := &contextHandler{inner: base}

	h2 := h.WithAttrs([]slog.Attr{slog.String("key", "val")})
	if _, ok := h2.(*contextHandler); !ok {
		t.Error("WithAttrs should return *contextHandler")
	}
}

func TestContextHandler_WithGroup(t *testing.T) {
	base := slog.NewJSONHandler(nil, &slog.HandlerOptions{Level: slog.LevelInfo})
	h := &contextHandler{inner: base}

	h2 := h.WithGroup("grp")
	if _, ok := h2.(*contextHandler); !ok {
		t.Error("WithGroup should return *contextHandler")
	}
}

func TestContextHandler_Handle_WithAttrsInContext(t *testing.T) {
	base := slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelInfo})
	h := &contextHandler{inner: base}

	ctx := context.Background()
	ctx = WithAttrs(ctx, slog.String("request_id", "test-123"))

	record := slog.NewRecord(time.Now(), slog.LevelInfo, "test message", 0)
	err := h.Handle(ctx, record)
	if err != nil {
		t.Errorf("Handle returned error: %v", err)
	}
}

func TestContextHandler_Handle_WithoutAttrs(t *testing.T) {
	base := slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelInfo})
	h := &contextHandler{inner: base}

	ctx := context.Background()
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "test message", 0)
	err := h.Handle(ctx, record)
	if err != nil {
		t.Errorf("Handle returned error: %v", err)
	}
}
