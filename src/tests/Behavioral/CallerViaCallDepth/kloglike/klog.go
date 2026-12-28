// Package kloglike has klog's shape: small Verbose methods that hand a depth to infoS, which adds its own two
// frames and passes the sum to logr's WithCallDepth. No function here calls runtime.Caller.
package kloglike

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/go-logr/logr"
)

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

// Handler is a function that logs an error; Handlers are the ones Report runs.
type Handler func(logger logr.Logger, msg string, keysAndValues ...any)

var Handlers = []Handler{logHandler}

func logHandler(logger logr.Logger, msg string, keysAndValues ...any) {
	logger.WithCallDepth(3).Info(msg, keysAndValues...)
}

func runHandlers(logger logr.Logger, msg string, keysAndValues ...any) {
	for _, fn := range Handlers {
		fn(logger, msg, keysAndValues...)
	}
}

// Report reaches logHandler through a function value: no call names it.
func Report(logger logr.Logger, msg string, keysAndValues ...any) {
	runHandlers(logger, msg, keysAndValues...)
}

type writer interface {
	write(logger logr.Logger, msg string, keysAndValues ...any)
}

type infoWriter struct{}

func (infoWriter) write(logger logr.Logger, msg string, keysAndValues ...any) {
	logger.WithCallDepth(3).Info(msg, keysAndValues...)
}

var writers = []writer{infoWriter{}}

func runWriters(logger logr.Logger, msg string, keysAndValues ...any) {
	for _, w := range writers {
		w.write(logger, msg, keysAndValues...)
	}
}

// Dispatch reaches write through an interface.
func Dispatch(logger logr.Logger, msg string, keysAndValues ...any) {
	runWriters(logger, msg, keysAndValues...)
}

// literals is a list as Handlers is, of a func literal. No declared function has its signature.
var literals = []func(logger logr.Logger, msg string, value int){func(logger logr.Logger, msg string, value int) {
	logger.WithCallDepth(3).Info(msg, "k", value)
}}

func runLiterals(logger logr.Logger, msg string, value int) {
	for _, fn := range literals {
		fn(logger, msg, value)
	}
}

func ReportLiteral(logger logr.Logger, msg string, value int) {
	runLiterals(logger, msg, value)
}

// skip is a variable, as in klog's text logger, so no constant says how many frames a locator counts.
var skip = 3

var locators = []func(msg string) string{func(msg string) string {
	_, file, line, _ := runtime.Caller(skip)
	return fmt.Sprintf("%s %s:%d", msg, filepath.Base(file), line)
}}

func runLocators(msg string) (found string) {
	for _, fn := range locators {
		found = fn(msg)
	}
	return found
}

// Locate names its caller's line.
func Locate(msg string) string {
	return runLocators(msg)
}
