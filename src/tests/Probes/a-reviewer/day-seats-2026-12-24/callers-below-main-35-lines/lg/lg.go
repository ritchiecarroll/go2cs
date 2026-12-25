// Package lg finds the caller of its log call the way logrus does with SetReportCaller(true).
package lg

import (
	"fmt"
	"runtime"
	"strings"
)

func pkgOf(f string) string {
	for {
		lastPeriod := strings.LastIndex(f, ".")
		lastSlash := strings.LastIndex(f, "/")
		if lastPeriod > lastSlash {
			f = f[:lastPeriod]
		} else {
			break
		}
	}
	return f
}

func getCaller() *runtime.Frame {
	pcs := make([]uintptr, 25)
	depth := runtime.Callers(1, pcs)
	frames := runtime.CallersFrames(pcs[:depth])
	for f, again := frames.Next(); again; f, again = frames.Next() {
		if pkgOf(f.Function) != "cb1/lg" {
			return &f
		}
	}
	return nil
}

func entry() string {
	c := getCaller()
	if c == nil {
		return "no caller"
	}
	file := c.File
	if i := strings.LastIndex(file, "/"); i >= 0 {
		file = file[i+1:]
	}
	return fmt.Sprintf("func=%s file=%s:%d", c.Function, file, c.Line)
}

// Info answers the line a logger would print.
func Info(msg string) string { return msg + " " + entry() }
