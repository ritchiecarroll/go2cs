package main

import (
	"fmt"
	"iter"
)

type T struct {
	n int
	m map[string]int
}

func bad(yield func(int) bool) {
	yield(1)
	yield(2)
	yield(3)
}

func bad2(yield func(int, string) bool) {
	yield(1, "a")
	yield(2, "b")
}

func bad0(yield func() bool) { yield(); yield() }

var saved func(int) bool

func keep(yield func(int) bool) { saved = yield; yield(1) }

func swallow(yield func(int) bool) {
	defer func() { recover() }()
	yield(4)
	yield(5)
}

func try(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func side(s string) string { fmt.Print(s, " "); return "k" }

func main() {
	var x int
	var s string
	t := &T{m: map[string]int{}}
	a := []int{0, 0}
	try("break", func() {
		for x = range bad {
			break
		}
	})
	fmt.Println(x)
	try("break define", func() {
		for y := range bad {
			x = y * 10
			break
		}
	})
	fmt.Println(x)
	try("two", func() {
		for x, s = range bad2 {
			break
		}
	})
	fmt.Println(x, s)
	try("blank", func() {
		for _, s = range bad2 {
			s += "!"
			break
		}
	})
	fmt.Println(s)
	try("field", func() {
		for t.n = range bad {
			break
		}
	})
	fmt.Println(t.n)
	try("map", func() {
		for t.m[side("key")] = range bad {
			break
		}
	})
	fmt.Println(t.m)
	try("element", func() {
		for a[1] = range bad {
			break
		}
	})
	fmt.Println(a)
	try("nil target", func() {
		var p *T
		for p.n = range bad {
			break
		}
	})
	try("late", func() {
		for x = range keep {
		}
		saved(9)
	})
	fmt.Println(x)
	try("return", func() {
		func() int {
			for x = range bad {
				return 5
			}
			return 0
		}()
	})
	fmt.Println(x)
	try("panic in body", func() {
		for x = range swallow {
			panic("body")
		}
	})
	fmt.Println(x)
	try("nested", func() {
		var y int
		defer func() { fmt.Println("y", y) }()
	outer:
		for x = range bad {
			for y = range bad {
				break outer
			}
		}
	})
	fmt.Println(x)
	try("goto", func() {
		for x = range bad {
			goto end
		}
	end:
	})
	fmt.Println(x)
	try("continue", func() {
		for x = range bad {
			continue
		}
	})
	fmt.Println(x)
	try("defer", func() {
		for x = range bad {
			defer fmt.Println("deferred", x)
			break
		}
	})
	fmt.Println(x)
	next, stop := iter.Pull(iter.Seq[int](bad))
	x, _ = next()
	stop()
	fmt.Println(x)
	var i any
	try("interface", func() {
		for i = range bad {
			break
		}
	})
	fmt.Println(i)
	var e error
	try("closure", func() {
		for x = range bad {
			e = fmt.Errorf("%d", x)
			if x == 1 {
				break
			}
		}
	})
	fmt.Println(x, e)
}
