// Package lib declares the interfaces and the structs of another package.
package lib

import "io"

type Tri interface {
	A() string
	B() string
}

type Impl struct{ S string }

func (i Impl) A() string { return i.S + "A" }
func (i Impl) B() string { return i.S + "B" }

type Direct struct{ Tri }

type Reader struct {
	io.Reader
	N int
}

type Failure struct{ error }

func NewFailure(err error) Failure { return Failure{err} }

type Valuer interface {
	Value() any
	HasValue() bool
}

type V struct{ X int }

func (v V) Value() any     { return v.X }
func (v V) HasValue() bool { return v.X != 0 }

type Getter[T any] interface{ Get() T }

type Held[T any] struct{ X T }

func (h Held[T]) Get() T { return h.X }

type Sealed interface {
	Name() string
	sealed()
}

type Seal struct{ S string }

func (s Seal) Name() string { return s.S }
func (s Seal) sealed()      {}

type SealBox struct{ Sealed }

func Take(s Sealed) string { s.sealed(); return "taken " + s.Name() }
