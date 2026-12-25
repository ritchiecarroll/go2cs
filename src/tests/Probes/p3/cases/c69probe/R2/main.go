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

// A caller constraint argument that is none of the callee's.
type Labeled[T any, L any] interface {
	*T
	Set(string)
	Get() L
}

func viaLabeled[T any, PT Labeled[T, string]](s string) string {
	var v T
	setOne[T, PT](&v, s)
	return PT(&v).Get()
}

func main() { fmt.Println(viaLabeled[Tally]("r2")) }
