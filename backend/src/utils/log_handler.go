package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
)

const (
	ansiReset   = "\x1b[0m"
	ansiBold    = "\x1b[1m"
	ansiDim     = "\x1b[90m"
	ansiRed     = "\x1b[31m"
	ansiGreen   = "\x1b[32m"
	ansiYellow  = "\x1b[33m"
	ansiBlue    = "\x1b[34m"
	ansiMagenta = "\x1b[35m"
	ansiCyan    = "\x1b[36m"
)

type prettyLogHandler struct {
	w      io.Writer
	mu     *sync.Mutex
	level  slog.Leveler
	attrs  []slog.Attr
	groups []string
}

// NewPrettyLogHandler 创建面向本地开发终端的彩色高亮 slog.Handler（零外部依赖、并发安全）：
// 普通标量紧凑展示在首行，结构体/嵌套 JSON 属性自动按 2 空格缩进展开并做语法高亮。
func NewPrettyLogHandler(w io.Writer, opts *slog.HandlerOptions) slog.Handler {
	var level slog.Leveler = slog.LevelInfo
	if opts != nil && opts.Level != nil {
		level = opts.Level
	}
	return &prettyLogHandler{
		w:     w,
		mu:    &sync.Mutex{},
		level: level,
	}
}

func (h *prettyLogHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *prettyLogHandler) Handle(_ context.Context, r slog.Record) error {
	var buf bytes.Buffer

	ts := r.Time
	if !ts.IsZero() {
		buf.WriteString(ansiDim)
		buf.WriteString(ts.Format("15:04:05.000"))
		buf.WriteString(ansiReset)
		buf.WriteByte(' ')
	}

	buf.WriteString(formatLevelBadge(r.Level))
	buf.WriteByte(' ')
	buf.WriteString(ansiBold)
	buf.WriteString(r.Message)
	buf.WriteString(ansiReset)

	type blockAttr struct {
		key       string
		rawJSON   []byte
		multiline string
	}
	var blockAttrs []blockAttr
	prefix := strings.Join(h.groups, ".")
	writeAttr := func(a slog.Attr) {
		a.Value = a.Value.Resolve()
		if a.Equal(slog.Attr{}) {
			return
		}
		key := a.Key
		if prefix != "" {
			key = prefix + "." + key
		}
		if rawJSON, ok := marshalStructuredAttr(a.Value); ok {
			blockAttrs = append(blockAttrs, blockAttr{key: key, rawJSON: rawJSON})
			return
		}
		if isMultilineStringAttr(a.Value) {
			blockAttrs = append(blockAttrs, blockAttr{key: key, multiline: a.Value.String()})
			return
		}
		buf.WriteByte(' ')
		buf.WriteString(ansiCyan)
		buf.WriteString(key)
		buf.WriteString(ansiReset)
		buf.WriteString(ansiDim)
		buf.WriteByte('=')
		buf.WriteString(ansiReset)
		buf.WriteString(formatScalarValue(a.Value))
	}

	for _, a := range h.attrs {
		writeAttr(a)
	}
	r.Attrs(func(a slog.Attr) bool {
		writeAttr(a)
		return true
	})
	buf.WriteByte('\n')

	for _, a := range blockAttrs {
		buf.WriteString("  ")
		buf.WriteString(ansiCyan)
		buf.WriteString(a.key)
		buf.WriteString(ansiReset)
		buf.WriteString(ansiDim)
		buf.WriteString(": ")
		buf.WriteString(ansiReset)
		if a.multiline != "" {
			buf.WriteByte('\n')
			for line := range strings.SplitSeq(a.multiline, "\n") {
				buf.WriteString("    ")
				buf.WriteString(ansiDim)
				buf.WriteString(line)
				buf.WriteString(ansiReset)
				buf.WriteByte('\n')
			}
			continue
		}
		writeColorizedJSONBytes(&buf, a.rawJSON, 1)
		buf.WriteByte('\n')
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := h.w.Write(buf.Bytes())
	return err
}

func (h *prettyLogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.attrs = append(slices.Clone(h.attrs), attrs...)
	return &next
}

func (h *prettyLogHandler) WithGroup(name string) slog.Handler {
	if strings.TrimSpace(name) == "" {
		return h
	}
	next := *h
	next.groups = append(slices.Clone(h.groups), name)
	return &next
}

func formatLevelBadge(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return ansiRed + ansiBold + "ERROR" + ansiReset
	case level >= slog.LevelWarn:
		return ansiYellow + ansiBold + "WARN " + ansiReset
	case level >= slog.LevelInfo:
		return ansiGreen + "INFO " + ansiReset
	default:
		return ansiDim + "DEBUG" + ansiReset
	}
}

func isMultilineStringAttr(v slog.Value) bool {
	return v.Kind() == slog.KindString && strings.Contains(v.String(), "\n")
}

func marshalStructuredAttr(v slog.Value) ([]byte, bool) {
	if v.Kind() != slog.KindAny {
		return nil, false
	}
	raw := v.Any()
	if raw == nil {
		return nil, false
	}
	if _, ok := raw.(error); ok {
		return nil, false
	}
	data, err := json.Marshal(raw)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	if data[0] != '{' && data[0] != '[' {
		return nil, false
	}
	return data, true
}

func formatScalarValue(v slog.Value) string {
	switch v.Kind() {
	case slog.KindInt64, slog.KindUint64, slog.KindFloat64, slog.KindBool, slog.KindDuration:
		return ansiMagenta + v.String() + ansiReset
	default:
		return ansiGreen + v.String() + ansiReset
	}
}

func writeColorizedJSONBytes(buf *bytes.Buffer, raw []byte, indentLevel int) {
	var generic any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		buf.Write(raw)
		return
	}
	renderJSONValue(buf, generic, indentLevel)
}

func renderJSONValue(buf *bytes.Buffer, v any, indent int) {
	switch val := v.(type) {
	case map[string]any:
		if len(val) == 0 {
			buf.WriteString("{}")
			return
		}
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		slices.Sort(keys)

		buf.WriteString("{\n")
		for i, k := range keys {
			writeIndent(buf, indent+1)
			buf.WriteString(ansiBlue)
			keyBytes, _ := json.Marshal(k)
			buf.Write(keyBytes)
			buf.WriteString(ansiReset)
			buf.WriteString(": ")
			renderJSONValue(buf, val[k], indent+1)
			if i < len(keys)-1 {
				buf.WriteByte(',')
			}
			buf.WriteByte('\n')
		}
		writeIndent(buf, indent)
		buf.WriteByte('}')
	case []any:
		if len(val) == 0 {
			buf.WriteString("[]")
			return
		}
		buf.WriteString("[\n")
		for i, item := range val {
			writeIndent(buf, indent+1)
			renderJSONValue(buf, item, indent+1)
			if i < len(val)-1 {
				buf.WriteByte(',')
			}
			buf.WriteByte('\n')
		}
		writeIndent(buf, indent)
		buf.WriteByte(']')
	case string:
		buf.WriteString(ansiGreen)
		strBytes, _ := json.Marshal(val)
		buf.Write(strBytes)
		buf.WriteString(ansiReset)
	case json.Number, bool:
		buf.WriteString(ansiMagenta)
		fmt.Fprintf(buf, "%v", val)
		buf.WriteString(ansiReset)
	case nil:
		buf.WriteString(ansiDim)
		buf.WriteString("null")
		buf.WriteString(ansiReset)
	default:
		fmt.Fprintf(buf, "%v", val)
	}
}

func writeIndent(buf *bytes.Buffer, level int) {
	for range level {
		buf.WriteString("  ")
	}
}
