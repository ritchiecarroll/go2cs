package main

import "fmt"

type key struct {
	g int
	s string
}
type S struct{ g int }

func (s *S) poke() int { s.g = 9; return 1 }

type pt struct{ a, b int }

var pg = pt{1, 1}

func bg() int { pg.a = 9; return 1 }

//go:noinline
func bn() int { pg.a = 9; return 1 }

func parm(l pt) (any, int) { set := func() int { l.a = 9; return 1 }; return l, set() }

func main() {
	m := map[key]int{{0, "a"}: 10, {9, "a"}: 90}
	s := &S{}
	fmt.Println(m[key{s.g, "a"}] + s.poke())
	s2 := S{}
	fmt.Println(m[key{s2.g, "a"}] + s2.poke())
	k := key{0, "a"}
	setK := func() int { k.g = 9; return 1 }
	fmt.Println(m[k] + setK())
	k = key{0, "a"}
	x := m[k] + setK()
	fmt.Println(x)
	k = key{0, "a"}
	l := key{0, "a"}
	b := k == l
	n := setK()
	fmt.Println(b, n)
	k = key{0, "a"}
	var eq bool
	eq, n = k == l, setK()
	fmt.Println(eq, n)
	k = key{0, "a"}
	eq, n = any(l) == k, setK()
	fmt.Println(eq, n)
	fmt.Println(map[string]any{"x": pg, "b": bg()})
	pg = pt{1, 1}
	fmt.Println(map[string]any{"x": pg, "b": bn()})
	a := pt{1, 1}
	set := func() int { a.a = 9; return 1 }
	fmt.Println(map[string]any{"x": a, "b": set()})
	fmt.Println(parm(pt{1, 2}))
}
