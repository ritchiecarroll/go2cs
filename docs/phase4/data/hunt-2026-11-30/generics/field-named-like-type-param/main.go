package main

import (
	"fmt"
	"reflect"
)

type Pair[K comparable, V any] struct {
	K K
	V V
}

func (p Pair[K, V]) String() string { return fmt.Sprint(p.K, "=", p.V) }

type Outer struct {
	Pair[string, int]
	N int
}

type Arr[A any] struct{ A [2]A }

func main() {
	p := Pair[string, int]{K: "a", V: 1}
	fmt.Println(p.K, p.V)
	fmt.Println(p)
	fmt.Printf("%+v\n", struct{ P Pair[int, int] }{Pair[int, int]{K: 3, V: 4}}.P.K)
	o := Outer{Pair: p, N: 2}
	o.K = "b"
	fmt.Println(o.K, o.V, o.N)
	t := reflect.TypeOf(p)
	fmt.Println(t.Field(0).Name, t.Field(1).Name)
	a := Arr[int]{A: [2]int{1, 2}}
	b := a
	b.A[0] = 9
	fmt.Println(a.A, b.A)
	m := map[Pair[int, int]]string{{K: 1, V: 2}: "x"}
	fmt.Println(m[Pair[int, int]{1, 2}])
}
