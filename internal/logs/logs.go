package logs

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARNING
	ERROR
	CRITICAL
)

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	case CRITICAL:
		return "CRITICAL"
	default:
		return "INFO"
	}
}

func ParseLevel(s string) Level {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DEBUG":
		return DEBUG
	case "INFO":
		return INFO
	case "WARN", "WARNING":
		return WARNING
	case "ERROR":
		return ERROR
	case "CRITICAL", "FATAL":
		return CRITICAL
	default:
		return INFO
	}
}

type Logger struct {
	mu    sync.Mutex
	level Level
	l     *log.Logger
	name  string
}

func New(name string, out io.Writer, level Level) *Logger {
	if out == nil {
		out = os.Stdout
	}
	return &Logger{
		level: level,
		l:     log.New(out, "", log.LstdFlags),
		name:  name,
	}
}

var defaultLogger = New("metagpt", os.Stdout, ParseLevel(os.Getenv("METAGPT_LOG_LEVEL")))

func Default() *Logger { return defaultLogger }

func SetLevel(level Level) { defaultLogger.SetLevel(level) }
func (lg *Logger) SetLevel(level Level) {
	lg.mu.Lock()
	defer lg.mu.Unlock()
	lg.level = level
}

func (lg *Logger) Enabled(level Level) bool {
	lg.mu.Lock()
	defer lg.mu.Unlock()
	return level >= lg.level
}

func (lg *Logger) logf(level Level, format string, args ...any) {
	if !lg.Enabled(level) {
		return
	}
	prefix := level.String()
	if lg.name != "" {
		prefix = prefix + " " + lg.name
	}
	msg := fmt.Sprintf(format, args...)
	lg.l.Printf("[%s] %s", prefix, msg)
}

func (lg *Logger) Debug(format string, args ...any)    { lg.logf(DEBUG, format, args...) }
func (lg *Logger) Info(format string, args ...any)     { lg.logf(INFO, format, args...) }
func (lg *Logger) Warning(format string, args ...any)  { lg.logf(WARNING, format, args...) }
func (lg *Logger) Warn(format string, args ...any)     { lg.logf(WARNING, format, args...) }
func (lg *Logger) Error(format string, args ...any)    { lg.logf(ERROR, format, args...) }
func (lg *Logger) Critical(format string, args ...any) { lg.logf(CRITICAL, format, args...) }

func Debug(format string, args ...any)    { defaultLogger.Debug(format, args...) }
func Info(format string, args ...any)     { defaultLogger.Info(format, args...) }
func Warning(format string, args ...any)  { defaultLogger.Warning(format, args...) }
func Warn(format string, args ...any)     { defaultLogger.Warn(format, args...) }
func Error(format string, args ...any)    { defaultLogger.Error(format, args...) }
func Critical(format string, args ...any) { defaultLogger.Critical(format, args...) }

// DefineLogLevel configures default logger level, mirroring MetaGPT's define_log_level.
func DefineLogLevel(level string) { SetLevel(ParseLevel(level)) }

// GetLogger returns a named logger sharing default level/output style.
func GetLogger(name string) *Logger {
	return New(name, os.Stdout, defaultLogger.level)
}
