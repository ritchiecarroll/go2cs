// Frames a recovery handler reads after a panic has passed deferring functions (rows 493, 539).
package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
)

func run(label string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "| STOPPED:", r)
		}
	}()
	f()
}

func frames(skip int) string {
	pcs := make([]uintptr, 300)
	n := runtime.Callers(skip, pcs)
	fr := runtime.CallersFrames(pcs[:n])
	s := fmt.Sprint(n, ":")
	for {
		f, more := fr.Next()
		s += fmt.Sprintf(" %s:%d", f.Function, f.Line)
		if !more {
			break
		}
	}
	return s
}

func count(b []byte, sub string) int {
	n := 0
	for i := 0; i+len(sub) <= len(b); i++ {
		if string(b[i:i+len(sub)]) == sub {
			n++
		}
	}
	return n
}

func nop() {}

func rec1(n int) {
	defer nop()
	if n == 0 {
		panic("b1")
	}
	rec1(n - 1)
}

func top(f func()) (out string) {
	defer func() {
		r := recover()
		out = fmt.Sprint(r, " | ", frames(0))
	}()
	f()
	return
}

func rec2(n int) {
	defer func() {
		if r := recover(); r != nil {
			panic(r)
		}
	}()
	if n == 0 {
		panic("b2")
	}
	rec2(n - 1)
}

func rec2b(n int) {
	defer func() {
		if r := recover(); r != nil {
			panic(fmt.Sprint(r, "+"))
		}
	}()
	if n == 0 {
		panic("b2b")
	}
	rec2b(n - 1)
}

func rec3(n int) {
	defer func() {
		panic(fmt.Sprintf("d%d", n))
	}()
	if n == 0 {
		panic("b3")
	}
	rec3(n - 1)
}

func rec4(n int, log *[]string) {
	defer func() {
		if n%10 == 0 {
			*log = append(*log, frames(0))
		}
	}()
	if n == 0 {
		panic("b4")
	}
	rec4(n-1, log)
}

func seq(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := 0; i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func rec6(n int) {
	defer nop()
	for i := range seq(2) {
		if i == 1 {
			if n == 0 {
				panic("b6")
			}
			rec6(n - 1)
		}
	}
}

func rec7a(n int) {
	if n%2 == 0 {
		defer nop()
	}
	if n == 0 {
		panic("b7a")
	}
	rec7a(n - 1)
}

func rec7f(n int) {
	defer nop()
	if n == 0 {
		panic("b7")
	}
	rec7g(n - 1)
}

func rec7g(n int) {
	if n == 0 {
		panic("b7g")
	}
	rec7f(n - 1)
}

func rec8(n int, m map[string]int) {
	defer nop()
	if n == 0 {
		m["a"] = 1
	}
	rec8(n-1, m)
}

func rec8b(n int, s []int) int {
	defer nop()
	if n == 0 {
		return s[n+5]
	}
	return rec8b(n-1, s) + 1
}

type node struct{ depth int }

func (p *node) walk(n int) {
	defer p.done()
	if n == 0 {
		panic("b12")
	}
	p.walk(n - 1)
}

func (p *node) done() { p.depth++ }

func inner14() {
	defer func() { recover() }()
	rec1(6)
}

func rec14(n int) {
	defer inner14()
	if n == 0 {
		panic("b14")
	}
	rec14(n - 1)
}

func d15() {
	defer nop()
	panic("d15")
}

func rec15(n int) {
	defer d15()
	if n == 0 {
		panic("b15")
	}
	rec15(n - 1)
}

func rec16(n int, log *[]string) {
	defer func() {
		*log = append(*log, frames(0))
	}()
	if n == 0 {
		panic("b16")
	}
	rec16(n-1, log)
}

func rec17(n int) {
	defer nop()
	defer nop()
	defer func() {
		defer nop()
	}()
	if n == 0 {
		var p *node
		p.depth++
	}
	rec17(n - 1)
}

func main() {
	run("01 deep, every level defers", func() { fmt.Println("01", top(func() { rec1(30) })) })
	run("02 recover and panic again", func() { fmt.Println("02", top(func() { rec2(6) })) })
	run("03 recover and panic a new value", func() { fmt.Println("03", top(func() { rec2b(6) })) })
	run("04 a panic in each deferred call", func() { fmt.Println("04", top(func() { rec3(5) })) })
	run("05 Callers in a deferred call on the way", func() {
		var log []string
		fmt.Println("05", top(func() { rec4(30, &log) }))
		for i, l := range log {
			fmt.Println("05", i, l)
		}
	})
	run("06 two goroutines", func() {
		a, b := make(chan string), make(chan string)
		go func() { a <- top(func() { rec1(12) }) }()
		go func() { b <- top(func() { rec2(4) }) }()
		fmt.Println("06 a", <-a)
		fmt.Println("06 b", <-b)
	})
	run("07 range over func at each level", func() { fmt.Println("07", top(func() { rec6(5) })) })
	run("08 a conditional defer", func() { fmt.Println("08", top(func() { rec7a(9) })) })
	run("09 every other function defers", func() { fmt.Println("09", top(func() { rec7f(8) })) })
	run("10 every other function defers, odd", func() { fmt.Println("10", top(func() { rec7f(9) })) })
	run("11 nil map write at the bottom", func() { fmt.Println("11", top(func() { rec8(7, nil) })) })
	run("12 index out of range at the bottom", func() { fmt.Println("12", top(func() { rec8b(7, []int{1}) })) })
	run("13 method, deferred method value", func() {
		p := &node{}
		fmt.Println("13", top(func() { p.walk(8) }), p.depth)
	})
	run("14 a deferred call that panics deep and recovers", func() { fmt.Println("14", top(func() { rec14(4) })) })
	run("15 a deferred function that defers and panics", func() { fmt.Println("15", top(func() { rec15(4) })) })
	run("16 Callers in every deferred call", func() {
		var log []string
		fmt.Println("16", top(func() { rec16(5, &log) }))
		for i, l := range log {
			fmt.Println("16", i, l)
		}
	})
	run("17 three defers a level, nil dereference", func() { fmt.Println("17", top(func() { rec17(6) })) })
	run("18 after a recovered deep panic, a new one", func() {
		fmt.Println("18 first", top(func() { rec1(20) }))
		fmt.Println("18 second", top(func() { rec1(3) }))
	})
	run("19 debug.Stack in the handler", func() {
		var st []byte
		func() {
			defer func() {
				recover()
				st = debug.Stack()
			}()
			rec1(25)
		}()
		fmt.Println("19 rec1:", count(st, "main.rec1("), "panic:", count(st, "panic("), "lines:", count(st, "\n"))
	})
	run("20 deep 3000", func() {
		var n int
		func() {
			defer func() {
				recover()
				pcs := make([]uintptr, 10000)
				n = runtime.Callers(0, pcs)
			}()
			rec1(3000)
		}()
		fmt.Println("20", n)
	})
}
