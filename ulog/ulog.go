// Package ulog is a thin wrapper around zap that provides package-level
// logging functions, context-aware logging and buffered logging.
//
// Function families for every level:
//
//	Info(args...)                  // fmt.Sprint style
//	Infof(template, args...)       // fmt.Sprintf style
//	Infow(msg, "k", v, ...)        // loosely typed key-value pairs
//	Infov(msg, ulog.String(...))   // strongly typed fields, fastest
//	InfoCtx / InfoCtxf / InfoCtxw / InfoCtxv  // carry fields stored in ctx
//
// The default logger uses zap's production config (JSON) and writes to stderr.
// All functions are safe for concurrent use.
package ulog

import (
	"os"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	DefaultOutputPath = "stderr"   // DefaultOutputPath is the default output path
	TraceID           = "trace-id" // TraceID is the context key read by TraceIDFromCtx
)

// TimeLayout is the time format of log entries.
const TimeLayout = "2006-01-02 15:04:05.000"

// Field is an alias of zap.Field, so callers need not import zap.
type Field = zap.Field

// loggers is an immutable snapshot of the global loggers.
type loggers struct {
	logger        *zap.Logger // caller skip +1, used by package-level functions
	sugared       *zap.SugaredLogger
	expose        *zap.Logger // caller skip 0, handed out to callers
	exposeSugared *zap.SugaredLogger
}

var (
	mu     sync.Mutex // guards config and outputPath
	config zap.Config
	// outputPath overrides config.OutputPaths when switching modes.
	outputPath string
	global     atomic.Pointer[loggers]
)

func init() {
	SetProductionMode()
}

func load() *loggers {
	return global.Load()
}

// store publishes l, which must be a logger for direct use (caller skip 0).
func store(l *zap.Logger) {
	internal := l.WithOptions(zap.AddCallerSkip(1))
	global.Store(&loggers{
		logger:        internal,
		sugared:       internal.Sugar(),
		expose:        l,
		exposeSugared: l.Sugar(),
	})
}

// SetDevelopmentMode switches to zap's development config (console encoder),
// which is easier to read locally.
func SetDevelopmentMode(opts ...zap.Option) {
	mu.Lock()
	defer mu.Unlock()
	config = zap.NewDevelopmentConfig()
	applyDefaults()
	build(opts...)
}

// SetProductionMode switches to zap's production config (JSON encoder).
func SetProductionMode(opts ...zap.Option) {
	mu.Lock()
	defer mu.Unlock()
	config = zap.NewProductionConfig()
	applyDefaults()
	build(opts...)
}

func applyDefaults() {
	config.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(TimeLayout)
	if outputPath != "" {
		config.OutputPaths = []string{outputPath}
	}
}

// build rebuilds the global logger from config. On failure the previous
// logger is kept and the error is logged through it.
func build(opts ...zap.Option) {
	opts = append([]zap.Option{zap.AddStacktrace(zapcore.ErrorLevel)}, opts...)
	l, err := config.Build(opts...)
	if err != nil {
		if g := load(); g != nil {
			g.expose.Error("ulog: build logger failed", zap.Error(err))
			return
		}
		// First build failed: fall back to a stderr logger so callers never see nil.
		l = zap.New(zapcore.NewCore(
			zapcore.NewJSONEncoder(config.EncoderConfig),
			zapcore.Lock(os.Stderr),
			config.Level,
		))
	}
	store(l)
}

// Sync flushes any buffered log entries.
func Sync() error {
	return load().expose.Sync()
}

// GetConfig returns a copy of the current zap config.
func GetConfig() *zap.Config {
	mu.Lock()
	defer mu.Unlock()
	c := config
	return &c
}

// SetConfig replaces the zap config and rebuilds the logger.
func SetConfig(conf *zap.Config, opts ...zap.Option) {
	mu.Lock()
	defer mu.Unlock()
	config = *conf
	build(opts...)
}

// SetLogger replaces the global logger with l. l is used as is, so level and
// output must be configured on l itself; SetLevel and SetOutputPath no longer
// affect it until the next mode or config switch.
func SetLogger(l *zap.Logger) {
	if l == nil {
		return
	}
	store(l)
}

// GetLogger returns the global *zap.Logger.
func GetLogger() *zap.Logger {
	return load().expose
}

// GetSugaredLogger returns the global *zap.SugaredLogger.
func GetSugaredLogger() *zap.SugaredLogger {
	return load().exposeSugared
}

// CloneWithCallerSkip returns a copy of the global logger with extra caller
// skip, for use in your own logging helpers.
func CloneWithCallerSkip(skip int) *zap.Logger {
	return load().expose.WithOptions(zap.AddCallerSkip(skip))
}

// With returns a child logger of the global logger with fields attached.
func With(fields ...Field) *zap.Logger {
	return load().expose.With(fields...)
}

// GetLevel returns the current level as zapcore.Level value.
func GetLevel() int8 {
	mu.Lock()
	defer mu.Unlock()
	return int8(config.Level.Level())
}

