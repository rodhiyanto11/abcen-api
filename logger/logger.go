package logger

import (
	"os"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var log *zap.Logger

func init() {
	// Default logger
	log, _ = NewLogger(GetDefaultLogConfig())
}

type Config struct {
	Logfile    string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Level      zapcore.Level
}

func GetDefaultLogConfig() Config {
	return Config{
		Logfile:    "logs/app.log",
		MaxSize:    1, // megabytes
		MaxBackups: 3,
		MaxAge:     28, // days
		Level:      zap.InfoLevel,
	}
}

func NewLogger(config Config) (*zap.Logger, error) {
	// Lumberjack for log rotation
	w := zapcore.AddSync(&lumberjack.Logger{
		Filename:   config.Logfile,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
	})

	// Zap core
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.NewMultiWriteSyncer(zapcore.AddSync(os.Stdout), w),
		config.Level,
	)

	// Create logger
	return zap.New(core, zap.AddCaller()), nil
}

// WithRequestID creates a new logger with a request_id field.
func WithRequestID() *zap.Logger {
	return log.With(zap.String("request_id", uuid.New().String()))
}

// GetLogger returns the default logger instance.
func GetLogger() *zap.Logger {
	return log
}