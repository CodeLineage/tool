package ulog

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// observe replaces the global logger with an observer for the duration of the test.
func observe(t *testing.T, level zapcore.Level) *observer.ObservedLogs {
	t.Helper()
	core, logs := observer.New(level)
	SetLogger(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { SetProductionMode() })
	return logs
}

func assertCaller(t *testing.T, e observer.LoggedEntry) {
	t.Helper()
	if !e.Caller.Defined {
		t.Fatalf("caller not defined")
	}
	if got := filepath.Base(e.Caller.File); got != "ulog_test.go" {
		t.Fatalf("caller should be the test file, got %s:%d", got, e.Caller.Line)
	}
}

func TestModes(t *testing.T) {
	Info("production")
	SetDevelopmentMode()
	Info("development")
	SetProductionMode()
	Info("production again")
}

func TestPackageFunctions(t *testing.T) {
	logs := observe(t, zapcore.DebugLevel)

	Debug("a", 1)
	Infof("b %d", 2)
	Warnw("c", "k", "v")
	Errorv("d", String("k", "v"), Err(nil))

	entries := logs.All()
	want := []string{"a1", "b 2", "c", "d"}
	if len(entries) != len(want) {
		t.Fatalf("expected %d entries, got %d", len(want), len(entries))
	}
	for i, e := range entries {
		if e.Message != want[i] {
			t.Fatalf("entry %d: want %q, got %q", i, want[i], e.Message)
		}
		assertCaller(t, e)
	}
	if entries[2].ContextMap()["k"] != "v" || entries[3].ContextMap()["k"] != "v" {
		t.Fatalf("missing fields")
	}
}

func TestExposedLoggerCaller(t *testing.T) {
	logs := observe(t, zapcore.InfoLevel)

	GetLogger().Info("logger")
	GetSugaredLogger().Info("sugared")
	With(String("k", "v")).Info("with")
	CloneWithCallerSkip(0).Info("clone")

	for _, e := range logs.All() {
		assertCaller(t, e)
	}
}

func TestLevel(t *testing.T) {
	t.Cleanup(func() { SetLevel(0) })
	SetLevel(-1)
	if GetLevel() != -1 {
		t.Fatalf("expected level -1, got %d", GetLevel())
	}
	if !GetLogger().Core().Enabled(zapcore.DebugLevel) {
		t.Fatalf("debug should be enabled")
	}
	SetLevel(0)
	if GetLogger().Core().Enabled(zapcore.DebugLevel) {
		t.Fatalf("debug should be disabled")
	}
}

func TestContextLogger(t *testing.T) {
	logs := observe(t, zapcore.InfoLevel)

	ctx := WithContext(context.Background(), String("trace_id", "t-1"))
	ctx = WithContext(ctx, Int64("uid", 42))

	InfoCtx(ctx, "ctx")
	InfoCtxf(ctx, "ctx %d", 1)
	InfoCtxw(ctx, "ctxw", "k", "v")
	InfoCtxv(ctx, "ctxv", String("k", "v"))
	ContextLogger(ctx).Info("direct")
	ContextSugaredLogger(ctx).Info("direct sugared")

	entries := logs.All()
	if len(entries) != 6 {
		t.Fatalf("expected 6 entries, got %d", len(entries))
	}
	for _, e := range entries {
		m := e.ContextMap()
		if m["trace_id"] != "t-1" || m["uid"] != int64(42) {
			t.Fatalf("%q: missing context fields: %v", e.Message, m)
		}
		assertCaller(t, e)
	}
}

func TestContextFieldsCopy(t *testing.T) {
	ctx := WithContext(context.Background(), String("trace_id", "t-1"))
	ctx = WithContext(ctx, Int64("uid", 42))

	fields := ContextFields(ctx)
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(fields))
	}
	fields[0] = String("trace_id", "mutated")
	if got := ContextFields(ctx)[0].String; got != "t-1" {
		t.Fatalf("stored field changed: %s", got)
	}

	// Sibling contexts derived from the same parent must not share fields.
	parent := WithContext(context.Background(), String("a", "1"))
	c1 := WithContext(parent, String("b", "1"))
	c2 := WithContext(parent, String("c", "1"))
	if ContextFields(c1)[1].Key != "b" || ContextFields(c2)[1].Key != "c" {
		t.Fatalf("sibling contexts share fields")
	}
}

func TestWithLogger(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	ctx := WithContext(context.Background(), String("trace_id", "t-2"))
	ctx = WithLogger(ctx, zap.New(core, zap.AddCaller()))

	InfoCtxv(ctx, "injected", Int64("uid", 7))

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	m := entries[0].ContextMap()
	if m["trace_id"] != "t-2" || m["uid"] != int64(7) {
		t.Fatalf("missing fields: %v", m)
	}
	assertCaller(t, entries[0])
}

