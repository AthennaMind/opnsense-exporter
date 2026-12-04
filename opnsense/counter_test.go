package opnsense

import (
	"context"
	"log/slog"
	"math"
	"strings"
	"sync"
	"testing"
)

type logRecord struct {
	level slog.Level
	msg   string
	attrs map[string]string
}

// logRecorder is a slog.Handler that keeps every record, so tests can
// check what a client logged.
type logRecorder struct {
	mu      sync.Mutex
	records []logRecord
}

func (r *logRecorder) Enabled(context.Context, slog.Level) bool { return true }

func (r *logRecorder) Handle(_ context.Context, rec slog.Record) error {
	attrs := map[string]string{}
	rec.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value.String()
		return true
	})
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, logRecord{level: rec.Level, msg: rec.Message, attrs: attrs})
	return nil
}

func (r *logRecorder) WithAttrs([]slog.Attr) slog.Handler { return r }
func (r *logRecorder) WithGroup(string) slog.Handler      { return r }

// at returns the records logged at level.
func (r *logRecorder) at(level slog.Level) []logRecord {
	return r.with(level, "")
}

// with returns the records logged at level with message msg. An empty
// msg matches every message.
func (r *logRecorder) with(level slog.Level, msg string) []logRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []logRecord
	for _, rec := range r.records {
		if rec.level == level && (msg == "" || rec.msg == msg) {
			out = append(out, rec)
		}
	}
	return out
}

func TestClientCounter(t *testing.T) {
	long := strings.Repeat("x", 200)
	tests := []struct {
		name      string
		in        flexUint64
		want      Counter
		warnValue string
		debug     bool
	}{
		{name: "zero", in: flexUint64{}, want: Counter{OK: true}},
		{name: "value", in: flexUint64{value: 2972631254}, want: Counter{Value: 2972631254, OK: true}},
		{name: "largest real count", in: flexUint64{value: 1<<63 - 1}, want: Counter{Value: 1<<63 - 1, OK: true}},
		{name: "underflow bound", in: flexUint64{value: 1 << 63}, debug: true},
		{name: "underflowed", in: flexUint64{value: 18446744073679894528}, debug: true},
		{name: "saturated", in: flexUint64{value: math.MaxUint64}, debug: true},
		{name: "malformed", in: flexUint64{invalid: true, raw: "N/A"}, warnValue: "N/A"},
		{name: "long malformed value is cut", in: flexUint64{invalid: true, raw: long}, warnValue: long[:64] + "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &logRecorder{}
			c := &Client{log: slog.New(rec)}
			got := c.counter("api/test", "a.b", tt.in)
			if got != tt.want {
				t.Errorf("counter = %+v, want %+v", got, tt.want)
			}

			warns := rec.at(slog.LevelWarn)
			if tt.warnValue == "" && len(warns) != 0 {
				t.Errorf("unexpected warnings: %+v", warns)
			}
			if tt.warnValue != "" {
				if len(warns) != 1 {
					t.Fatalf("got %d warnings, want 1", len(warns))
				}
				w := warns[0].attrs
				if w["endpoint"] != "api/test" || w["field"] != "a.b" || w["value"] != tt.warnValue {
					t.Errorf("warning attrs = %v", w)
				}
			}
			if debugs := rec.at(slog.LevelDebug); (len(debugs) == 1) != tt.debug {
				t.Errorf("got %d debug records, want debug %v", len(debugs), tt.debug)
			}
		})
	}
}
