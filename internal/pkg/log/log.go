package log

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	std  *zapLogger
	once sync.Once
)

// Logger defines the logging interface.
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	With(fields ...Field) Logger
	Sync() error
}

// Field is an alias for zap.Field.
type Field = zap.Field

// Common field constructors.
var (
	String   = zap.String
	Int      = zap.Int
	Int64    = zap.Int64
	Uint     = zap.Uint
	Uint64   = zap.Uint64
	Float64  = zap.Float64
	Bool     = zap.Bool
	Duration = zap.Duration
	Time     = zap.Time
	Any      = zap.Any
	Err      = zap.Error
)

// Options defines logger configuration.
type Options struct {
	Level       string
	Development bool
	OutputPaths []string
}

// DefaultOptions returns sensible defaults.
func DefaultOptions() *Options {
	return &Options{
		Level:       "info",
		Development: false,
		OutputPaths: []string{"stdout"},
	}
}

type zapLogger struct {
	z *zap.Logger
}

// Init initializes the global logger.
func Init(opts *Options) {
	once.Do(func() {
		std = newZapLogger(opts)
	})
}

func newZapLogger(opts *Options) *zapLogger {
	if opts == nil {
		opts = DefaultOptions()
	}

	var level zapcore.Level
	if err := level.UnmarshalText([]byte(opts.Level)); err != nil {
		level = zapcore.InfoLevel
	}

	var config zap.Config
	if opts.Development {
		config = zap.NewDevelopmentConfig()
	} else {
		config = zap.NewProductionConfig()
	}

	config.Level = zap.NewAtomicLevelAt(level)
	config.OutputPaths = opts.OutputPaths
	config.EncoderConfig.TimeKey = "time"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logger, err := config.Build(zap.AddCallerSkip(1))
	if err != nil {
		logger = zap.NewNop()
	}

	return &zapLogger{z: logger}
}

// Default returns the global logger, initializing with defaults if needed.
func Default() Logger {
	if std == nil {
		Init(DefaultOptions())
	}
	return std
}

func (l *zapLogger) Debug(msg string, fields ...Field) {
	l.z.Debug(msg, fields...)
}

func (l *zapLogger) Info(msg string, fields ...Field) {
	l.z.Info(msg, fields...)
}

func (l *zapLogger) Warn(msg string, fields ...Field) {
	l.z.Warn(msg, fields...)
}

func (l *zapLogger) Error(msg string, fields ...Field) {
	l.z.Error(msg, fields...)
}

func (l *zapLogger) Fatal(msg string, fields ...Field) {
	l.z.Fatal(msg, fields...)
}

func (l *zapLogger) With(fields ...Field) Logger {
	return &zapLogger{z: l.z.With(fields...)}
}

func (l *zapLogger) Sync() error {
	return l.z.Sync()
}

// Package-level convenience functions.

func Debug(msg string, fields ...Field) {
	Default().Debug(msg, fields...)
}

func Info(msg string, fields ...Field) {
	Default().Info(msg, fields...)
}

func Warn(msg string, fields ...Field) {
	Default().Warn(msg, fields...)
}

func Error(msg string, fields ...Field) {
	Default().Error(msg, fields...)
}

func Fatal(msg string, fields ...Field) {
	Default().Fatal(msg, fields...)
}

func With(fields ...Field) Logger {
	return Default().With(fields...)
}

func Sync() error {
	if std == nil {
		return nil
	}
	return std.Sync()
}

// NewLogger creates a new logger instance with given options.
func NewLogger(opts *Options) Logger {
	return newZapLogger(opts)
}

// Flush ensures all buffered logs are written. Call before program exit.
func Flush() {
	if std != nil {
		_ = std.z.Sync()
	}
	// Sync stdout/stderr to ensure all output is flushed.
	_ = os.Stdout.Sync()
	_ = os.Stderr.Sync()
}
