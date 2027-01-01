// Package exact: types that lack nothing: that of a declared func, and what reflect builds over the type of a field.
package exact

import (
	"fmt"
	. "reflect"
)

type Any interface{}
type S struct{ A Any }

func recv(c <-chan int)  {}
func both(c chan int)    {}
func via[T any]() Type   { return f[T]() }
func f[T any]() Type     { return TypeFor[T]() }
func of[T any](v T) Type { return TypeOf(v) }

type M struct{}

func (M) Recv(c <-chan int) {}
func (M) Both(c chan int)   {}

// Run runs it.
func Run() {
	t, p := TypeOf(S{}).Field(0).Type, TypeFor[any]()
	fmt.Println("built", SliceOf(t) == SliceOf(p), SliceOf(t) == TypeOf([]any{}), MapOf(TypeFor[string](), t) == TypeOf(map[string]any{}), PointerTo(t) == PointerTo(p), ArrayOf(2, t) == ArrayOf(2, p), ChanOf(BothDir, t) == ChanOf(BothDir, p), FuncOf([]Type{t}, nil, false) == FuncOf([]Type{p}, nil, false))
	fmt.Println("assign", SliceOf(t).AssignableTo(SliceOf(p)), SliceOf(p).AssignableTo(SliceOf(t)), SliceOf(t).ConvertibleTo(SliceOf(p)))
	fmt.Println("names", SliceOf(t), SliceOf(t).Elem() == t, SliceOf(t) == SliceOf(t), t == TypeFor[Any]())
	r, b := TypeOf(recv), TypeOf(both)
	fmt.Println("func", r == b, r.AssignableTo(b), b.AssignableTo(r), r.ConvertibleTo(b), b == TypeFor[func(chan int)](), r == TypeFor[func(<-chan int)](), r == TypeFor[func(chan int)]())
	lr, lb := func(c <-chan int) {}, func(c chan int) {}
	fmt.Println("lit", TypeOf(lr) == r, TypeOf(lb) == b, TypeOf(lr) == b, TypeOf(lb) == r)
	fmt.Println("gen", via[func(chan int)]() == b, of(recv) == r, of(both) == b, of(recv) == b, of(lr) == TypeOf(lr), of(lb) == TypeOf(lb))
	m := TypeOf(M{})
	fmt.Println("method", m.Method(0).Type == m.Method(1).Type, m.Method(0).Type.In(1) == m.Method(1).Type.In(1), TypeOf(M.Recv) == TypeOf(M.Both), TypeOf(M{}.Recv) == r, TypeOf(M{}.Both) == b)
}
