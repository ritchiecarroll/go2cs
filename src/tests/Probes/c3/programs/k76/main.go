package main

import "fmt"

type T struct{ n int }

func (t *T) Get(d int) int {
	if t == nil {
		return d
	}
	return t.n
}
func (t *T) Sum(a ...int) int { return len(a) }
func (t *T) Name() string     { return "t" }

type U struct{ *T }
type V struct {
	x int
	U
}
type W struct{ *V }

type getter interface{ Get(int) int }

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	try("addr", func() any { return (&U{}).Get(3) })
	try("value", func() any { return U{}.Get(3) })
	try("local", func() any { u := U{}; return u.Get(3) })
	try("ptr local", func() any { u := &U{}; return u.Get(3) })
	try("variadic addr", func() any { return (&U{}).Sum(1, 2) })
	try("variadic local", func() any { var u U; return u.Sum(1, 2) })
	try("explicit", func() any { var u U; return u.T.Get(4) })
	try("deep", func() any { v := V{}; return v.Get(5) })
	try("deep ptr", func() any { v := &V{}; return v.Name() })
	try("nil outer", func() any { w := W{}; return w.Get(6) })
	try("iface", func() any { var g getter = U{}; return g.Get(7) })
	try("iface ptr", func() any { var g getter = &U{}; return g.Get(7) })
	try("method value", func() any { u := U{}; f := u.Get; return f(8) })
	try("expr", func() any { return U.Get(U{}, 9) })
	try("expr ptr", func() any { return (*U).Get(&U{}, 9) })
}
