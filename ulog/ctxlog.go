package ulog

import "context"

// DebugCtx logs at DebugLevel with fields from ctx, in fmt.Sprint style.
func DebugCtx(ctx context.Context, args ...any) { ctxSugared(ctx).Debug(args...) }

// DebugCtxf logs at DebugLevel with fields from ctx, in fmt.Sprintf style.
func DebugCtxf(ctx context.Context, template string, args ...any) {
	ctxSugared(ctx).Debugf(template, args...)
}

// DebugCtxv logs at DebugLevel with fields from ctx and strongly typed fields.
func DebugCtxv(ctx context.Context, msg string, fields ...Field) {
	ctxLogger(ctx).Debug(msg, fields...)
}

// DebugCtxw logs at DebugLevel with fields from ctx and key-value pairs.
func DebugCtxw(ctx context.Context, msg string, keysAndValues ...any) {
	ctxSugared(ctx).Debugw(msg, keysAndValues...)
}

// InfoCtx logs at InfoLevel with fields from ctx, in fmt.Sprint style.
func InfoCtx(ctx context.Context, args ...any) { ctxSugared(ctx).Info(args...) }

// InfoCtxf logs at InfoLevel with fields from ctx, in fmt.Sprintf style.
func InfoCtxf(ctx context.Context, template string, args ...any) {
	ctxSugared(ctx).Infof(template, args...)
}

// InfoCtxv logs at InfoLevel with fields from ctx and strongly typed fields.
func InfoCtxv(ctx context.Context, msg string, fields ...Field) {
	ctxLogger(ctx).Info(msg, fields...)
}

// InfoCtxw logs at InfoLevel with fields from ctx and key-value pairs.
func InfoCtxw(ctx context.Context, msg string, keysAndValues ...any) {
	ctxSugared(ctx).Infow(msg, keysAndValues...)
}

// WarnCtx logs at WarnLevel with fields from ctx, in fmt.Sprint style.
func WarnCtx(ctx context.Context, args ...any) { ctxSugared(ctx).Warn(args...) }

// WarnCtxf logs at WarnLevel with fields from ctx, in fmt.Sprintf style.
func WarnCtxf(ctx context.Context, template string, args ...any) {
	ctxSugared(ctx).Warnf(template, args...)
}

// WarnCtxv logs at WarnLevel with fields from ctx and strongly typed fields.
func WarnCtxv(ctx context.Context, msg string, fields ...Field) {
	ctxLogger(ctx).Warn(msg, fields...)
}

// WarnCtxw logs at WarnLevel with fields from ctx and key-value pairs.
func WarnCtxw(ctx context.Context, msg string, keysAndValues ...any) {
	ctxSugared(ctx).Warnw(msg, keysAndValues...)
}

// ErrorCtx logs at ErrorLevel with fields from ctx, in fmt.Sprint style.
func ErrorCtx(ctx context.Context, args ...any) { ctxSugared(ctx).Error(args...) }

// ErrorCtxf logs at ErrorLevel with fields from ctx, in fmt.Sprintf style.
func ErrorCtxf(ctx context.Context, template string, args ...any) {
	ctxSugared(ctx).Errorf(template, args...)
}

// ErrorCtxv logs at ErrorLevel with fields from ctx and strongly typed fields.
func ErrorCtxv(ctx context.Context, msg string, fields ...Field) {
	ctxLogger(ctx).Error(msg, fields...)
}

// ErrorCtxw logs at ErrorLevel with fields from ctx and key-value pairs.
func ErrorCtxw(ctx context.Context, msg string, keysAndValues ...any) {
	ctxSugared(ctx).Errorw(msg, keysAndValues...)
}

// DPanicCtx logs at DPanicLevel with fields from ctx, in fmt.Sprint style.
func DPanicCtx(ctx context.Context, args ...any) { ctxSugared(ctx).DPanic(args...) }

// DPanicCtxf logs at DPanicLevel with fields from ctx, in fmt.Sprintf style.
func DPanicCtxf(ctx context.Context, template string, args ...any) {
	ctxSugared(ctx).DPanicf(template, args...)
}

// DPanicCtxv logs at DPanicLevel with fields from ctx and strongly typed fields.
func DPanicCtxv(ctx context.Context, msg string, fields ...Field) {
	ctxLogger(ctx).DPanic(msg, fields...)
}

// DPanicCtxw logs at DPanicLevel with fields from ctx and key-value pairs.
func DPanicCtxw(ctx context.Context, msg string, keysAndValues ...any) {
	ctxSugared(ctx).DPanicw(msg, keysAndValues...)
}

// PanicCtx logs at PanicLevel with fields from ctx, in fmt.Sprint style, then panics.
func PanicCtx(ctx context.Context, args ...any) { ctxSugared(ctx).Panic(args...) }

// PanicCtxf logs at PanicLevel with fields from ctx, in fmt.Sprintf style, then panics.
func PanicCtxf(ctx context.Context, template string, args ...any) {
	ctxSugared(ctx).Panicf(template, args...)
}

// PanicCtxv logs at PanicLevel with fields from ctx and strongly typed fields, then panics.
func PanicCtxv(ctx context.Context, msg string, fields ...Field) {
	ctxLogger(ctx).Panic(msg, fields...)
}

// PanicCtxw logs at PanicLevel with fields from ctx and key-value pairs, then panics.
func PanicCtxw(ctx context.Context, msg string, keysAndValues ...any) {
	ctxSugared(ctx).Panicw(msg, keysAndValues...)
}

// FatalCtx logs at FatalLevel with fields from ctx, in fmt.Sprint style, then calls os.Exit(1).
func FatalCtx(ctx context.Context, args ...any) { ctxSugared(ctx).Fatal(args...) }

// FatalCtxf logs at FatalLevel with fields from ctx, in fmt.Sprintf style, then calls os.Exit(1).
func FatalCtxf(ctx context.Context, template string, args ...any) {
	ctxSugared(ctx).Fatalf(template, args...)
}

// FatalCtxv logs at FatalLevel with fields from ctx and strongly typed fields, then calls os.Exit(1).
func FatalCtxv(ctx context.Context, msg string, fields ...Field) {
	ctxLogger(ctx).Fatal(msg, fields...)
}

// FatalCtxw logs at FatalLevel with fields from ctx and key-value pairs, then calls os.Exit(1).
func FatalCtxw(ctx context.Context, msg string, keysAndValues ...any) {
	ctxSugared(ctx).Fatalw(msg, keysAndValues...)
}