func TestContextFollowsGlobalLogger(t *testing.T) {
	ctx := WithContext(context.Background(), String("trace_id", "t-3"))
	logs := observe(t, zapcore.InfoLevel)

	InfoCtx(ctx, "after replace")

	entries := logs.All()
	if len(entries) != 1 || entries[0].ContextMap()["trace_id"] != "t-3" {
		t.Fatalf("ctx logs should go to the current global logger")
	}
	assertCaller(t, entries[0])
}

func TestNilContext(t *testing.T) {
	logs := observe(t, zapcore.DebugLevel)
	var ctx context.Context
	InfoCtx(ctx, "nil ctx")
	DebugCtxv(ctx, "nil ctx")
	if len(logs.All()) != 2 {
		t.Fatalf("expected 2 entries")
	}
	if WithContext(ctx) == nil || WithLogger(ctx, nil) == nil {
		t.Fatalf("nil ctx should be replaced by Background")
	}
}

func TestTraceIDFromCtx(t *testing.T) {
	tests := []struct {
		val  any
		want string
	}{
		{"trace-123", "trace-123"},
		{"", ""},
		{123, ""},
	}
	for _, tt := range tests {
		ctx := context.WithValue(context.Background(), TraceID, tt.val)
		if got := TraceIDFromCtx(ctx); got != tt.want {
			t.Fatalf("value %v: want %q, got %q", tt.val, tt.want, got)
		}
	}
	var nilCtx context.Context
	if TraceIDFromCtx(nilCtx) != "" {
		t.Fatalf("nil ctx should return empty")
	}
}

func TestBuffer(t *testing.T) {
	logs := observe(t, zapcore.DebugLevel)

	b := NewBufferf("start %d", 1).Append(" a").Appendf(" b=%d", 2)
	b.AppendWithTime("done")
	b.Info().Output()
	b.Output() // no-op

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	msg := entries[0].Message
	if !strings.HasPrefix(msg, "start 1 a b=2\n") || !strings.HasSuffix(msg, " done") {
		t.Fatalf("unexpected message: %q", msg)
	}
	assertCaller(t, entries[0])

	b.Resetf("reset").Warn().Output()
	if got := logs.All()[1]; got.Message != "reset" || got.Level != zapcore.WarnLevel {
		t.Fatalf("unexpected entry after Resetf: %+v", got)
	}

	NewBuffer("no level").Output()
	if len(logs.All()) != 2 {
		t.Fatalf("buffer without level should not be written")
	}
}

func TestConcurrent(t *testing.T) {
	t.Cleanup(func() { SetProductionMode() })
	SetOutputPath("/dev/null")
	t.Cleanup(func() { SetOutputPath(DefaultOutputPath) })

	ctx := WithContext(context.Background(), String("trace_id", "race"))
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 100 {
				Info("msg", j)
				InfoCtx(ctx, "ctx", j)
				if i == 0 && j%10 == 0 {
					SetLevel(int8(j % 2))
					SetProductionMode()
				}
			}
		}()
	}
	wg.Wait()
}

func setupBenchmark(b *testing.B, level int8) {
	b.Helper()
	SetProductionMode()
	SetOutputPath("/dev/null")
	SetLevel(level)
	b.ReportAllocs()
	b.Cleanup(func() {
		SetLevel(0)
		SetOutputPath(DefaultOutputPath)
		SetProductionMode()
	})
}

func BenchmarkInfo(b *testing.B) {
	setupBenchmark(b, 0)
	for i := 0; i < b.N; i++ {
		Info("bench message")
	}
}

func BenchmarkInfoDisabled(b *testing.B) {
	setupBenchmark(b, 2)
	for i := 0; i < b.N; i++ {
		Info("bench message")
	}
}

func BenchmarkInfov(b *testing.B) {
	setupBenchmark(b, 0)
	fields := []Field{String("service", "ulog"), Int64("id", 123456)}
	for i := 0; i < b.N; i++ {
		Infov("bench structured", fields...)
	}
}

func BenchmarkInfoCtx(b *testing.B) {
	setupBenchmark(b, 0)
	ctx := WithContext(context.Background(), String("trace_id", "bench-trace"))
	for i := 0; i < b.N; i++ {
		InfoCtx(ctx, "bench ctx message")
	}
}

func BenchmarkInfoCtxv(b *testing.B) {
	setupBenchmark(b, 0)
	ctx := WithContext(context.Background(), String("trace_id", "bench-trace"))
	fields := []Field{String("service", "ulog"), Int64("id", 123456)}
	for i := 0; i < b.N; i++ {
		InfoCtxv(ctx, "bench ctx structured", fields...)
	}
}
