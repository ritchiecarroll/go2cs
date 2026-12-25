package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

type H interface{ Serve(k int) }
type HF func(k int)

func (f HF) Serve(k int) { f(k) }

func printed(s string) {
	for _, l := range strings.Split(string(debug.Stack()), "\n") {
		if strings.HasPrefix(l, "panic") || strings.HasPrefix(l, "main.") {
			s += " " + l[:strings.LastIndex(l, "(")]
		}
	}
	fmt.Println(s)
}

func outer(next H) H {
	return HF(func(k int) {
		defer func() {
			if v := recover(); v != nil {
				printed("outer")
			}
		}()
		next.Serve(k)
	})
}

func inner(next H) H {
	return HF(func(k int) {
		defer func() {
			if v := recover(); v != nil {
				printed("inner")
				panic(v)
			}
		}()
		next.Serve(k)
	})
}

func inner2(next H) H {
	return HF(func(k int) {
		defer func() {
			if v := recover(); v != nil {
				pcs := make([]uintptr, 32)
				fr := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
				for {
					f, more := fr.Next()
					if strings.HasPrefix(f.Function, "main.") {
						break
					}
					if !more {
						break
					}
				}
				panic(v)
			}
		}()
		next.Serve(k)
	})
}

func inner3(next H) H {
	return HF(func(k int) {
		defer func() {
			if v := recover(); v != nil {
				fmt.Println("value", v)
				panic(v)
			}
		}()
		next.Serve(k)
	})
}

func main() {
	last := HF(func(k int) { fmt.Println([]int{1}[k]) })
	outer(inner(last)).Serve(4)
	outer(inner2(last)).Serve(4)
	outer(inner3(last)).Serve(4)
	outer(inner3(inner(last))).Serve(4)
	func() {
		defer func() { recover(); printed("main") }()
		inner3(last).Serve(5)
	}()
}
