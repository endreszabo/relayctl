package relay

// Logger interface for logging relay operations.
//
// The Logger interface provides a flexible way to handle logging output.
// You can implement this interface to:
// - Integrate with your favorite logging library (logrus, zap, etc.)
// - Add structured logging with context
// - Redirect logs to files, services, or monitoring systems
// - Completely disable logging by using NoOpLogger
type Logger interface {
	// Debug logs a debug message with optional arguments.
	// Use this for detailed debugging information that may be noisy in production.
	Debug(msg string, args ...any)

	// Info logs an informational message with optional arguments.
	// Use this for general information about relay operations.
	Info(msg string, args ...any)

	// Error logs an error message with optional arguments.
	// Use this for error conditions and failures.
	Error(msg string, args ...any)
}

// NoOpLogger is a Logger that discards all log messages.
// Use this to disable logging entirely.
type NoOpLogger struct{}

// Debug is a no-op implementation.
func (l *NoOpLogger) Debug(msg string, args ...any) {}

// Info is a no-op implementation.
func (l *NoOpLogger) Info(msg string, args ...any) {}

// Error is a no-op implementation.
func (l *NoOpLogger) Error(msg string, args ...any) {}
