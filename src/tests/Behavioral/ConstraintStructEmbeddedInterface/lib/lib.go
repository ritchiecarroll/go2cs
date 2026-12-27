// Package lib holds the constraints, generic functions with them, and structs that embed an interface.
package lib

import "strconv"

type Namer interface{ Name() string }

type Setter interface {
	Namer
	Set(s string) int
}

type Item struct{ N string }

func (i *Item) Name() string { return "item " + i.N }

func (i *Item) Set(s string) int { i.N = s; return len(s) }

// Named is a struct of this package that holds an interface.
type Named struct {
	Namer
	Extra int
}

// Deep holds it one struct further down.
type Deep struct{ Named }

type Ptr struct{ *Named }

type Box[T any] struct {
	Setter
	V T
}

func (b *Box[T]) Own() string { return "own " + strconv.Itoa(1) }

func Show[T Namer](x T) string { return "<" + x.Name() + ">" }

func Put[T Setter](x T, s string) string { n := x.Set(s); return x.Name() + strconv.Itoa(n) }

type Shelf[T Namer] struct{ All []T }

func (s *Shelf[T]) Add(x T) *Shelf[T] { s.All = append(s.All, x); return s }

func (s *Shelf[T]) Names() (r string) {
	for _, x := range s.All {
		r += x.Name() + ";"
	}
	return
}
