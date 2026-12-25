package a

import "runtime"

var File, Line = func() (string, int) { _, f, l, _ := runtime.Caller(1); return f, l }()
var Files = All(0)

func All(skip int) (out []string) {
	pcs := make([]uintptr, 40)
	n := runtime.Callers(skip, pcs)
	fs := runtime.CallersFrames(pcs[:n])
	for {
		f, more := fs.Next()
		out = append(out, f.Function+" "+f.File)
		if !more {
			return
		}
	}
}
