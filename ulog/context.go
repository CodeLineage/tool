package ulog

import (
	"context"

	"go.uber.org/zap"
)

type ctxKey struct{}

// ctxValue is stored in a context and never modified after creation.
type ctxValue struct {
	fields []Field
	base   *zap.Logger // injected by WithLogger; nil means the global logger
	src    *loggers    // global snapshot the cache was built from, when base is nil

	expose  *zap.Logger // base with fields, caller skip 0
	logger  *zap.Logger // expose with caller skip +1, used by *Ctx functions
	sugared *zap.SugaredLogger
}

func newCtxValue(base *zap.Logger, fields []Field) *ctxValue {
	v := &ctxValue{fields: fields, base: base}
	if base == nil {
		v.src = load()
		base = v.src.expose
	}
	v.expose = base.With(fields...)
	v.logger = v.expose.WithOptions(zap.AddCallerSkip(1))
	v.sugared = v.logger.Sugar()
	return v
}

// stale reports whether the global logger has been replaced since the cache was built.
func (v *ctxValue) stale() bool {
	return v.base == nil && v.src != load()
}

func fromContext(ctx context.Context) *ctxValue {
	if ctx == nil {
		return nil
	}
	v, _ := ctx.Value(ctxKey{}).(*ctxValue)
	return v
}

// WithContext returns a copy of ctx carrying fields, appended to any fields
// already stored. Logs written with the *Ctx functions include them.
func WithContext(ctx context.Context, fields ...Field) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if len(fields) == 0 {
		return ctx
	}
	var base *zap.Logger
	var merged []Field
	if old := fromContext(ctx); old != nil {
		base = old.base
		merged = make([]Field, 0, len(old.fields)+len(fields))
		merged = append(merged, old.fields...)
	}
	merged = append(merged, fields...)
	return context.WithValue(ctx, ctxKey{}, newCtxValue(base, merged))
}

// WithLogger returns a copy of ctx that uses l instead of the global logger
// for the *Ctx functions. l is used as is (caller skip 0); fields already
// stored in ctx are kept.
func WithLogger(ctx context.Context, l *zap.Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if l == nil {
		return ctx
	}
	var fields []Field
	if old := fromContext(ctx); old != nil {
		fields = old.fields
	}
	return context.WithValue(ctx, ctxKey{}, newCtxValue(l, fields))
}

// ContextFields returns a copy of the fields stored in ctx.
func ContextFields(ctx context.Context) []Field {
	v := fromContext(ctx)
	if v == nil || len(v.fields) == 0 {
		return nil
	}
	clone := make([]Field, len(v.fields))
	copy(clone, v.fields)
	return clone
}

// ContextLogger returns a logger carrying the fields stored in ctx.
func ContextLogger(ctx context.Context) *zap.Logger {
	v := fromContext(ctx)
	if v == nil {
		return load().expose
	}
	if v.stale() {
		return load().expose.With(v.fields...)
	}
	return v.expose
}

// ContextSugaredLogger returns a sugared logger carrying the fields stored in ctx.
func ContextSugaredLogger(ctx context.Context) *zap.SugaredLogger {
	return ContextLogger(ctx).Sugar()
}

// ctxLogger returns the logger used by the *Ctxv functions (caller skip +1).
func ctxLogger(ctx context.Context) *zap.Logger {
	v := fromContext(ctx)
	if v == nil {
		return load().logger
	}
	if v.stale() {
		return load().logger.With(v.fields...)
	}
	return v.logger
}

// ctxSugared returns the logger used by the other *Ctx functions (caller skip +1).
func ctxSugared(ctx context.Context) *zap.SugaredLogger {
	v := fromContext(ctx)
	if v == nil {
		return load().sugared
	}
	if v.stale() {
		return load().logger.With(v.fields...).Sugar()
	}
	return v.sugared
}

// TraceIDFromCtx returns the string stored in ctx under the TraceID key, or "".
func TraceIDFromCtx(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(TraceID).(string)
	return id
}
