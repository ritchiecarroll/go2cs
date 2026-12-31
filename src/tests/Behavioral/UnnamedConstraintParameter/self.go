// A constraint at the type parameter itself, and one that holds comparable beside the method.
package main

import "fmt"

type Same[T any] interface{ Name() string }
type Self1[E any] struct{ e E }

func (f Self1[E]) Name() string { return fmt.Sprintf("self %T", f.e) }

type own struct{ s string }

func (i *own) Name() string { return "own " + i.s }

func AsSelf[T Same[T]](t T) string               { return t.Name() }
func Slice[T Same[[]T]](t T) string              { return t.Name() }
func Both[T Same[T], S Same[T]](t T, s S) string { return t.Name() + s.Name() }

type Mixed[U any] interface {
	comparable
	Name() string
}

func Cmp[T Mixed[U], U any](a, b T, u U) string { return a.Name() + fmt.Sprint(a == b) }

func selfNamed() {
	f, i := Self1[int]{1}, &own{"a"}
	fmt.Println(AsSelf(f), AsSelf(i), Slice(f), Slice(i), Both(f, i), Both(i, f))
	fmt.Println(Cmp(f, f, 1), Cmp(f, f, "s"))
}
