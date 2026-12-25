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

// Stored holds a logger whose depth another function set.
type Stored struct {
	on bool
	l  logr.Logger
}

func NewStored(logger logr.Logger) *Stored { return &Stored{on: true, l: logger.WithCallDepth(1)} }

// Log's frame is the one the stored depth skips.
func (s *Stored) Log(msg string, keysAndValues ...any) {
	if s.on {
		s.l.Info(msg, keysAndValues...)
	}
}

func emit(logger logr.Logger, msg string) {
	if on {
		logger.Info(msg)
	}
}

// Passed sets the depth and hands the logger on: emit and Passed are skipped.
func Passed(logger logr.Logger, msg string) {
	if on {
		emit(logger.WithCallDepth(2), msg)
	}
}

// Sub passes p - k.
func Sub(logger logr.Logger, depth int, msg string) {
	if on {
		infoS(logger, depth-1, msg)
	}
}

// Outer hands Sub a constant 2: Sub and Outer are skipped.
func Outer(logger logr.Logger, msg string) {
	if on {
		Sub(logger, 2, msg)
	}
}

// KPlus passes k + p.
func KPlus(logger logr.Logger, depth int, msg string) {
	if on {
		infoS(logger, 1+depth, msg)
	}
}

// Local takes the depth from a local variable.
func Local(logger logr.Logger, msg string) {
	d := 1
	if on {
		logger.WithCallDepth(d).Info(msg)
	}
}

const helperDepth = 1

// Const takes the depth from a named constant.
func Const(logger logr.Logger, msg string) {
	if on {
		logger.WithCallDepth(helperDepth).Info(msg)
	}
}

// Gen is a generic carrier.
func Gen[T any](logger logr.Logger, depth int, v T) {
	if on {
		logger.WithCallDepth(depth+1).Info("gen", v)
	}
}

// Emb embeds the logger: WithCallDepth is promoted.
type Emb struct{ logr.Logger }

func (e Emb) Say(msg string) {
	if on {
		e.WithCallDepth(1).Info(msg)
	}
}

// Two carries the depth in either of two parameters.
func Two(logger logr.Logger, a int, b int, msg string) {
	if a > b {
		infoS(logger, a, msg)
	} else {
		infoS(logger, b, msg)
	}
}
