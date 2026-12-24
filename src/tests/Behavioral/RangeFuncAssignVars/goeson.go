package main

import "fmt"

// `for x = range seq` assigns to a variable of the function. A seq that calls yield again after the loop ended has assigned the
// next value by the time that call panics, since Go assigns before it checks: x, a field, an element, a map entry.
type assigned struct {
	n int
	m map[string]int
}

func goesOn(yield func(int) bool) {
	yield(1)
	yield(2)
	yield(3)
}

func twiceTwo(yield func(int, string) bool) {
	yield(1, "a")
	yield(2, "b")
}

var savedYield func(int) bool

func keepYield(yield func(int) bool) { savedYield = yield; yield(1) }

func swallows(yield func(int) bool) {
	defer func() { recover() }()
	yield(4)
	yield(5)
}

func attempt(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func keyOf(s string) string { fmt.Print(s, " "); return "k" }

func assignsBeforeTheCheck() {
	var x int
	var s string
	t := &assigned{m: map[string]int{}}
	a := []int{0, 0}
	attempt("break", func() {
		for x = range goesOn {
			break
		}
	})
	fmt.Println(x)
	attempt("break define", func() {
		for y := range goesOn {
			x = y * 10
			break
		}
	})
	fmt.Println(x)
	attempt("two", func() {
		for x, s = range twiceTwo {
			break
		}
	})
	fmt.Println(x, s)
	attempt("blank", func() {
		for _, s = range twiceTwo {
			s += "!"
			break
		}
	})
	fmt.Println(s)
	attempt("field", func() {
		for t.n = range goesOn {
			break
		}
	})
	fmt.Println(t.n)
	attempt("map", func() {
		for t.m[keyOf("key")] = range goesOn {
			break
		}
	})
	fmt.Println(t.m)
	attempt("element", func() {
		for a[1] = range goesOn {
			break
		}
	})
	fmt.Println(a)
	attempt("nil target", func() {
		var p *assigned
		for p.n = range goesOn {
			break
		}
	})
	attempt("late", func() {
		for x = range keepYield {
		}
		savedYield(9)
	})
	fmt.Println(x)
	attempt("return", func() {
		func() int {
			for x = range goesOn {
				return 5
			}
			return 0
		}()
	})
	fmt.Println(x)
	attempt("panic in body", func() {
		for x = range swallows {
			panic("body")
		}
	})
	fmt.Println(x)
	attempt("nested", func() {
		var y int
		defer func() { fmt.Println("y", y) }()
	outer:
		for x = range goesOn {
			for y = range goesOn {
				break outer
			}
		}
	})
	fmt.Println(x)
	attempt("goto", func() {
		for x = range goesOn {
			goto end
		}
	end:
	})
	fmt.Println(x)
	attempt("continue", func() {
		for x = range goesOn {
			continue
		}
	})
	fmt.Println(x)
	var i any
	attempt("interface", func() {
		for i = range goesOn {
			break
		}
	})
	fmt.Println(i)
	var e error
	attempt("closure", func() {
		for x = range goesOn {
			e = fmt.Errorf("%d", x)
			if x == 1 {
				break
			}
		}
	})
	fmt.Println(x, e)
}
