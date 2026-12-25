package main

import (
	"bytes"
	"fmt"
)

type Stringer interface{ String() string }

type Keyed interface {
	comparable
	String() string
}

type Pt struct{ X, Y int }

func (p Pt) String() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

type Op func(int) int

func (o Op) String() string { return fmt.Sprintf("op%d", o(1)) }

type Named[T Stringer] struct{ V T }

func (n Named[T]) Title() string { return "<" + n.V.String() + ">" }

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Strings[T Stringer](xs ...T) []string {
	return Map(xs, func(v T) string { return v.String() })
}

func Count[K Keyed](xs ...K) (string, int) {
	m := map[K]int{}
	order := ""
	for _, x := range xs {
		if m[x] == 0 {
			order += x.String() + ";"
		}
		m[x]++
	}
	return order, len(m)
}

func main() {
	pa, pb := &Pt{3, 4}, &Pt{1, 2}
	fmt.Println(Strings(pa, pb))
	fmt.Println(Strings(Pt{5, 6}))
	fmt.Println(Strings(bytes.NewBufferString("buf")))
	fmt.Println(Count(pa, pb, pa))
	fmt.Println(Count(Pt{1, 1}, Pt{1, 1}))
	op := Op(func(x int) int { return x + 2 })
	fmt.Println(Named[Op]{op}.Title())
	fmt.Println(Named[*Pt]{pa}.Title())
	fmt.Println(Strings(op))
}
