package main

import "fmt"

type T struct{ Arr [2]int }

func (t T) Sum() int     { return t.Arr[0] + t.Arr[1] }
func (p *T) Get() [2]int { return p.Arr }
func (p *T) Self() T     { return *p }
func (t T) With(v int) T { t.Arr[0] = v; return t }

type I interface{ Sum() int }

var global = [2]int{1, 2}

func glob() [2]int { return global }

func pick(m map[string]T) T { return m["k"] }

func first(xs []T) T { return xs[0] }

func main() {
	t := T{[2]int{1, 2}}
	p := &t
	x := p.Get()
	x[0] = 9
	y := p.Self()
	y.Arr[1] = 9
	fmt.Println(t, x, y)

	g := glob()
	g[0] = 5
	fmt.Println(global, g)

	pf := p.Sum
	t.Arr[0] = 10
	fmt.Println(pf())

	var i I = t
	fi := i.Sum
	t.Arr[0] = 20
	fmt.Println(fi(), i.Sum())

	me := T.Sum
	fmt.Println(me(t))

	func() {
		defer fmt.Println(t.Sum())
		defer func(u T) { fmt.Println(u.Sum()) }(t)
		d := t.Sum
		defer func() { fmt.Println(d()) }()
		t.Arr[0] = 30
	}()

	var e any = t
	switch v := e.(type) {
	case T:
		v.Arr[0] = 99
		fmt.Println(v.Arr[0], e.(T).Arr[0])
	}
	if v, ok := e.(T); ok {
		v.Arr[1] = 98
		fmt.Println(v.Arr[1], e.(T).Arr[1])
	}
	w := e.(T)
	w.Arr[1] = 97
	fmt.Println(e.(T).Arr[1])

	m := map[string]T{"k": t}
	q := pick(m)
	q.Arr[0] = 1
	fmt.Println(m["k"].Arr[0])
	xs := []T{t}
	r := first(xs)
	r.Arr[0] = 2
	fmt.Println(xs[0].Arr[0])

	ts := [2]T{t, t}
	for _, v := range ts {
		v.Arr[0] = 3
	}
	u := ts
	u[0].Arr[0] = 4
	fmt.Println(ts[0].Arr[0], ts[1].Arr[0])

	z := t.With(55)
	fmt.Println(t.Arr[0], z.Arr[0])

	pp := &ts[1]
	cp := *pp
	cp.Arr[0] = 6
	fmt.Println(ts[1].Arr[0])

	fn := func() T { return t }
	c1 := fn()
	c1.Arr[0] = 7
	fmt.Println(t.Arr[0])
}
