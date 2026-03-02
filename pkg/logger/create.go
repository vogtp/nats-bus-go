package logger

import (
	"io"
	"os"
	"strings"

	"log/slog"

	"github.com/spf13/viper"
	"gitlab.its.unibas.ch/ngi/oim-bus-go/pkg/cfg"
)

var level slog.LevelVar

func New() *slog.Logger {
	return Create(Level())
}

func Level() slog.Level {
	return LevelFromString(viper.GetString(cfg.LogLevel))
}

func SetLevel(lvl slog.Level) {
	level.Set(lvl)
}

func Create(lvl slog.Level) *slog.Logger {
	level = slog.LevelVar{}
	level.Set(lvl)
	logOpts := slog.HandlerOptions{
		Level: &level,
	}
	logOpts.AddSource = viper.GetBool(cfg.LogSource)
	logJson := viper.GetBool(cfg.LogJson)
	if !(logJson || logOpts.AddSource) {
		slog.SetLogLoggerLevel(level.Level())
		return slog.Default()
	}
	if logOpts.AddSource {
		logOpts.ReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.SourceKey && len(groups) == 0 {
				return ProcessSourceField(a, logJson)
			}
			return a
		}
	}
	var logWriter io.Writer = os.Stdout
	var handler slog.Handler
	handler = slog.NewTextHandler(logWriter, &logOpts)
	if logJson {
		handler = slog.NewJSONHandler(logWriter, &logOpts)
	}
	sl := slog.New(handler)
	slog.SetDefault(sl)
	return sl
}

func LevelFromString(levelStr string) slog.Level {
	// We don't care about case. Accept both "INFO" and "info".
	levelStr = strings.ToLower(strings.TrimSpace(levelStr))
	switch levelStr {
	case "trace":
		return slog.LevelDebug
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "off":
		return slog.Level(88)
	default:
		return slog.LevelInfo
	}
}
