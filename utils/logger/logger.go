package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

var (
	level       slog.LevelVar
	output      = newLogger(os.Stdout)
	diagnostics = newLogger(os.Stderr)
)

func newLogger(writer io.Writer) *slog.Logger {
	options := &slog.HandlerOptions{
		Level: &level,
	}

	return slog.New(slog.NewTextHandler(writer, options))
}

func SetDebug(enabled bool) {
	if enabled {
		level.Set(slog.LevelDebug)
		return
	}

	level.Set(slog.LevelInfo)
}

func Debugf(prefix, format string, arguments ...any) {
	if level.Level() == slog.LevelDebug {
		output.Debug(fmt.Sprintf(format, arguments...), "component", prefix)
	}
}

func Infof(prefix, format string, arguments ...any) {
	output.Info(fmt.Sprintf(format, arguments...), "component", prefix)
}

func Warnf(prefix, format string, arguments ...any) {
	diagnostics.Warn(fmt.Sprintf(format, arguments...), "component", prefix)
}

func Errorf(prefix, format string, arguments ...any) {
	diagnostics.Error(fmt.Sprintf(format, arguments...), "component", prefix)
}

func Fatalf(prefix, format string, arguments ...any) {
	Errorf(prefix, format, arguments...)
	os.Exit(1)
}
