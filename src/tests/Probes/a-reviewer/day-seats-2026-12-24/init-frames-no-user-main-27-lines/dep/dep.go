// Package dep takes stacks for package main, and one of its own as it initializes.
package dep

import (
	"fmt"
	"runtime"
)

// Base is the last element of a path.
func Base(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}

// Frames names the frames above its caller's caller's skip.
func Frames(skip int) string {
	pc := make([]uintptr, 32)
	n := runtime.Callers(skip+2, pc)
	fs := runtime.CallersFrames(pc[:n])
	out := ""
	for {
		f, more := fs.Next()
		if out != "" {
			out += " < "
		}
		out += fmt.Sprintf("%s@%s:%d", f.Function, Base(f.File), f.Line)
		if !more {
			break
		}
	}
	return out
}

var AtVar = Frames(0)

var AtInit string

func init() { AtInit = Frames(0) }

type Taker struct{ Got string }

func (t *Taker) Take() { t.Got = Frames(0) }

func Call(f func() string) string { return f() }
