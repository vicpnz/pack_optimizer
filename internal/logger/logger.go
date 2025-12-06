package logger

import (
	"fmt"
	"time"
)

var enabled = true

// Init initializes the logger with configuration
func Init(logEnabled bool) {
	enabled = logEnabled
}

// Info logs an informational message
func Info(format string, args ...interface{}) {
	if !enabled {
		return
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[INFO]  %s | %s\n", timestamp, fmt.Sprintf(format, args...))
}

// Error logs an error message (always shown, even if logging disabled)
func Error(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[ERROR] %s | %s\n", timestamp, fmt.Sprintf(format, args...))
}

// Debug logs a debug message
func Debug(format string, args ...interface{}) {
	if !enabled {
		return
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[DEBUG] %s | %s\n", timestamp, fmt.Sprintf(format, args...))
}

// IsEnabled returns whether logging is enabled
func IsEnabled() bool {
	return enabled
}
