// A generic function returns a value as a generic interface over its own type parameter, and the value's type does not take that
// parameter as it is: one instantiation of a generic type, a type that implements the interface for some arguments only, or one
// that puts the parameter in a slice. No class that go2cs-gen writes can carry it, and golib builds the adapter at run time.
package main

import (
	"fmt"

	"FixedTypeAsGenericInterface/lib"
)

type Option[T any] interface{ Name() string }
type Some[T any] struct{ v T }
type None struct{}
type Ptr[T any] struct{ v T }

func (s Some[T]) Name() string { return fmt.Sprintf("some %v", s.v) }
func (None) Name() string      { return "none" }
func (p *Ptr[T]) Name() string { return fmt.Sprintf("ptr %v", p.v) }

type Getter[K comparable, V any] interface{ Get() V }
type One struct{}
type Pair[A, B any] struct {
	a A
	b B
}

func (One) Get() int        { return 1 }
func (p Pair[A, B]) Get() B { return p.b }

func inst[T any]() Option[T]                   { return Some[int]{3} }
func instPtr[T any]() Option[T]                { return &Ptr[string]{"s"} }
func instOwn[T any](v T) Option[T]             { return Some[T]{v} }
func instBoth[T any](v T) Option[T]            { return Some[[]T]{[]T{v}} }
func none[T any]() Option[T]                   { return None{} }
func one[K comparable]() Getter[K, int]        { return One{} }
func pair[K comparable](k K) Getter[K, string] { return Pair[int, string]{1, "p"} }
func pairK[K comparable](k K) Getter[K, K]     { return Pair[int, K]{1, k} }
func foreign[T any]() Option[T]                { return lib.Some[bool]{} }
func foreignIf[T any]() lib.Option[T]          { return Some[int]{4} }
func foreignBoth[T any]() lib.Option[T]        { return lib.Some[int]{V: 4} }

type S struct{ n int }

func (s *S) Same(o *S) bool { return s == o }

type I[T I[T]] interface{ Same(T) bool }

type Fn[T any] func() T
type FnI func() string
type M map[string]int
type Setter[T any] interface{ Set(T) }
type box[T any] struct{ v T }

func (f Fn[T]) Name() string { return "fn" }
func (f FnI) Name() string   { return "fni " + f() }
func (m M) Get() int         { return m["a"] }
func (b *box[T]) Set(v T)    { b.v = v }
func (b box[T]) Get() T      { return b.v }

func nilPtr[T any]() Option[T]                       { var p *Ptr[string]; return p }
func ptrVar[T any](p *Ptr[int]) Option[T]            { return p }
func fnFixed[T any]() Option[T]                      { return Fn[int](func() int { return 1 }) }
func fnPlain[T any]() Option[T]                      { return FnI(func() string { return "x" }) }
func mapGet[K comparable]() Getter[K, int]           { return M{"a": 6} }
func boxSet[T any](b *box[[]T]) Setter[[]T]          { return b }
func boxGet[K comparable, T any](v T) Getter[K, []T] { return box[[]T]{[]T{v}} }
func boxGetK[K comparable]() Getter[K, string]       { return box[string]{"b"} }
func assign[T any]() (o Option[T]) {
	o = Some[int]{7}
	var list []Option[T]
	list = append(list, Some[bool]{true}, &Ptr[int]{8}, None{}, o)
	m := map[string]Option[T]{"a": Some[string]{"m"}}
	s := struct{ o Option[T] }{Some[uint8]{9}}
	for _, each := range list {
		fmt.Print(each.Name(), ", ")
	}
	fmt.Print(m["a"].Name(), ", ", s.o.Name(), ", ", take[T](Some[int8]{1}), "; ")
	return
}
func take[T any](o Option[T]) string { return o.Name() }
func deferred[T any]() string {
	f := func() Option[T] { return Some[int]{5} }
	return f().Name()
}

type holder[T any] struct{ o Option[T] }

func (h *holder[T]) set()          { h.o = Some[int]{11} }
func (h holder[T]) get() Option[T] { return Some[string]{"held"} }

func two[A, B any](a A, b B) (Getter[string, A], Option[B]) { return Pair[int, A]{1, a}, Some[A]{a} }

func main() {
	fmt.Println(inst[string]().Name(), instPtr[int]().Name(), instOwn("x").Name(), instBoth(5).Name(), none[bool]().Name())
	fmt.Println(one[string]().Get(), pair("k").Get(), pairK(2.5).Get())
	fmt.Println(foreign[int]().Name(), foreignIf[int]().Name(), foreignBoth[string]().Name())
	_, isSome := inst[string]().(Some[int])
	_, isOther := inst[string]().(Some[string])
	p, isPtr := instPtr[int]().(*Ptr[string])
	fmt.Println(isSome, isOther, isPtr, p.v)
	fmt.Printf("%T %T %T\n", inst[string](), one[string](), instBoth(1))
	var o Option[string] = inst[string]()
	o2 := inst[string]()
	fmt.Println(o == o2, o == none[string]())
	s := &S{}
	var i I[*S] = s
	fmt.Println(i.Same(s), i.Same((*S)(nil)))
	var w lib.I[*lib.W] = &lib.W{}
	fmt.Println(w.Same((*lib.W)(nil)))
	np := nilPtr[int]()
	_, isNil := np.(*Ptr[string])
	fmt.Println(np == nil, isNil, fmt.Sprintf("%T", np))
	pv := &Ptr[int]{1}
	ov := ptrVar[string](pv)
	pv.v = 2
	fmt.Println(ov.Name(), ov == ptrVar[string](pv), ov.(*Ptr[int]) == pv)
	fmt.Println(fnFixed[string]().Name(), fnPlain[int]().Name(), mapGet[bool]().Get())
	bs := &box[[]int]{}
	boxSet(bs).Set([]int{1, 2})
	fmt.Println(bs.v, boxGet[string](3).Get(), boxGetK[int]().Get())
	fmt.Println(assign[float64]().Name(), deferred[int]())
	var h holder[int]
	h.set()
	fmt.Println(h.o.Name(), h.get().Name())
	g1, o1 := two("a", 2)
	fmt.Println(g1.Get(), o1.Name())
	func() {
		defer func() { fmt.Println("recovered", recover() != nil) }()
		fmt.Println(np.Name())
	}()
	selfConstrained()
	choices()
}
