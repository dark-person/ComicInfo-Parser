package main

import (
	"os"
	"path/filepath"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// consoleWriter creates the colorized stdout writer shared by logger setups.
func consoleWriter() zerolog.ConsoleWriter {
	return zerolog.ConsoleWriter{
		Out:          os.Stdout,
		TimeFormat:   "2006-01-02 15:04:05.000",
		FormatLevel:  levelFormatter(),
		FormatCaller: callerFormatter(),
	}
}

// callerFormatter returns a zerolog formatter that prints only the caller file basename.
func callerFormatter() zerolog.Formatter {
	return func(i any) string {
		pathStr, ok := i.(string)
		if !ok {
			return "[unknown]"
		}
		return "[" + filepath.Base(pathStr) + "]"
	}
}

// setupConsoleLogger configures the global zerolog logger for colorized console output.
func setupConsoleLogger() {
	// Set up global logger (as console)
	mw := zerolog.MultiLevelWriter(consoleWriter())
	log.Logger = zerolog.New(mw).With().Caller().Timestamp().Logger()
}

// levelFormatter returns a zerolog level formatter, support colorized console output.
func levelFormatter() zerolog.Formatter {
	return func(i any) string {
		level, ok := i.(string)
		if !ok {
			return "[UNKNOWN]"
		}

		var label string
		var ansiCode string

		switch level {
		case "trace":
			label, ansiCode = "[TRACE]", "90"
		case "debug":
			label, ansiCode = "[DEBUG]", "32"
		case "info":
			label, ansiCode = "[INFO ]", "34"
		case "warn":
			label, ansiCode = "[WARN ]", "33"
		case "error":
			label, ansiCode = "[ERROR]", "31"
		case "panic":
			label, ansiCode = "[PANIC]", "41"
		default:
			return "[" + level + "]"
		}

		return "\x1b[" + ansiCode + "m" + label + "\x1b[0m"
	}
}
