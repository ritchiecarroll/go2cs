package main

import "fmt"

type L struct{ a, b int }
type W struct{ in L }

var pk = L{1, 2}

func setP() int { pk.a = 9; return 1 }

func two(v any, n int) any { return fmt.Sprint(v, n) }
func typed(v L, n int) any { return fmt.Sprint(v, n) }
func ret() (any, int) {
	l := L{1, 2}
	set := func() int { l.a = 9; return 1 }
	return l, set()
}

func main() {
	l := L{1, 2}
	set := func() int { l.a = 9; return 1 }
	fmt.Println("println", l, set())
	l = L{1, 2}
	fmt.Println("two", two(l, set()))
	l = L{1, 2}
	fmt.Println("typed", typed(l, set()))
	a := [2]int{1, 2}
	seta := func() int { a[0] = 9; return 1 }
	fmt.Println("array", a, seta())
	n := 1
	setn := func() int { n = 9; return 1 }
	fmt.Println("int", n, setn())
	s := "a"
	sets := func() int { s = "z"; return 1 }
	fmt.Println("string", s, sets())
	w := W{L{1, 2}}
	setw := func() int { w.in.a = 9; return 1 }
	fmt.Println("field", w.in, setw())
	p := &L{1, 2}
	setp := func() int { p.a = 9; return 1 }
	fmt.Println("deref", *p, setp())
	fmt.Println("pkg", pk, setP())
	sl := []L{{1, 2}}
	setsl := func() int { sl[0].a = 9; return 1 }
	fmt.Println("elem", sl[0], setsl())
	v, k := ret()
	fmt.Println("ret", v, k)
	l = L{1, 2}
	x := []any{l, set()}
	fmt.Println("lit", x)
	l = L{1, 2}
	m := append([]any{}, l, set())
	fmt.Println("append", m)
}
