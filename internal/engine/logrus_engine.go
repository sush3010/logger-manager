package engine

import (
	"io"
	"os"

	"github.com/sirupsen/logrus"

	"logger-manager/internal/models"
)

type logrusLogger struct {
	lg     *logrus.Logger
	writer io.Writer
	cfg    models.LogConfig
}

func newLogrusLogger(cfg models.LogConfig, extraWriters ...io.Writer) *logrusLogger {
	lg := logrus.New()

	var writers []io.Writer
	writers = append(writers, os.Stdout)
	writers = append(writers, extraWriters...)
	multi := io.MultiWriter(writers...)

	lg.SetOutput(multi)

	switch cfg.Format {
	case models.FormatJSON:
		lg.SetFormatter(&logrus.JSONFormatter{})
	default:
		lg.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	if cfg.EnableCaller {
		lg.SetReportCaller(true)
	}

	l := &logrusLogger{lg: lg, writer: multi, cfg: cfg}
	l.SetLevel(cfg.Level)
	return l
}

func (l *logrusLogger) withFields(fields map[string]string) *logrus.Entry {
	f := logrus.Fields{"service": l.cfg.ServiceName}
	for k, v := range l.cfg.CustomFields {
		f[k] = v
	}
	for k, v := range fields {
		f[k] = v
	}
	return l.lg.WithFields(f)
}

func (l *logrusLogger) Trace(msg string, fields map[string]string) {
	l.withFields(fields).Trace(msg)
}

func (l *logrusLogger) Debug(msg string, fields map[string]string) {
	l.withFields(fields).Debug(msg)
}

func (l *logrusLogger) Info(msg string, fields map[string]string) {
	l.withFields(fields).Info(msg)
}

func (l *logrusLogger) Warn(msg string, fields map[string]string) {
	l.withFields(fields).Warn(msg)
}

func (l *logrusLogger) Error(msg string, fields map[string]string) {
	l.withFields(fields).Error(msg)
}

func (l *logrusLogger) Fatal(msg string, fields map[string]string) {
	l.withFields(fields).Fatal(msg)
}

func (l *logrusLogger) SetLevel(level models.LogLevel) {
	switch level {
	case models.LogLevelTrace:
		l.lg.SetLevel(logrus.TraceLevel)
	case models.LogLevelDebug:
		l.lg.SetLevel(logrus.DebugLevel)
	case models.LogLevelWarn:
		l.lg.SetLevel(logrus.WarnLevel)
	case models.LogLevelError:
		l.lg.SetLevel(logrus.ErrorLevel)
	case models.LogLevelFatal:
		l.lg.SetLevel(logrus.FatalLevel)
	default:
		l.lg.SetLevel(logrus.InfoLevel)
	}
}

func (l *logrusLogger) GetWriter() io.Writer {
	return l.writer
}
