package main

import "fmt"

type A = [2]int
type T = A
type Box struct{ V [2]int }

func (b *Box) Ptr() *[2]int { return &b.V }
func addr(p *[2]int) *[2]int { return p }

func na(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	p := new(T)
	*p = *b.Ptr()
	mut(&b.V)
	return *p
}

func nb(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	p := new(T)
	*p = *addr(&b.V)
	mut(&b.V)
	return *p
}

func nc(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	p := new(T)
	*p = b.V
	mut(&b.V)
	return *p
}

func nd(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	x := *b.Ptr()
	mut(&b.V)
	return x
}

func ne(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	var x T
	x = *b.Ptr()
	mut(&b.V)
	return x
}

func nf(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	p := new(T)
	q := &b.V
	*p = *q
	mut(q)
	return *p
}

func ng(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	s := make([]T, 1)
	s[0] = *b.Ptr()
	mut(&b.V)
	return s[0]
}

func nh(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	s := []T{*b.Ptr()}
	mut(&b.V)
	return s[0]
}

func ni(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	m := map[string]T{}
	m["a"] = *b.Ptr()
	mut(&b.V)
	return m["a"]
}

func nj(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	c := Box{*b.Ptr()}
	mut(&b.V)
	return c.V
}

func nk(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	c := make(chan T, 1)
	c <- *b.Ptr()
	mut(&b.V)
	return <-c
}

func nl(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	x := any(*b.Ptr())
	mut(&b.V)
	return x.(T)
}

func nm(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	f := func(x T) T { mut(&b.V); return x }
	return f(*b.Ptr())
}

func nn(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	r := func() T { defer mut(&b.V); return *b.Ptr() }()
	return r
}

func no(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	x, y := *b.Ptr(), 1
	mut(&b.V)
	_ = y
	return x
}

func np(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	s := append([]T{}, *b.Ptr())
	mut(&b.V)
	return s[0]
}

func nq(v [2]int, mut func(*[2]int)) [2]int {
	b := &Box{v}
	a := [2]T{*b.Ptr()}
	mut(&b.V)
	return a[0]
}

func main() {
	fmt.Println("na", na([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nb", nb([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nc", nc([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nd", nd([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("ne", ne([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nf", nf([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("ng", ng([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nh", nh([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("ni", ni([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nj", nj([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nk", nk([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nl", nl([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nm", nm([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nn", nn([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("no", no([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("np", np([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
	fmt.Println("nq", nq([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }))
}
