// Package lib holds generic structs, two interfaces and functions that hand a skip count on.
package lib

import (
	"fmt"
	"path/filepath"
	"runtime"
)

type Agg interface{ Kind() string }

type Conn interface{ Read() string }

type Sum[N any] struct{ V N }

func (s Sum[N]) Kind() string { return fmt.Sprintf("sum %T %v", s.V, s.V) }

type Pair[A, B any] struct {
	First  A
	Second B
}

func (p Pair[A, B]) Kind() string { return fmt.Sprintf("pair %T %T %v %v", p.First, p.Second, p.First, p.Second) }

type Ptr[N any] struct{ V N }

func (p *Ptr[N]) Kind() string { return fmt.Sprintf("ptr %T %v", p.V, p.V) }

func Capture(skip int) string {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return "???"
	}
	name := runtime.FuncForPC(pc).Name()
	return fmt.Sprint(filepath.Base(name), " ", filepath.Base(file), ":", line)
}

func Take(skip int) string {
	frame := Capture(skip + 1)
	if frame == "???" {
		return "no frame"
	}
	return frame
}

func Deep(skip int) string { return Take(skip + 1) }

func Fixed() string { return Take(0) }

func Twice(skip int) string { return Take(skip+1) + " | " + Capture(skip+1) }

func Cond(skip int, deep bool) string {
	if deep {
		return Deep(skip + 1)
	}
	return Capture(skip + 1)
}

func Loop(skip, n int) string {
	if n == 0 {
		return Capture(skip + 1)
	}
	return Loop(skip+1, n-1)
}

type Logger struct{ Skip int }

func (l Logger) Where() string { return Take(l.Skip + 1) }

func (l *Logger) At(extra int) string { return Deep(l.Skip + extra + 1) }

func Via(f func(int) string, skip int) string { return f(skip + 1) }

func Same(skip int) string { return Take(skip) }
