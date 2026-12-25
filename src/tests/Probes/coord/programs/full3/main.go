package main

import (
	"encoding/json"
	"fmt"
	"net"
)

type L []int

type LA []any

type LS []string

func gen[S ~[]E, E any](s S) S { return s[1:2:3] }

func genp[E any](s []E) []E { return s[1:2:3] }

type holder struct{ l L }

func main() {
	p := []int{1, 2, 3, 4}
	pc := p[1:2:3]
	p[1] = 9
	fmt.Println("plain", pc[0], len(pc), cap(pc))
	a := L{1, 2, 3, 4}
	c := a[1:2:3]
	a[1] = 9
	fmt.Println("defined", c[0], len(c), cap(c))
	c[0] = 7
	fmt.Println("defined back", a[1])
	d := a[1:3]
	d[0] = 5
	fmt.Println("defined two", a[1])
	c = append(c, 8)
	fmt.Println("append in place", a[2])
	x := LA{1, "b", 3, 4}
	y := x[:2:2]
	x[1] = "z"
	fmt.Println("any", y[1])
	s := LS{"a", "b", "c"}
	t := s[1:2:2]
	s[1] = "q"
	fmt.Println("string", t[0])
	g := gen(a)
	a[1] = 11
	fmt.Println("generic", g[0])
	gp := genp(p)
	p[1] = 12
	fmt.Println("generic plain", gp[0])
	h := holder{L{1, 2, 3}}
	hs := h.l[0:1:1]
	h.l[0] = 6
	fmt.Println("field", hs[0])
	r := json.RawMessage("abcdef")
	q := r[1:3:4]
	r[1] = 'X'
	fmt.Println("raw", string(q))
	ip := net.IP{1, 2, 3, 4}
	is := ip[0:2:2]
	ip[0] = 77
	fmt.Println("ip", is)
	pa := &a
	pd := (*pa)[1:2:3]
	(*pa)[1] = 13
	fmt.Println("pointer", pd[0])
	arr := [4]int{1, 2, 3, 4}
	as := arr[1:2:3]
	arr[1] = 14
	fmt.Println("array", as[0])
	var e L
	fmt.Println(e[0:0:0] == nil, len(e[:0:0]))
}
