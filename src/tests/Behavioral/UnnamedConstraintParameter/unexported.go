// An unexported method in the constraint, which golib finds without a conversion registered for the pair.
package main

import "fmt"

type marker[U any] interface {
	name() string
	Up(int) int
}
type far[E any] struct{ e E }

func (f far[E]) name() string { return fmt.Sprintf("far %T", f.e) }
func (f far[E]) Up(n int) int { return n + 1 }

type crate[E any] struct{ e E }

func (b *crate[E]) name() string { return fmt.Sprintf("crate %T", b.e) }
func (b *crate[E]) Up(n int) int { return n + 2 }

type thing struct{ n int }

func (i *thing) name() string { return fmt.Sprint("thing ", i.n) }
func (i *thing) Up(n int) int { i.n += n; return i.n }

func nameOf[T marker[U], U any](t T, u U) string { return t.name() + fmt.Sprintf(" %T %d", u, t.Up(5)) }

type held[T marker[U], U any] struct{ t T }

func (h held[T, U]) say() string { return h.t.name() }

func inside[E any](e E) string { return nameOf(far[E]{e}, 1) + nameOf(far[E]{e}, "s") }

func unexported() {
	i := &thing{1}
	fmt.Println(nameOf(i, 1), nameOf(i, "s"), i.n)
	fmt.Println(nameOf(&crate[int]{1}, 1), nameOf(&crate[int]{1}, "s"), nameOf(far[int]{1}, 1), nameOf(far[int]{1}, "s"))
	fmt.Println(held[*thing, bool]{i}.say(), held[*crate[bool], bool]{&crate[bool]{}}.say(), held[far[bool], int]{}.say(), held[far[bool], bool]{}.say())
	fmt.Println(inside(true))
}
