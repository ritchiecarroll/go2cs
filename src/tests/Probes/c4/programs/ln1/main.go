package main

import (
	"fmt"
	"runtime"
)

func show(s string) {
	pcs := make([]uintptr, 64)
	fr := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	for {
		f, more := fr.Next()
		s += fmt.Sprint(" ", f.Function, ":", f.Line)
		if !more {
			break
		}
	}
	fmt.Println(s)
}

type S struct{ n int }

func use(s *S) { s.n++ }

func a() {
	s := &S{}
	func() {
		defer func() {}()
		use(s)
		show("captured")
	}()
}

func b() {
	s := &S{}
	func() {
		use(s)
		show("captured, no defer")
	}()
	use(s)
}

func c() {
	s := &S{}
	use(s)
	func() {
		defer func() { recover() }()
		defer show("deferred")
		defer func() {}()
		use(s)
	}()
}

func main() {
	a()
	b()
	c()
}