// SetLevel sets the minimum enabled level, using zapcore.Level values:
//
//	Debug: -1, Info: 0, Warn: 1, Error: 2, DPanic: 3, Panic: 4, Fatal: 5
func SetLevel(level int8) {
	mu.Lock()
	defer mu.Unlock()
	config.Level.SetLevel(zapcore.Level(level))
}

// SetOutputPath sets the output path (file path, "stdout" or "stderr") and
// rebuilds the logger. It is kept across SetDevelopmentMode/SetProductionMode.
func SetOutputPath(p string) {
	mu.Lock()
	defer mu.Unlock()
	outputPath = p
	config.OutputPaths = []string{p}
	build()
}

// Debug logs at DebugLevel in fmt.Sprint style.
func Debug(args ...any) { load().sugared.Debug(args...) }

// Debugf logs at DebugLevel in fmt.Sprintf style.
func Debugf(template string, args ...any) { load().sugared.Debugf(template, args...) }

// Debugv logs at DebugLevel with strongly typed fields.
func Debugv(msg string, fields ...Field) { load().logger.Debug(msg, fields...) }

// Debugw logs at DebugLevel with key-value pairs.
func Debugw(msg string, keysAndValues ...any) { load().sugared.Debugw(msg, keysAndValues...) }

// Info logs at InfoLevel in fmt.Sprint style.
func Info(args ...any) { load().sugared.Info(args...) }

// Infof logs at InfoLevel in fmt.Sprintf style.
func Infof(template string, args ...any) { load().sugared.Infof(template, args...) }

// Infov logs at InfoLevel with strongly typed fields.
func Infov(msg string, fields ...Field) { load().logger.Info(msg, fields...) }

// Infow logs at InfoLevel with key-value pairs.
func Infow(msg string, keysAndValues ...any) { load().sugared.Infow(msg, keysAndValues...) }

// Warn logs at WarnLevel in fmt.Sprint style.
func Warn(args ...any) { load().sugared.Warn(args...) }

// Warnf logs at WarnLevel in fmt.Sprintf style.
func Warnf(template string, args ...any) { load().sugared.Warnf(template, args...) }

// Warnv logs at WarnLevel with strongly typed fields.
func Warnv(msg string, fields ...Field) { load().logger.Warn(msg, fields...) }

// Warnw logs at WarnLevel with key-value pairs.
func Warnw(msg string, keysAndValues ...any) { load().sugared.Warnw(msg, keysAndValues...) }

// Error logs at ErrorLevel in fmt.Sprint style.
func Error(args ...any) { load().sugared.Error(args...) }

// Errorf logs at ErrorLevel in fmt.Sprintf style.
func Errorf(template string, args ...any) { load().sugared.Errorf(template, args...) }

// Errorv logs at ErrorLevel with strongly typed fields.
func Errorv(msg string, fields ...Field) { load().logger.Error(msg, fields...) }

// Errorw logs at ErrorLevel with key-value pairs.
func Errorw(msg string, keysAndValues ...any) { load().sugared.Errorw(msg, keysAndValues...) }

// DPanic logs at DPanicLevel in fmt.Sprint style; it panics in development mode.
func DPanic(args ...any) { load().sugared.DPanic(args...) }

// DPanicf logs at DPanicLevel in fmt.Sprintf style; it panics in development mode.
func DPanicf(template string, args ...any) { load().sugared.DPanicf(template, args...) }

// DPanicv logs at DPanicLevel with strongly typed fields; it panics in development mode.
func DPanicv(msg string, fields ...Field) { load().logger.DPanic(msg, fields...) }

// DPanicw logs at DPanicLevel with key-value pairs; it panics in development mode.
func DPanicw(msg string, keysAndValues ...any) { load().sugared.DPanicw(msg, keysAndValues...) }

// Panic logs at PanicLevel in fmt.Sprint style, then panics.
func Panic(args ...any) { load().sugared.Panic(args...) }

// Panicf logs at PanicLevel in fmt.Sprintf style, then panics.
func Panicf(template string, args ...any) { load().sugared.Panicf(template, args...) }

// Panicv logs at PanicLevel with strongly typed fields, then panics.
func Panicv(msg string, fields ...Field) { load().logger.Panic(msg, fields...) }

// Panicw logs at PanicLevel with key-value pairs, then panics.
func Panicw(msg string, keysAndValues ...any) { load().sugared.Panicw(msg, keysAndValues...) }

// Fatal logs at FatalLevel in fmt.Sprint style, then calls os.Exit(1).
func Fatal(args ...any) { load().sugared.Fatal(args...) }

// Fatalf logs at FatalLevel in fmt.Sprintf style, then calls os.Exit(1).
func Fatalf(template string, args ...any) { load().sugared.Fatalf(template, args...) }

// Fatalv logs at FatalLevel with strongly typed fields, then calls os.Exit(1).
func Fatalv(msg string, fields ...Field) { load().logger.Fatal(msg, fields...) }

// Fatalw logs at FatalLevel with key-value pairs, then calls os.Exit(1).
func Fatalw(msg string, keysAndValues ...any) { load().sugared.Fatalw(msg, keysAndValues...) }
