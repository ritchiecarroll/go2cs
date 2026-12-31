// Package nils: a func type beside other kinds that can be nil, compared with nil.
package nils

import "fmt"

func isNil[T ~func() | ~*int | ~[]int | ~map[string]int | ~chan int](v T) bool { return v == nil }
func two[T ~func() | ~[]int](a T) (T, bool) {
	var z T
	if a != nil {
		a = nil
	}
	return z, z == nil && a == nil
}
func eqf[F ~func() int | ~func(int)](f F) bool { return nil != f }

type Fn func()
type S[T ~func() | ~*int] struct{ v T }

func (s S[T]) Ok() bool { return s.v != nil }

// Run runs it.
func Run() {
	n := 1
	fmt.Println(isNil(func() {}), isNil[func()](nil), isNil(Fn(nil)), isNil(&n), isNil((*int)(nil)), isNil([]int{}), isNil([]int(nil)), isNil(map[string]int{}), isNil((chan int)(nil)))
	a, b := two(func() {})
	c, d := two([]int{1})
	fmt.Println(a == nil, b, c == nil, d)
	fmt.Println(eqf(func(int) {}), eqf[func() int](nil), S[Fn]{}.Ok(), S[*int]{&n}.Ok(), S[func()]{func() {}}.Ok())
}
