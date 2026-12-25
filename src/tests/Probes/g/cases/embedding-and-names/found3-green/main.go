package main

import (
	"fmt"

	"W0v/glib"
)

// Bx is this package's own generic. It declares none of glib.Box's members.
type Bx[T any] struct{ W T }

type deep struct{ N int }

func (deep) Name() string { return "deep" }
func (d *deep) Bump()     { d.N += 100 }

type mid struct{ deep }

// outer reaches Name, Bump and N through glib.Box at depth one, and through mid.deep at depth two.
type outer struct {
	glib.Box
	mid
}

type Namer interface{ Name() string }
type Bumper interface{ Bump() }

func main() {
	l := Bx[string]{W: "local"}
	o := outer{}
	fmt.Println(l.W, o.Name())
	o.Bump()
	fmt.Println(o.N, o.Box.N, o.mid.N)
	var n Namer = o
	fmt.Println(n.Name())
	var b Bumper = &o
	b.Bump()
	fmt.Println(o.N, o.Box.N, o.mid.N)
	var np Namer = &o
	fmt.Println(np.Name())
}
