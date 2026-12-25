// The interface with the hidden method is reached by other names: an alias, an interface of main's own or of a third
// package that embeds it, a generic struct, beside a field or a method named like the hidden method.
package main

import (
	"fmt"

	"P55D/far"
	"P55D/lib"
)

type L = lib.Locker

type ML interface {
	lib.Locker
	More() string
}

type more struct{ lib.Door }

func (more) More() string { return "more" }

type d1 struct {
	L
	lib.HoldsTitler
}

type d2 struct {
	ML
	lib.Titler
}

type d3 struct {
	far.Wide
	lib.HoldsTitler
}

type d4[T any] struct {
	lib.HoldsLocker
	lib.HoldsTitler
	v T
}

// A field of main named like the hidden method: main's name, another one in Go.
type d5 struct {
	lib.HoldsLocker
	lib.HoldsTitler
	lock int
}

// far's hidden method of the same name one step nearer than lib's.
type d6 struct {
	far.FarLocker
	h
	lib.Titler
}

type h struct{ lib.HoldsLocker }

// The same at the same depth.
type d7 struct {
	far.HoldsFar
	lib.HoldsLocker
	lib.HoldsTitler
}

type holdsD7 struct{ d7 }

type d8 struct {
	*d1
}

func main() {
	d, o := lib.Door{N: "d"}, lib.Door{N: "o"}
	ht := lib.HoldsTitler{Titler: d}
	v1 := d1{o, ht}
	v2 := d2{more{o}, d}
	v3 := d3{far.Impl{Door: o}, ht}
	v4 := d4[int]{lib.HoldsLocker{Locker: o}, ht, 4}
	v5 := d5{lib.HoldsLocker{Locker: o}, ht, 5}
	v6 := d6{far.FarDoor{}, h{lib.HoldsLocker{Locker: o}}, d}
	v7 := d7{far.HoldsFar{FarLocker: far.FarDoor{}}, lib.HoldsLocker{Locker: o}, ht}
	v8 := d8{&v1}
	fmt.Println(1, lib.Use(v1), "|", lib.Use(&v1), "|", lib.UseLocker(v1))
	fmt.Println(2, lib.Use(v2), "|", lib.Use(&v2), "|", v2.More())
	fmt.Println(3, lib.Use(v3), "|", lib.Use(&v3), "|", v3.Extra())
	fmt.Println(4, lib.Use(v4), "|", lib.Use(&v4), "|", v4.v)
	fmt.Println(5, lib.Use(v5), "|", lib.Use(&v5), "|", v5.lock)
	fmt.Println(6, lib.Use(v6), "|", lib.Use(&v6), "|", far.UseFar(v6), "|", far.UseFar(&v6))
	fmt.Println(7, lib.Use(v7), "|", lib.Use(&v7), "|", far.UseFar(v7), "|", far.UseFar(&v7))
	fmt.Println(8, lib.Use(holdsD7{v7}), "|", far.UseFar(holdsD7{v7}), "|", lib.Use(v8), "|", lib.Use(&v8))

	var g lib.Gate = v1
	var l lib.Locker = v4
	var fl far.FarLocker = v7
	_, ok1 := g.(lib.Locker)
	_, ok2 := l.(lib.Gate)
	_, ok3 := fl.(lib.Gate)
	_, ok4 := any(v6).(far.FarLocker)
	_, ok5 := any(v5).(lib.Gate)
	_, ok6 := any(d).(far.FarLocker)
	fmt.Println(9, ok1, ok2, ok3, ok4, ok5, ok6, lib.Use(fl.(lib.Gate)), far.UseFar(any(v7).(far.FarLocker)))
}
