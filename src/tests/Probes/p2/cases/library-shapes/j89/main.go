package main

import (
	"fmt"

	"example.com/probe/lib"
)

type wrap struct{ lib.Pair }
type S struct {
	wrap
	Pair string
}
type PS struct {
	*wrap
	Pair int
}
type Pair struct{ X int }
type T struct {
	wrap
	Pair
}
type D struct{ S }
type E struct{ *S }
type G[X any] struct {
	wrap
	Pair X
}
type M struct{ wrap }

func (M) Pair() string { return "m" }

type AB interface{ A() string }

func main() {
	w := wrap{lib.P{"p"}}
	s := S{w, "own"}
	vs := []any{w, s, &s, PS{&w, 1}, &PS{&w, 1}, T{w, Pair{1}}, D{s}, &D{s}, E{&s}, G[int]{w, 3}, &G[string]{w, "g"}, M{w}, Pair{2},
		struct {
			wrap
			Pair bool
		}{w, true}}
	for i, v := range vs {
		_, ok := v.(AB)
		_, ok2 := v.(interface{ B() string })
		fmt.Println(i, lib.Is(v), ok, ok2)
		switch x := v.(type) {
		case lib.Pair:
			fmt.Println("  switch", x.A())
		default:
			fmt.Println("  default")
		}
	}
	type L struct {
		wrap
		Pair []int
	}
	fmt.Println(lib.Is(L{w, nil}), lib.Is(&L{w, nil}))
	f := s.A
	fmt.Println(f(), s.Pair, D{s}.B(), G[int]{w, 3}.Pair)
}
