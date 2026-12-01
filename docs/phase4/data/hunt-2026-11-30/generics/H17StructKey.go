package main

import (
	"fmt"
	"sort"
)

type Key[T comparable] struct{ A, B T }

type Pt[T int | float64] struct{ X, Y T }

func (p Pt[T]) Add(q Pt[T]) Pt[T] { return Pt[T]{p.X + q.X, p.Y + q.Y} }

func main() {
	m := map[Key[int]]string{{1, 2}: "a", {2, 1}: "b"}
	m[Key[int]{1, 2}] = "c"
	fmt.Println(len(m), m[Key[int]{1, 2}], m[Key[int]{3, 3}] == "")
	ks := []string{}
	for k, v := range m {
		ks = append(ks, fmt.Sprint(k, v))
	}
	sort.Strings(ks)
	fmt.Println(ks)
	p := Pt[float64]{1, 2}.Add(Pt[float64]{0.5, 0.5})
	fmt.Println(p, p == Pt[float64]{1.5, 2.5}, Key[string]{"a", "b"} == Key[string]{"a", "b"})
	var anyk any = Key[int]{1, 2}
	fmt.Println(anyk == any(Key[int]{1, 2}), anyk == any(Key[int64]{1, 2}))
}
