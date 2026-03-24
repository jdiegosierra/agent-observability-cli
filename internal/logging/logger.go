package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jdiegosierra/agent-observability-cli/internal/clierror"
)

type Level int

const (
	LevelOff Level = iota
	LevelError
	LevelWarn
	LevelInfo
	LevelDebug
)

type Logger struct {
	level  Level
	stderr io.Writer
	file   *os.File
	mu     sync.Mutex
}

func ParseLevel(value string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "off", "none":
		return LevelOff, nil
	case "error":
		return LevelError, nil
	case "warn", "warning":
		return LevelWarn, nil
	case "info":
		return LevelInfo, nil
	case "debug":
		return LevelDebug, nil
	default:
		return LevelOff, clierror.NewValidation(
			"invalid log level",
			"use one of: off, error, warn, info, debug",
		)
	}
}

func New(stderr io.Writer, levelText, filePath string) (*Logger, error) {
	level, err := ParseLevel(levelText)
	if err != nil {
		return nil, err
	}

	logger := &Logger{level: level, stderr: stderr}
	if filePath == "" {
		return logger, nil
	}

	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return nil, clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to create log directory", "check the OBS_LOG_FILE path", nil)
	}

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, clierror.Wrap(err, clierror.ExitInternal, clierror.InternalError, "unable to open log file", "check the OBS_LOG_FILE path and permissions", nil)
	}

	logger.file = file
	return logger, nil
}

func (l *Logger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}

	return l.file.Close()
}

func (l *Logger) Debug(message string, fields map[string]any) {
	l.log(LevelDebug, message, fields)
}

func (l *Logger) Info(message string, fields map[string]any) {
	l.log(LevelInfo, message, fields)
}

func (l *Logger) Warn(message string, fields map[string]any) {
	l.log(LevelWarn, message, fields)
}

func (l *Logger) Error(message string, fields map[string]any) {
	l.log(LevelError, message, fields)
}

func (l *Logger) log(level Level, message string, fields map[string]any) {
	if l == nil {
		return
	}

	entry := map[string]any{
		"ts":    time.Now().UTC().Format(time.RFC3339Nano),
		"level": level.String(),
		"msg":   message,
	}
	for key, value := range fields {
		entry[key] = value
	}

	line, err := json.Marshal(entry)
	if err != nil {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.stderr != nil && level <= l.level && l.level != LevelOff {
		_, _ = fmt.Fprintln(l.stderr, string(line))
	}
	if l.file != nil {
		_, _ = fmt.Fprintln(l.file, string(line))
	}
}

func (l Level) String() string {
	switch l {
	case LevelError:
		return "error"
	case LevelWarn:
		return "warn"
	case LevelInfo:
		return "info"
	case LevelDebug:
		return "debug"
	default:
		return "off"
	}
}
