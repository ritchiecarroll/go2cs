package main

import "fmt"

type Tally struct {
	n int
	s string
}

func (t *Tally) Set(s string)         { t.s = s; t.n++ }
func (t *Tally) Get() string          { return fmt.Sprint(t.s, ":", t.n) }
func (t *Tally) Conv(s string) string { return s + t.s }

type Setter[T any] interface {
	*T
	Set(string)
}

func setOne[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

// The callee's constraint is instantiated at a concrete type the caller's spells out.
type Conv[A any, T any] interface {
	*T
	Conv(A) A
}

type ConvPlus[T any] interface {
	*T
	Set(string)
	Conv(string) string
}

func convOne[T any, PT Conv[string, T]](p PT, s string) string { return p.Conv(s) }

func viaPlus[T any, PT ConvPlus[T]](s string) string {
	var v T
	PT(&v).Set("x")
	return convOne[T, PT](&v, s)
}

func main() { fmt.Println(viaPlus[Tally]("r3")) }
