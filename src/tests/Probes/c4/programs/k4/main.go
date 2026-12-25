package main

import (
	"fmt"
	"runtime"
)

func trace(skip, size int) (out []string) {
	pcs := make([]uintptr, size)
	n := runtime.Callers(skip, pcs)
	fs := runtime.CallersFrames(pcs[:n])
	for {
		f, more := fs.Next()
		start := 0
		if f.Func != nil {
			_, start = f.Func.FileLine(f.Entry)
		}
		out = append(out, fmt.Sprint(f.Function, " ", f.File[max(0, len(f.File)-15):], ":", f.Line, " ", start, " ", more))
		if !more {
			return
		}
	}
}

var a = trace(0, 20)

func main() {
	for _, l := range a {
		fmt.Println(l)
	}
}
