// Package lib declares constraints with and without types, and generics that ask for some of their methods.
package lib

import (
	"cmp"
	"fmt"
)

type Named interface{ Name() string }
type Sized interface {
	Name() string
	Size() int
}
type Ord interface {
	cmp.Ordered
	Name() string
}
type Num interface {
	~int8 | ~int | ~float32
	fmt.Stringer
}

func Show[T Named](t T) string    { return "lib " + t.Name() }
func ShowBig[T Sized](t T) string { return Show(t) + fmt.Sprint(t.Size()) }
func Max[T Ord](a, b T) T {
	if a > b {
		return a
	}
	return b
}
func Best[T Ord](xs ...T) string {
	m := xs[0]
	for _, x := range xs {
		m = Max(m, x)
	}
	return Show(m)
}
func Half[T Num](x T) (T, string) { return x / 2, (x + x).String() }

type Keep[T Named] struct{ Vs []T }

func (k *Keep[T]) Add(v T) { k.Vs = append(k.Vs, v) }
func (k Keep[T]) All() (s string) {
	for _, v := range k.Vs {
		s += v.Name() + ","
	}
	return
}
