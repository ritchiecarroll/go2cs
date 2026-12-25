package main

import (
	"fmt"

	"W1/glib"
)

type deep struct{ N int }

func (deep) Name() string { return "deep" }
func (d *deep) Bump()     { d.N += 100 }

type mid struct{ deep }

type o1 struct {
	*glib.Box
	mid
}
type o2 struct {
	glib.Box
	*mid
}
type o3 struct {
	*glib.Box
	*mid
}

type Namer interface{ Name() string }
type Bumper interface{ Bump() }

func main() {
	a := o1{&glib.Box{}, mid{}}
	b := o2{glib.Box{}, &mid{}}
	c := o3{&glib.Box{}, &mid{}}
	a.Bump()
	b.Bump()
	c.Bump()
	fmt.Println(a.Name(), b.Name(), c.Name())
	fmt.Println(a.N, a.Box.N, a.mid.N, b.N, b.Box.N, b.mid.N, c.N, c.Box.N, c.mid.N)
	var n Namer = a
	var bm Bumper = a
	bm.Bump()
	fmt.Println(n.Name(), a.Box.N, a.mid.N)
	n, bm = b, &b
	bm.Bump()
	fmt.Println(n.Name(), b.Box.N, b.mid.N)
	n, bm = &c, c
	bm.Bump()
	fmt.Println(n.Name(), c.Box.N, c.mid.N)
	_, ok := any(b).(Bumper)
	fmt.Println(ok)
}
