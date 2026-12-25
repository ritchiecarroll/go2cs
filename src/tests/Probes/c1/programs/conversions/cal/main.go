package main

import (
	"fmt"
	"runtime"
)

func stack(skip, depth int) (out []string, n int) {
	pcs := make([]uintptr, depth)
	n = runtime.Callers(skip+2, pcs)
	pcs = pcs[:n]
	frames := runtime.CallersFrames(pcs)
	for f, more := frames.Next(); more; f, more = frames.Next() {
		out = append(out, f.Function)
	}
	return
}

func new2() ([]string, int) { return stack(2, 8) }
func new1() ([]string, int) { return stack(1, 8) }

func main() {
	fmt.Println(new1())
	fmt.Println(new2())
	fmt.Println(stack(0, 8))
}
