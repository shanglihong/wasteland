package utils

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestPrettyLogHandler_HighlightsStructuredJSON(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewPrettyLogHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	logger.Warn("outbound http abnormal response",
		slog.String("direction", "outbound"),
		slog.Int("status", 499),
		slog.Any("response", HTTPResponseLog{
			Status: 499,
			Body:   json.RawMessage(`{"errcode":-2003,"errmsg":"missing bookid"}`),
		}),
	)

	out := buf.String()
	if !strings.Contains(out, ansiYellow) || !strings.Contains(out, "WARN") {
		t.Fatalf("expected yellow WARN badge, got: %q", out)
	}
	if !strings.Contains(out, `"errcode"`) || !strings.Contains(out, `-2003`) || !strings.Contains(out, `"missing bookid"`) {
		t.Fatalf("expected indented JSON response fields, got: %s", out)
	}
	if strings.Contains(out, `\"errcode\"`) {
		t.Fatalf("should not contain escaped JSON quotes: %s", out)
	}
}
