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

// A named wider constraint forwarded to an inline narrower one.
type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

func setInline[T any, PT interface {
	*T
	Set(string)
}](p PT, s string) {
	p.Set(s)
}

func viaNamed[T any, PT SetGetter[T]](s string) string {
	var v T
	setInline[T, PT](&v, s)
	setOne[T, PT](&v, s+"!")
	return PT(&v).Get()
}

func main() { fmt.Println(viaNamed[Tally]("r4b")) }
