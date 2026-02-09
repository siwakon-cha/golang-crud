package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Logger struct {
	logger zerolog.Logger
}

type Config struct {
	Level  string
	Format string
	Output io.Writer
}

var globalLogger *Logger

func New(cfg Config) *Logger {
	// Set log level
	level := parseLevel(cfg.Level)
	zerolog.SetGlobalLevel(level)

	// Configure output format
	var output io.Writer = cfg.Output
	if cfg.Format == "console" || cfg.Format == "pretty" {
		output = zerolog.ConsoleWriter{
			Out:        cfg.Output,
			TimeFormat: time.RFC3339,
		}
	}

	logger := zerolog.New(output).
		With().
		Timestamp().
		Caller().
		Logger()

	return &Logger{logger: logger}
}

func SetGlobalLogger(l *Logger) {
	globalLogger = l
}

func parseLevel(level string) zerolog.Level {
	switch level {
	case "trace":
		return zerolog.TraceLevel
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	case "fatal":
		return zerolog.FatalLevel
	default:
		return zerolog.InfoLevel
	}
}

// Global logger functions
func Info(msg string) {
	if globalLogger != nil {
		globalLogger.logger.Info().Msg(msg)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Info().Msg(msg)
	}
}

func Infof(format string, args ...interface{}) {
	if globalLogger != nil {
		globalLogger.logger.Info().Msgf(format, args...)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Info().Msgf(format, args...)
	}
}

func Debug(msg string) {
	if globalLogger != nil {
		globalLogger.logger.Debug().Msg(msg)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Debug().Msg(msg)
	}
}

func Debugf(format string, args ...interface{}) {
	if globalLogger != nil {
		globalLogger.logger.Debug().Msgf(format, args...)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Debug().Msgf(format, args...)
	}
}

func Warn(msg string) {
	if globalLogger != nil {
		globalLogger.logger.Warn().Msg(msg)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Warn().Msg(msg)
	}
}

func Warnf(format string, args ...interface{}) {
	if globalLogger != nil {
		globalLogger.logger.Warn().Msgf(format, args...)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Warn().Msgf(format, args...)
	}
}

func Error(msg string) {
	if globalLogger != nil {
		globalLogger.logger.Error().Msg(msg)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Error().Msg(msg)
	}
}

func Errorf(format string, args ...interface{}) {
	if globalLogger != nil {
		globalLogger.logger.Error().Msgf(format, args...)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Error().Msgf(format, args...)
	}
}

func Fatal(msg string) {
	if globalLogger != nil {
		globalLogger.logger.Fatal().Msg(msg)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Fatal().Msg(msg)
	}
}

func Fatalf(format string, args ...interface{}) {
	if globalLogger != nil {
		globalLogger.logger.Fatal().Msgf(format, args...)
	} else {
		log := zerolog.New(os.Stdout).With().Timestamp().Logger()
		log.Fatal().Msgf(format, args...)
	}
}

// Instance methods
func (l *Logger) Info(msg string) {
	l.logger.Info().Msg(msg)
}

func (l *Logger) Infof(format string, args ...interface{}) {
	l.logger.Info().Msgf(format, args...)
}

func (l *Logger) Debug(msg string) {
	l.logger.Debug().Msg(msg)
}

func (l *Logger) Debugf(format string, args ...interface{}) {
	l.logger.Debug().Msgf(format, args...)
}

func (l *Logger) Warn(msg string) {
	l.logger.Warn().Msg(msg)
}

func (l *Logger) Warnf(format string, args ...interface{}) {
	l.logger.Warn().Msgf(format, args...)
}

func (l *Logger) Error(msg string) {
	l.logger.Error().Msg(msg)
}

func (l *Logger) Errorf(format string, args ...interface{}) {
	l.logger.Error().Msgf(format, args...)
}

func (l *Logger) Fatal(msg string) {
	l.logger.Fatal().Msg(msg)
}

func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.logger.Fatal().Msgf(format, args...)
}
