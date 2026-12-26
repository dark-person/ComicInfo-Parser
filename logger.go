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
		FormatLevel:  levelFormatter(true),
		FormatCaller: callerFormatter(),
	}
}

// openLogFile ensures the parent directory exists and opens path for appending.
func openLogFile(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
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

// setupFileLogger configures the global zerolog logger for both colorized console
// output and plain (non-ANSI) file output appended to filePath.
//
// Returns the opened log file for caller to close it on exit, or nil if opening failed.
func setupFileLogger(filePath string) *os.File {
	// Use default log filepath if not specific
	if filePath == "" {
		filePath = "./comicinfo-parser.log"
	}

	// Ensure log file can be written
	logFile, err := openLogFile(filePath)
	if err != nil {
		setupConsoleLogger()
		log.Warn().
			Err(err).
			Str("path", filePath).
			Msg("Failed to open log file. Using console output only.")
		return nil
	}

	// Init file logger
	fw := zerolog.ConsoleWriter{
		Out:          logFile,
		NoColor:      true,
		TimeFormat:   "2006-01-02 15:04:05.000",
		FormatLevel:  levelFormatter(false),
		FormatCaller: callerFormatter(),
	}

	// Setup both console & file logger
	mw := zerolog.MultiLevelWriter(consoleWriter(), fw)
	log.Logger = zerolog.New(mw).With().Caller().Timestamp().Logger()
	return logFile
}

// levelFormatter returns a zerolog level formatter, support colorized console output.
//
// Developer can disable color for file logger usage.
func levelFormatter(color bool) zerolog.Formatter {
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

		if !color {
			return label
		}

		return "\x1b[" + ansiCode + "m" + label + "\x1b[0m"
	}
}
