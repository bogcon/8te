package logging

import (
	"log/slog"

	"github.com/actforgood/xconf"
)

const logLevelConfigKey = "app.log_level"

// levelMap maps user friendly string log levels to [slog.Level] values.
var levelMap = map[string]slog.Level{
	slog.LevelDebug.String(): slog.LevelDebug, // "DEBUG"
	slog.LevelInfo.String():  slog.LevelInfo,  // "INFO"
	slog.LevelWarn.String():  slog.LevelWarn,  // "WARN"
	slog.LevelError.String(): slog.LevelError, // "ERROR"
}

// xConfLeveler is a [slog.Leveler] that retrieves the log level from xconf configuration.
type xConfLeveler struct {
	cfg xconf.Config
}

// NewXConfLeveler creates a new xConfLeveler based on xconf.
func NewXConfLeveler(cfg xconf.Config) slog.Leveler {
	return &xConfLeveler{cfg: cfg}
}

// Level retrieves the log level from xconf configuration.
// It implements [slog.Leveler] interface, so it can be used in slog.HandlerOptions.
// If the log level is not found or invalid, it defaults to slog.LevelInfo.
func (l *xConfLeveler) Level() slog.Level {
	level := l.cfg.Get(logLevelConfigKey, slog.LevelInfo.String()).(string)
	if lvl, found := levelMap[level]; found {
		return lvl
	}

	return slog.LevelInfo
}
