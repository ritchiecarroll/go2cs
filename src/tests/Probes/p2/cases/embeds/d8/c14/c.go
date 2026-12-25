// Package c14 is one shape.
package c14

import (
	"example.com/probe/lib"
	"fmt"
)

type Getter[T any] struct{ lib.Getter[T] }
type Doc struct{ Getter[int] }
type GDoc[T any] struct{ Getter[T] }
type PDoc[T any] struct{ *Getter[T] }

func Run() string {
	d := Doc{Getter[int]{lib.Held[int]{3}}}
	g := GDoc[string]{Getter[string]{lib.Held[string]{"g"}}}
	p := PDoc[string]{&Getter[string]{lib.Held[string]{"p"}}}
	var i lib.Getter[int] = d
	var j lib.Getter[string] = g
	f, h := d.Get, g.Get
	return fmt.Sprint(f(), h(), d.Get(), g.Get(), p.Get(), i.Get(), j.Get())
}
