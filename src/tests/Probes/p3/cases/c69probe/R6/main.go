package main

import "fmt"

type Tally struct {
	n int
	s string
}

func (t *Tally) Set(s string) { t.s = s; t.n++ }
func (t *Tally) Get() string  { return fmt.Sprint(t.s, ":", t.n) }

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

// A method-only constraint: no pointer term.
type Plain interface{ Set(string) }

func plainSet[P Plain](p P, s string) { p.Set(s) }

func viaPlain[T any, PT SetGetter[T]](s string) string {
	var v T
	plainSet[PT](&v, s)
	plainSet(PT(&v), s+"!")
	return PT(&v).Get()
}

func main() { fmt.Println(viaPlain[Tally]("r6")) }
