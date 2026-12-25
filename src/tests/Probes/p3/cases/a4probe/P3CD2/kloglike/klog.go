// Package kloglike has klog's shape: small Verbose methods that hand a depth to infoS, which adds its own two
// frames and passes the sum to logr's WithCallDepth. No function here calls runtime.Caller.
package kloglike

import "github.com/go-logr/logr"

type Verbose struct {
	enabled bool
	logger  logr.Logger
}

func V(logger logr.Logger) Verbose { return Verbose{enabled: true, logger: logger} }

func infoS(logger logr.Logger, depth int, msg string, keysAndValues ...any) {
	if msg == "" {
		return
	}
	logger.WithCallDepth(depth+2).Info(msg, keysAndValues...)
}

// InfoS hands infoS a constant 0: infoS's +2 counts InfoS's own frame.
func (v Verbose) InfoS(msg string, keysAndValues ...any) {
	if v.enabled {
		infoS(v.logger, 0, msg, keysAndValues...)
	}
}

// InfoSDepth hands infoS its own depth parameter: whatever the depth, InfoSDepth's frame is counted.
func (v Verbose) InfoSDepth(depth int, msg string, keysAndValues ...any) {
	if v.enabled {
		infoS(v.logger, depth, msg, keysAndValues...)
	}
}

// Helper calls WithCallDepth with a constant: its own frame is the one skipped.
func Helper(logger logr.Logger, msg string, keysAndValues ...any) {
	logger.WithCallDepth(1).Info(msg, keysAndValues...)
}

// Ping and Pong hand the depth to each other: the carrier chain cycles.
func Ping(logger logr.Logger, depth int, n int, msg string) {
	if n > 0 {
		Pong(logger, depth+1, n-1, msg)
		return
	}
	infoS(logger, depth, msg)
}

func Pong(logger logr.Logger, depth int, n int, msg string) {
	if n > 0 {
		Ping(logger, depth+1, n-1, msg)
		return
	}
	infoS(logger, depth, msg)
}

var on = true

// Deep skips its own frame and one above it.
func Deep(logger logr.Logger, msg string) {
	if on {
		logger.WithCallDepth(2).Info(msg)
	}
}

// ViaDeep is the frame above Deep.
func ViaDeep(logger logr.Logger, msg string) {
	if on {
		Deep(logger, msg)
	}
}

// SameFunc keeps the logger in a local variable and logs later in the same function.
func SameFunc(logger logr.Logger, msg string) {
	l := logger.WithCallDepth(1)
	if on {
		l.Info(msg)
	}
}
