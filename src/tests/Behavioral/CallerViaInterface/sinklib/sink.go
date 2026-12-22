package sinklib

import "CallerViaInterface/stacklib"

// Sink is the logr.LogSink shape: the library never calls runtime.Caller itself; the sink does, skipping
// the library's own forwarding frame by a fixed count.
type Sink interface {
	Info(depth int, msg string) string
}

// Logger is the logr.Logger shape: a value type holding the sink, whose methods guard and then forward
// through ONE interface call.
type Logger struct {
	sink  Sink
	depth int
}

func New(s Sink) Logger { return Logger{sink: s} }

func (l Logger) Info(msg string) string {
	if l.sink == nil {
		return "no sink"
	}
	return l.sink.Info(l.depth, msg)
}

func (l Logger) WithCallDepth(d int) Logger {
	l.depth += d
	return l
}

// Emit forwards through a func value instead of an interface.
func Emit(f func(msg string) string, msg string) string { return f(msg) }

// Core is zap's Logger shape: this package has no runtime.Caller user of its own. Info forwards to check,
// which asks another package's Capture to skip both of them.
type Core struct{ skip int }

func (c *Core) check(msg string) string { return msg + " " + stacklib.Capture(c.skip+2) }

func (c *Core) Info(msg string) string { return c.check(msg) }

// Stack and StackSkip are zap's field constructors: the count is taken two calls down, in Capture, and
// skips both of them.
func Stack(key string) string {
	key += ":"
	return StackSkip(key, 1)
}

func StackSkip(key string, skip int) string {
	key += " "
	return key + stacklib.Take(skip+1)
}
