package main

import (
	"fmt"

	"WitnessRetainedSlice/lib"
)

type item struct{ n string }

func (i *item) Mark() string { return i.n }

// val marks by value, as zap's example addr marshals itself.
type val struct{ n string }

func (v val) Mark() string { return v.n }

// local is the same shape inside one package: an unexported generic keeps its caller's slice.
type local interface {
	Mark() string
}

type held[T local] []T

func (h held[T]) String() string {
	s := ""

	for _, x := range h {
		s += say(x)
	}

	return s
}

func say(l local) string {
	return l.Mark()
}

func hold[T local](xs []T) fmt.Stringer {
	return held[T](xs)
}

func main() {
	xs := []*item{{"a"}, {"b"}, {"c"}}
	f := lib.Marks("k", xs)
	xs[1] = &item{"z"}
	fmt.Println(f.Key, f.Value.Render())

	vs := []val{{"x"}, {"y"}}
	g := lib.Marks("v", vs)
	vs[0] = val{"w"}
	fmt.Println(g.Key, g.Value.Render())

	ys := []*item{{"p"}, {"q"}}
	h := hold(ys)
	ys[0] = &item{"r"}
	fmt.Println(h.String())
}
