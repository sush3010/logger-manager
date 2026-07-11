package engine

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"

	"logger-manager/internal/models"
)

type zerologLogger struct {
	zl     zerolog.Logger
	writer io.Writer
	cfg    models.LogConfig
}

func newZerologLogger(cfg models.LogConfig, extraWriters ...io.Writer) *zerologLogger {
	var writers []io.Writer

	switch cfg.Format {
	case models.FormatConsole, models.FormatText:
		writers = append(writers, zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})
	default:
		writers = append(writers, os.Stdout)
	}

	writers = append(writers, extraWriters...)

	multi := io.MultiWriter(writers...)

	zl := zerolog.New(multi).With().Timestamp().Logger()

	if cfg.EnableCaller {
		zl = zl.With().Caller().Logger()
	}

	// Apply custom fields.
	if len(cfg.CustomFields) > 0 {
		ctx := zl.With()
		for k, v := range cfg.CustomFields {
			ctx = ctx.Str(k, v)
		}
		zl = ctx.Logger()
	}

	zl = zl.With().Str("service", cfg.ServiceName).Logger()

	l := &zerologLogger{zl: zl, writer: multi, cfg: cfg}
	l.SetLevel(cfg.Level)
	return l
}

func (z *zerologLogger) Trace(msg string, fields map[string]string) {
	evt := z.zl.Trace()
	for k, v := range fields {
		evt = evt.Str(k, v)
	}
	evt.Msg(msg)
}

func (z *zerologLogger) Debug(msg string, fields map[string]string) {
	evt := z.zl.Debug()
	for k, v := range fields {
		evt = evt.Str(k, v)
	}
	evt.Msg(msg)
}

func (z *zerologLogger) Info(msg string, fields map[string]string) {
	evt := z.zl.Info()
	for k, v := range fields {
		evt = evt.Str(k, v)
	}
	evt.Msg(msg)
}

func (z *zerologLogger) Warn(msg string, fields map[string]string) {
	evt := z.zl.Warn()
	for k, v := range fields {
		evt = evt.Str(k, v)
	}
	evt.Msg(msg)
}

func (z *zerologLogger) Error(msg string, fields map[string]string) {
	evt := z.zl.Error()
	for k, v := range fields {
		evt = evt.Str(k, v)
	}
	evt.Msg(msg)
}

func (z *zerologLogger) Fatal(msg string, fields map[string]string) {
	evt := z.zl.Fatal()
	for k, v := range fields {
		evt = evt.Str(k, v)
	}
	evt.Msg(msg)
}

func (z *zerologLogger) SetLevel(level models.LogLevel) {
	switch level {
	case models.LogLevelTrace:
		zerolog.SetGlobalLevel(zerolog.TraceLevel)
	case models.LogLevelDebug:
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case models.LogLevelWarn:
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case models.LogLevelError:
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	case models.LogLevelFatal:
		zerolog.SetGlobalLevel(zerolog.FatalLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
}

func (z *zerologLogger) GetWriter() io.Writer {
	return z.writer
}
