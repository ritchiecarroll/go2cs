// Package lib has log helpers that take how many frames to skip, and count their own with a sum.
package lib

import (
	"fmt"
	"path"
	"runtime"
)

func name(pc uintptr, file string, line int) string {
	return fmt.Sprintf("%s %s:%d", runtime.FuncForPC(pc).Name(), path.Base(file), line)
}

// Where names the function skip frames above its caller.
func Where(skip int) string {
	pc, file, line, _ := runtime.Caller(skip + 1)
	return name(pc, file, line)
}

// Above hands its skip on, one frame further.
func Above(skip int) string {
	s := Where(skip + 1)
	return s
}

// Trace asks runtime.Callers.
func Trace(skip int) string {
	pcs := make([]uintptr, 1)
	n := runtime.Callers(2+skip, pcs)
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	return name(frame.PC, frame.File, frame.Line)
}

// Own has small functions of this package between the helper and the caller.
func Own() string   { s := Where(1); return s }
func Own2() string  { s := own(); return s }
func own() string   { s := Where(2); return s }
func OwnUp() string { s := Above(1); return s }

// Logger keeps its depth in a field.
type Logger struct{ Depth int }

func (l *Logger) output() string {
	pc, file, line, _ := runtime.Caller(l.Depth + 2)
	return name(pc, file, line)
}

func (l *Logger) Info() string  { s := l.output(); return s }
func (l *Logger) Print() string { s := l.Info(); return s }

// Valuer is go-kit's log.Caller: the depth is a variable of the function around the literal.
func Valuer(depth int) func() string {
	return func() string {
		pc, file, line, _ := runtime.Caller(depth)
		return name(pc, file, line)
	}
}
