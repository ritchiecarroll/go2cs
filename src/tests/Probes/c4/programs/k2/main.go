package main

import (
	"fmt"
	"runtime"
	"strings"
)

type T struct{ n int }

func (T) where() []string { return where() }

func where() (out []string) {
	pcs := make([]uintptr, 20)
	n := runtime.Callers(0, pcs)
	fs := runtime.CallersFrames(pcs[:n])
	for {
		f, more := fs.Next()
		if !strings.HasPrefix(f.Function, "runtime.") || f.Function == "runtime.Callers" || strings.HasPrefix(f.Function, "runtime.doInit") || f.Function == "runtime.main" {
			out = append(out, f.Function)
		}
		if !more {
			break
		}
	}
	return
}

var V = where()
var W = func() []string { return where() }()
var X = T{}.where()

var fromInit []string

func init() { fromInit = where() }

func main() {
	fmt.Println(V)
	fmt.Println(W)
	fmt.Println(X)
	fmt.Println(fromInit)
	fmt.Println(where())
}
