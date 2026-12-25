package main

import (
	"fmt"

	"example.com/x4/lib"
)

type Ref struct{ s string }

func (r *Ref) Set(s string)         { r.s = s }
func (r *Ref) Label() string        { return "ref " + r.s }
func (r *Ref) Conv(s string) string { r.s += s; return r.s }

type Labeled[T any, L any] interface {
	*T
	Set(string)
	Label() L
}

func Unmapped[T any, PT Labeled[T, string]](p PT) string {
	lib.SetOne[T, PT](p, "far")
	return p.Label()
}

type ConvPlus[T any] interface {
	*T
	Conv(string) string
}

func Concrete[T any, PT ConvPlus[T]](p PT) string { return lib.ConvOne[string, T, PT](p, "x") }

func Inline[T any, PT interface {
	*T
	Set(string)
	Label() string
}](p PT) string {
	lib.SetOne[T, PT](p, "inline")
	return p.Label()
}

func main() {
	var r Ref
	fmt.Println(Unmapped[Ref](&r), Concrete[Ref](&r), Inline[Ref](&r))
}
