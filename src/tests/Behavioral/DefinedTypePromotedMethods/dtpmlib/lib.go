// Package dtpmlib declares a struct whose methods are promoted from an UNEXPORTED embed, and a defined type over it.
package dtpmlib

import "fmt"

type inner struct{ n int }

func (in *inner) Bump(s string) {
	in.n++
	fmt.Println("Bump", s, in.n)
}

func (in inner) Count() int { return in.n }

func (in *inner) Name() string { return "inner.Name" }

// Outer promotes Bump, Count and Name from inner, and declares Own.
type Outer struct {
	inner
	Tag string
}

func (o *Outer) Own() string { return "Outer.Own" }

// D is a defined type over Outer. Go gives it Outer's promoted methods, not Outer's own Own, and D's own Name shadows the
// promoted one.
type D Outer

func (d *D) BumpTwice(s string) {
	d.Bump(s)
	d.Bump(s)
}

func (d *D) Name() string { return "D.Name" }
