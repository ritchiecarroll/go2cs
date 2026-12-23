// A named interface as the type argument of a constraint whose methods it has without embedding it: this package's generics and
// another's, constraints named, written in place, generic in the parameter, and with an unexported method.
package main

import (
	"fmt"
	"reflect"

	"InterfaceByMethodsConstraint/lib"
)

type rtype[T any] interface {
	Elem() T
	Kind() reflect.Kind
}

func indirect[T rtype[T]](t T) T {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return t
}

type State interface {
	Num() int
	Hash() int
	Equals(lib.Collectable[State]) bool
}

type base struct{ n int }

func (b *base) Num() int  { return b.n }
func (b *base) Hash() int { return b.n % 3 }
func (b *base) Equals(o lib.Collectable[State]) bool {
	s, ok := o.(State)
	return ok && s.Num() == b.n
}

type end struct {
	base
	name string
}

func (e *end) Hash() int { return e.base.Hash() }

type coll[T any] interface {
	Hash() int
	Equals(lib.Collectable[T]) bool
}

type eq[T coll[T]] struct{ seen []T }

func (c *eq[T]) add(v T) *eq[T] { c.seen = append(c.seen, v); return c }
func (c *eq[T]) sum() (n int) {
	for _, v := range c.seen {
		n += v.Hash()
	}
	return
}

func size[T interface{ Len() int }](xs ...T) (n int) {
	for _, x := range xs {
		n += x.Len()
	}
	return
}

type list interface {
	Len() int
	At(int) string
}
type words []string

func (w words) Len() int        { return len(w) }
func (w words) At(i int) string { return w[i] }

func double[T interface{ Len() int }](x T) int { return size(x, x) }

func (b *base) Len() int { return 1 }

type hidden interface {
	id() int
	other()
}
type tok struct{ n int }

func (t tok) id() int { return t.n }
func (t tok) other()  {}

type ider interface{ id() int }

func keep[T ider](x T) int { return x.id() }

var inst = &lib.Eq[State]{}

func main() {
	p := new(*[]int)
	fmt.Println(indirect(reflect.TypeOf(&p)), indirect(reflect.TypeOf(3)))
	s := lib.NewStore[State, lib.Comparator[State]](inst)
	a, e := &base{4}, &end{base{4}, "x"}
	_, dup := s.Put(a)
	got, dup2 := s.Put(e)
	_, dup3 := s.Put(&base{7})
	fmt.Println(dup, dup2, got == State(a), dup3)
	fmt.Println((&eq[State]{}).add(a).add(e).add(&base{5}).sum())
	fmt.Println(size[list](words{"a", "b"}, words{"c"}), size(list(words{})))
	fmt.Println(lib.Size[list](words{"a", "b"}), lib.Largest([]list{words{"a"}, words{"b", "c"}}).At(1))
	fmt.Println(double[list](words{"q"}), double(&base{1}), keep(hidden(tok{3})), (&eq[State]{}).add(a).seen[0] == State(a))
	defer func() { fmt.Println("recovered:", recover()) }()
	var none State
	(&eq[State]{}).add(none).sum()
}
