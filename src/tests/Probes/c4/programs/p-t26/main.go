package main

import (
	"fmt"
	"t26/lib2"
	"t26/lib3"
)

type T1 struct{ lib3.MidP }
type T4 struct {
	T1
	lib2.A
}
type T7 struct{ T4 }

func (r T7) Dec() string { return "ownd7" }

type T16 struct {
	T7
	lib3.Wrap
	*lib2.HoldP
}
type T26 struct {
	*T16
	*lib2.Gen[int]
	lib2.A
}

func (r T26) mark() {}

type Small struct {
	*T16
	lib2.A
}
type Smaller struct {
	T7
	lib2.A
}

type Over struct{ T7 }
type OverOwn struct {
	T7
	mine
	lib2.A
}
type mine struct{}

func (mine) seal() string { return "mine" }

type sealer interface{ seal() string }

func ask(v any) string {
	if s, ok := v.(sealer); ok {
		return s.seal()
	}
	return "no"
}

func main() {
	v := lib2.V1{N: "v"}
	t := &T16{T7: T7{T4{T1: T1{lib3.MidP{P1: &lib2.P1{}}}, A: v}}, HoldP: &lib2.HoldP{}}
	for _, a := range []any{T26{t, &lib2.Gen[int]{}, v}, &T26{t, &lib2.Gen[int]{}, v}, Small{t, v}, &Small{t, v}, Smaller{t.T7, v}, &Smaller{t.T7, v}, Over{t.T7}, &Over{t.T7}, OverOwn{t.T7, mine{}, v}, &OverOwn{t.T7, mine{}, v}} {
		fmt.Printf("%T %s | %s\n", a, lib2.Show(a), ask(a))
	}
}
