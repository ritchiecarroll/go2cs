package main

import (
	"fmt"
	"runtime"
)

func names() (out []string) {
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		f, more := fr.Next()
		out = append(out, fmt.Sprint(f.Function, ":", f.Line))
		if !more {
			return
		}
	}
}

func rec(d int) (got []string) {
	defer func() {
		if d == 1 {
			recover()
			got = names()
		}
	}()
	if d == 0 {
		panic("deep")
	}
	return rec(d - 1)
}

func main() { fmt.Println(rec(1)); fmt.Println(rec(3)) }
