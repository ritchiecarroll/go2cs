package lib

import "example.com/probe/lib2"

type I interface {
	Name() string
	m() string
}
type V struct{ N string }

func (v V) Name() string { return v.N }
func (v V) m() string    { return v.N + ".m1" }

// An interface of lib2's below lib's hidden embed, and one of lib's over I.
type in2 struct{ lib2.I }
type Over2 struct{ in2 }
type wide interface {
	I
	extra() int
}
type W struct{ V }

func (W) extra() int { return 7 }

type inW struct{ wide }
type OverW struct{ inW }

// Both packages' m.
type both struct {
	I
	b2
}
type b2 struct{ lib2.V }
type Both struct{ both }

// Lib's own m beside the interface.
type inner struct{ I }
type Outer struct{ inner }
type Own struct{ inner }

func (Own) m() string { return "lib own m" }

type Two struct {
	inner
	*tail
}
type tail struct{ z int }

func (*tail) Tail() int { return 3 }

type Defined Outer

func NewOver2() Over2     { return Over2{in2{lib2.V{"o2"}}} }
func NewOverW() OverW     { return OverW{inW{W{V{"w"}}}} }
func NewBoth() Both       { return Both{both{V{"b"}, b2{lib2.V{"bb"}}}} }
func NewOuter() Outer     { return Outer{inner{V{"o"}}} }
func NewOwn() Own         { return Own{inner{V{"own"}}} }
func NewTwo() Two         { return Two{inner{V{"t"}}, &tail{}} }
func NewDefined() Defined { return Defined(NewOuter()) }
func Is(v any) string {
	if i, ok := v.(I); ok {
		return i.Name() + " " + i.m()
	}
	return "no1"
}
func Wide(v any) string {
	if i, ok := v.(wide); ok {
		return i.m() + " wide"
	}
	return "narrow"
}
func Call(i I) string { return i.Name() + "/" + i.m() }
