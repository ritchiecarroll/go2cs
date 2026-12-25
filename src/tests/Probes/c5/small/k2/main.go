package main

import (
	"fmt"
	"strings"
)

type W func(string) int
type M map[string]W
type S []W

type T struct {
	G func(string) int
	F W
	n int
}

func (t T) Len(s string) int   { return len(s) + t.n }
func (t *T) PLen(s string) int { return len(s) + t.n }
func mk() func(string) int     { return func(s string) int { return len(s) } }
func two() (func(string) int, error) { return mk(), nil }
func ret(t T) W                { return t.G }
func retc(ok bool) W {
	if ok {
		return mk()
	}
	return nil
}

type I interface{ Len(string) int }


func main() {
	t := T{G: mk(), n: 1}
	var w W = t.G
	t.F = t.G
	t.F = mk()
	w = t.Len
	fmt.Println(w("a"))
	w = (&t).PLen
	fmt.Println(w("a"))
	var i I = t
	w = i.Len
	fmt.Println(w("ab"))
	m := map[string]func(string) int{"a": mk()}
	w = m["a"]
	mm := M{"x": m["a"], "y": t.Len, "z": mk()}
	mm["q"] = t.G
	s := S{m["a"], t.G, mk()}
	s[0] = t.G
	s = append(s, mk(), t.G)
	c := make(chan W, 2)
	c <- t.G
	c <- mk()
	select {
	case c <- t.G:
	default:
	}
	g, err := two()
	w = g
	w, err = two()
	fmt.Println(w("abc"), g("a"), err, len(mm), len(s), (<-c)("x"), ret(t)("x"), retc(true)("q"), retc(false) == nil)
	f := func() W { return t.G }
	k := func(ok bool) (r W) {
		r = t.G
		if ok {
			r = func(s string) int { return strings.Count(s, "a") }
		}
		return
	}
	_ = k
	fmt.Println(f()("f"), mm["q"]("qq"), w != nil)
	var back func(string) int = w
	back = t.F
	t.G = w
	arr := []func(string) int{w, t.F}
	fmt.Println(back("b"), t.G("g"), len(arr))
	for _, v := range arr {
		w = v
	}
	fmt.Println(w("last"))
	p := &t
	p.F = p.G
	p.F, p.G = p.G, p.F
	fmt.Println(p.F("1"))
}
