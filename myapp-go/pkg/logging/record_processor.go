package logging

import (
	"fmt"
	"log/slog"
	"strconv"
)

// ErrorKey is the key used to store error values in log records.
const ErrorKey = "err"

// AttributeProcessor is a [slog.HandlerOptions.ReplaceAttr] in which we customize some log entries
// (replace some keys and alter their values).
func AttributeProcessor(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 {
		switch attr.Key {
		case slog.LevelKey: // replace "level" -> "lvl"
			attr.Key = "lvl"
		case slog.SourceKey: // replace "source" -> "src" and format value as "file:line"
			attr.Key = "src"
			if val, ok := attr.Value.Any().(*slog.Source); ok {
				attr.Value = slog.StringValue(val.File + ":" + strconv.FormatInt(int64(val.Line), 10))
			}
		case slog.TimeKey: // replace "time" -> "ts" and format value as UTC time
			attr.Key = "ts"
			attr.Value = slog.TimeValue(attr.Value.Time().UTC())
		case ErrorKey: // format the error value with %+v to include stack trace (if available)
			attr.Value = slog.StringValue(fmt.Sprintf("%+v", attr.Value.Any()))
		}
	}

	return attr
}

// AttributeProcessorForAccessLog is a [slog.HandlerOptions.ReplaceAttr] in which we customize some log entries for ACCESS logs
// (drop level as it is set manually as a normal attribute, and drop the message as it is unnecessary).
func AttributeProcessorForAccessLog(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 {
		switch attr.Key {
		case slog.LevelKey: // drop as it is set manually as a normal attribute
			return slog.Attr{}
		case slog.MessageKey: // drop as it is unnecessary in access logs
			return slog.Attr{}
		case slog.TimeKey: // replace "time" -> "ts" and format value as UTC time
			attr.Key = "ts"
			attr.Value = slog.TimeValue(attr.Value.Time().UTC())
		}
		// note: the source is not checked here as it should be dropped by the logger configuration for access logs
		// (slog.HandlerOptions.AddSource = false)
	}

	return attr
}
