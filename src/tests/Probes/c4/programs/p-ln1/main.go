package main

import (
	"fmt"
	"runtime"
)

type A interface{ A() }
type Impl struct{ n int }

func (i *Impl) A() { fmt.Println(i.n) }

func lines(name string, f func()) {
	defer func() {
		r := recover()
		pcs := make([]uintptr, 32)
		frames := runtime.CallersFrames(pcs[:runtime.Callers(0, pcs)])
		for {
			fr, more := frames.Next()
			if len(fr.Function) > 9 && fr.Function[:9] == "main.main" {
				fmt.Println(name, fr.Function, fr.Line, r)
				break
			}
			if !more {
				break
			}
		}
	}()
	f()
}

func main() {
	lines("first statement after var", func() {
		var v A
		v.A()
		v = &Impl{}
	})
	lines("after a call", func() {
		var v A
		fmt.Println("x")
		v.A()
		v = &Impl{}
	})
	lines("pointer", func() {
		var p *Impl
		fmt.Println(p.n)
	})
	lines("two lines", func() {
		var v A
		v.
			A()
	})
	lines("index", func() {
		var s []int
		i := 3
		s[i] = 1
	})
	lines("panic", func() {
		x := 1
		_ = x
		panic("p")
	})
}
