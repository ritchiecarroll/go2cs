// Package logr is a minimal stand-in for github.com/go-logr/logr, at the same import path: go2cs keys the
// call-depth window on that path and (Logger).WithCallDepth, so the row must reach the API under its real name.
package logr

// LogSink records where it was called from; the depth it is given counts frames above Logger.Info's caller.
type LogSink interface {
	Info(depth int, msg string, keysAndValues ...any)
}

// Logger is a value type holding the sink, as in logr.
type Logger struct {
	sink  LogSink
	depth int
}

func New(sink LogSink) Logger { return Logger{sink: sink} }

// WithCallDepth returns a Logger that reports the frame depth levels above the function calling Info.
func (l Logger) WithCallDepth(depth int) Logger {
	l.depth += depth
	return l
}

func (l Logger) Info(msg string, keysAndValues ...any) {
	if l.sink == nil {
		return
	}
	l.sink.Info(l.depth, msg, keysAndValues...)
}
