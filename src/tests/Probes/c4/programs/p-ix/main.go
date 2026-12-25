package main

import (
	"fmt"
	"runtime"
)

func frames(name string, f func()) {
	defer func() {
		r := recover()
		pcs := make([]uintptr, 32)
		fs := runtime.CallersFrames(pcs[:runtime.Callers(0, pcs)])
		fmt.Print(name, " (", r, "):")
		for {
			fr, more := fs.Next()
			if len(fr.Function) > 5 && fr.Function[:5] == "main." {
				fmt.Print(" ", fr.Function, ":", fr.Line)
			}
			if !more {
				break
			}
		}
		fmt.Println()
	}()
	f()
}

func store(s []int, i int) { s[i] = 1 }

func main() {
	frames("store nil", func() {
		var s []int
		i := 3
		s[i] = 1
	})
	frames("load nil", func() {
		var s []int
		i := 3
		fmt.Println(s[i])
	})
	frames("store in a function", func() { store([]int{1}, 3) })
	frames("map nil", func() {
		var m map[string]int
		m["a"] = 1
	})
	frames("divide", func() {
		a, b := 1, 0
		fmt.Println(a / b)
	})
}
