package a

import "runtime"

var X = f()

func f() (out []string) {
	pcs := make([]uintptr, 20)
	n := runtime.Callers(1, pcs)
	fs := runtime.CallersFrames(pcs[:n])
	for {
		f, more := fs.Next()
		out = append(out, f.Function)
		if !more {
			return
		}
	}
}
