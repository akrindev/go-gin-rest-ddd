package logger

import (
	"io"
	"os"
	"path/filepath"

	"go-user-api/internal/infrastructure/config"

	"github.com/sirupsen/logrus"
)

// Logger wraps logrus.Logger
type Logger struct {
	*logrus.Logger
}

// NewLogger creates a new logger instance
func NewLogger(cfg *config.LogConfig) (*Logger, error) {
	log := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	// Set formatter
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
	})

	// Create log file if specified
	if cfg.File != "" {
		// Create logs directory if it doesn't exist
		logDir := filepath.Dir(cfg.File)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return nil, err
		}

		// Open log file
		file, err := os.OpenFile(cfg.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, err
		}

		// Set output to both file and stdout
		log.SetOutput(io.MultiWriter(os.Stdout, file))
	} else {
		// Set output to stdout only
		log.SetOutput(os.Stdout)
	}

	return &Logger{Logger: log}, nil
}

// WithField creates an entry with a single field
func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	return l.Logger.WithField(key, value)
}

// WithFields creates an entry with multiple fields
func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	return l.Logger.WithFields(fields)
}

// WithError creates an entry with an error field
func (l *Logger) WithError(err error) *logrus.Entry {
	return l.Logger.WithError(err)
}

// LogRequest logs HTTP request information
func (l *Logger) LogRequest(method, path, clientIP string, statusCode int, latency string) {
	l.WithFields(logrus.Fields{
		"method":      method,
		"path":        path,
		"client_ip":   clientIP,
		"status_code": statusCode,
		"latency":     latency,
	}).Info("HTTP Request")
}

// LogError logs error information
func (l *Logger) LogError(err error, context string) {
	l.WithError(err).WithField("context", context).Error("Error occurred")
}

// LogInfo logs informational messages
func (l *Logger) LogInfo(message string, fields logrus.Fields) {
	if fields != nil {
		l.WithFields(fields).Info(message)
	} else {
		l.Info(message)
	}
}

// LogWarning logs warning messages
func (l *Logger) LogWarning(message string, fields logrus.Fields) {
	if fields != nil {
		l.WithFields(fields).Warn(message)
	} else {
		l.Warn(message)
	}
}

// LogDebug logs debug messages
func (l *Logger) LogDebug(message string, fields logrus.Fields) {
	if fields != nil {
		l.WithFields(fields).Debug(message)
	} else {
		l.Debug(message)
	}
}