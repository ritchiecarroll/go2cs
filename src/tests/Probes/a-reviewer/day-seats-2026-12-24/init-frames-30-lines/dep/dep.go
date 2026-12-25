// Package dep takes stacks for package main, and one of its own as it initializes.
package dep

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// Frames names the frames above its caller's caller's skip.
func Frames(skip int) string {
	pc := make([]uintptr, 32)
	n := runtime.Callers(skip+2, pc)
	fs := runtime.CallersFrames(pc[:n])
	var out []string
	for {
		f, more := fs.Next()
		out = append(out, fmt.Sprintf("%s@%s:%d", f.Function, filepath.Base(f.File), f.Line))
		if !more {
			break
		}
	}
	return strings.Join(out, " < ")
}

var AtVar = Frames(0)

var AtInit string

func init() { AtInit = Frames(0) }

type Taker struct{ Got string }

func (t *Taker) Take() { t.Got = Frames(0) }

func Call(f func() string) string { return f() }
