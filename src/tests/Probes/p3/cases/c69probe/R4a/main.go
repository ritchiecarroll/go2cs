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

// An inline wider constraint forwarded to a named narrower one.
func viaInline[T any, PT interface {
	*T
	Set(string)
	Get() string
}](s string) string {
	var v T
	setOne[T, PT](&v, s)
	return PT(&v).Get()
}

func main() { fmt.Println(viaInline[Tally]("r4a")) }
