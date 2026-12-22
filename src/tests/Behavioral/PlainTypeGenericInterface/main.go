package main

import "fmt"

// A type with no type parameters converted to a generic interface inside a generic function: None implements Option[T]
// for every T, because Option's methods do not name T.

type Option[T any] interface {
	sealed()
	Name() string
}

type Some[T any] struct{ val T }

func (s Some[T]) sealed()      {}
func (s Some[T]) Name() string { return fmt.Sprint("some ", s.val) }

type None struct{ why string }

func (None) sealed()        {}
func (n None) Name() string { return "none" + n.why }

type Count struct{ n int }

func (c *Count) sealed()      {}
func (c *Count) Name() string { c.n++; return fmt.Sprint("count ", c.n) }

type Code int

func (Code) sealed()        {}
func (c Code) Name() string { return fmt.Sprint("code ", int(c)) }

type Pair[K comparable, V any] interface{ Name() string }

func find[T any](v T, ok bool) Option[T] {
	if ok {
		return Some[T]{v}
	}
	return None{}
}

func pointer[T any](c *Count) (Option[T], error) { return c, nil }
func code[T any]() (o Option[T])                 { o = Code(7); return }
func pair[K comparable, V any]() Pair[K, V]      { return None{" pair"} }
func swap[V any, K comparable]() Pair[K, V]      { return None{" swap"} }
func list[T any]() []Option[T]                   { return []Option[T]{None{"1"}, &Count{}, Code(1)} }
func show[T any](o Option[T]) string             { return o.Name() }
func argument[T any]() string                    { return show[T](None{" argument"}) }

// Outer and Deep promote Name, Outer from a struct and Deep through a pointer.
type Inner struct{ n int }

func (i *Inner) sealed()      {}
func (i *Inner) Name() string { i.n++; return fmt.Sprint("inner ", i.n) }

type Outer struct{ Inner }
type Deep struct{ *Outer }
type Arr [2]int

func (Arr) sealed()        {}
func (a Arr) Name() string { return fmt.Sprint("arr ", a[0], a[1]) }

func outer[T any](o *Outer) Option[T] { return o }
func deep[T any](o *Outer) Option[T]  { return Deep{o} }
func arr[T any]() Option[T]           { return Arr{1, 2} }

type box[T any] struct{ o Option[T] }

func (b *box[T]) reset() { b.o = None{" reset"} }

func methodValue[T any]() func() string {
	var o Option[T] = None{" value"}
	return o.Name
}

func kind(v any) string {
	switch v := v.(type) {
	case None:
		return "None" + v.why
	case *Count:
		return "*Count"
	case Code:
		return "Code"
	case Some[int]:
		return "Some[int]"
	}
	return "other"
}

func main() {
	a, b := find(1, true), find(1, false)
	fmt.Println(a.Name(), b.Name(), kind(a), kind(b))
	fmt.Printf("%T %T %v %+v\n", a, b, a, b)
	n, ok := b.(None)
	fmt.Println(n, ok, b == Option[int](None{}), b == find(2, false), b == a, any(b) == any(None{}))

	c := &Count{}
	p, err := pointer[string](c)
	p.Name()
	fmt.Println(p.Name(), c.n, err, p.(*Count) == c, kind(p), p == Option[string](c))
	fmt.Println(code[bool]().Name(), kind(code[bool]()), code[bool]() == Option[bool](Code(7)))
	fmt.Println(pair[string, int]().Name(), swap[int, string]().Name())

	for _, o := range list[float64]() {
		fmt.Print(o.Name(), " ", kind(o), "; ")
	}
	fmt.Println(argument[int](), methodValue[int]()())

	in := &Outer{}
	fmt.Println(outer[int](in).Name(), deep[int](in).Name(), in.n, arr[int]().Name(), arr[int]() == Option[int](Arr{1, 2}))

	x := box[int]{}
	x.reset()
	fmt.Println(x.o.Name(), x)

	m := map[Option[int]]string{find(0, false): "none", find(5, true): "five"}
	fmt.Println(m[None{}], m[Some[int]{5}], len(m))
}
