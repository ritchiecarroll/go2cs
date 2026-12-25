package main

import (
	"fmt"
	"reflect"
)

type A func() [2]int
type B func(int) ([2]int, error)
type C func() [][2]int
type D func() map[string][2]int
type E func() *[2]int
type F func(f func([2]int) int)
type G func(f func() [2]int)
type H func() func() [2]int
type I func(<-chan int)
type J func() <-chan int
type K[T any] func(T) [2]T
type L func([2]int) [2]int
type M func(p [2]int, q ...[3]int) [][3]int
type N func(f func(<-chan int))
type O func(map[[2]int]string) map[[2]int]string
type P func(chan [2]int)
type Q func([2][3]int) [2][3]int
type R func() (r [2]int)
type T func() struct{ A [2]int }

type S struct {
	A A
	B B
	C C
	D D
	E E
	F F
	G G
	H H
	I I
	J J
	K K[int]
	L L
	M M
	N N
	O O
	P P
	Q Q
	R R
	T T
}

func ka(x int) [2]int { return [2]int{x} }

type recv struct{ n int }

func (r *recv) a() [2]int { return [2]int{r.n} }

func main() {
	s := S{
		A: func() [2]int { return [2]int{} }, B: func(int) ([2]int, error) { return [2]int{}, nil }, C: func() [][2]int { return nil },
		D: func() map[string][2]int { return nil }, E: func() *[2]int { return nil }, F: func(f func([2]int) int) {}, G: func(f func() [2]int) {},
		H: func() func() [2]int { return nil }, I: func(<-chan int) {}, J: func() <-chan int { return nil }, K: ka, L: func(p [2]int) [2]int { return p },
		M: func(p [2]int, q ...[3]int) [][3]int { return q }, N: func(f func(<-chan int)) {}, O: func(m map[[2]int]string) map[[2]int]string { return m },
		P: func(chan [2]int) {}, Q: func(p [2][3]int) [2][3]int { return p }, R: func() (r [2]int) { return }, T: func() struct{ A [2]int } { return struct{ A [2]int }{} },
	}
	v := reflect.ValueOf(s)
	var zero S
	z := reflect.ValueOf(zero)
	vals := []any{s.A, s.B, s.C, s.D, s.E, s.F, s.G, s.H, s.I, s.J, s.K, s.L, s.M, s.N, s.O, s.P, s.Q, s.R, s.T}
	nils := []any{zero.A, zero.B, zero.C, zero.D, zero.E, zero.F, zero.G, zero.H, zero.I, zero.J, zero.K, zero.L, zero.M, zero.N, zero.O, zero.P, zero.Q, zero.R, zero.T}
	for i := range vals {
		ft := v.Type().Field(i).Type
		tv, tn := reflect.TypeOf(vals[i]), reflect.TypeOf(nils[i])
		fmt.Println(v.Type().Field(i).Name, ft, ft == tv, ft == tn, tv == tn, v.Field(i).Type() == ft, z.Field(i).Type() == ft, reflect.TypeOf(v.Field(i).Interface()) == ft, tv.AssignableTo(ft))
	}
	r := recv{4}
	fmt.Println(reflect.TypeOf(A(r.a)) == reflect.TypeFor[A](), reflect.TypeOf(K[int](ka)) == reflect.TypeFor[K[int]]())
	mf := reflect.MakeFunc(reflect.TypeFor[A](), func(args []reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf([2]int{7, 8})} })
	fmt.Println(mf.Type() == reflect.TypeFor[A](), mf.Interface().(A)())
	fmt.Println(reflect.TypeFor[A]().Out(0), reflect.TypeFor[B]().Out(0), reflect.TypeFor[G]().In(0), reflect.TypeFor[H]().Out(0), reflect.TypeFor[I]().In(0), reflect.TypeFor[J]().Out(0))
}
