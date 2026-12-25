package main

import "fmt"

type L struct{ a, b int }
type key struct {
	g int
	s string
}
type S struct{ g int }

func (s *S) poke() int { s.g = 9; return 1 }
func (l *L) set() int  { l.a = 9; return 1 }
func param(l L)        { set := func() int { l.a = 9; return 1 }; fmt.Println("param", l, set()) }
func ret() (any, int)  { l := L{1, 2}; set := func() int { l.a = 9; return 1 }; return l, set() }

var g = L{1, 2}

func setG() int { g.a = 9; return 1 }

func main() {
	l := L{1, 2}
	set := func() int { l.a = 9; return 1 }
	fmt.Println("struct", l, set())
	l = L{1, 2}
	fmt.Println("slice", []any{l, set()})
	l = L{1, 2}
	fmt.Println("append", append([]any{}, l, set()))
	fmt.Println(ret())
	l = L{1, 2}
	c := l
	fmt.Println("copy first", c, set())
	b := true
	setB := func() int { b = false; return 1 }
	fmt.Println("bool", b, setB())
	var mm map[string]int
	setM := func() int { mm = map[string]int{"x": 1}; return 1 }
	fmt.Println("map", mm, setM())
	x, y := 1, 2
	p := &x
	setP := func() int { p = &y; return 1 }
	q := []any{p, setP()}
	fmt.Println("pointer", *q[0].(*int))
	m := map[key]int{{0, "a"}: 10, {9, "a"}: 90}
	k := key{0, "a"}
	setK := func() int { k.g = 9; return 1 }
	fmt.Println("struct key", m[k]+setK())
	k = key{0, "a"}
	o := key{0, "a"}
	eq, n := false, 0
	eq, n = k == o, setK()
	fmt.Println("compare", eq, n)
	s := &S{}
	fmt.Println("key literal", m[key{s.g, "a"}]+s.poke())
	n = 1
	setN := func() int { n = 9; return 1 }
	fmt.Println("int", n, setN())
	t := "a"
	setT := func() int { t = "z"; return 1 }
	fmt.Println("string", t, setT())
	fmt.Println("global", g, setG())
	{
		l := L{1, 2}
		fmt.Println("method", l, l.set())
	}
	{
		l := L{1, 2}
		px := &l
		set := func() int { px.a = 9; return 1 }
		fmt.Println("through pointer", l, set())
	}
	param(L{1, 2})
	u := "ab"
	setU := func() int { u = "zz"; return 1 }
	fmt.Println("byte append", append([]any{}, u[0], setU()))
	u = "ab"
	fmt.Println(func() (any, any) { return u[0], setU() }())
}
