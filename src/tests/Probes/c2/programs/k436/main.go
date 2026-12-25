package main

import "fmt"

func Wrap[T any](v T) struct{ V T } { return struct{ V T }{v} }

func WrapPtr[T any](v T) *struct{ P T } { return &struct{ P T }{v} }

func WrapList[T any](v ...T) []struct{ L T } {
	var out []struct{ L T }
	for _, x := range v {
		out = append(out, struct{ L T }{x})
	}
	return out
}

func WrapMap[K comparable, V any](k K, v V) map[K]struct {
	V V
	N int
} {
	return map[K]struct {
		V V
		N int
	}{k: {v, 1}}
}

func Take[T any](x struct{ X T }) T { return x.X }

func Both[T any](x struct{ B T }) struct{ B T } { x.B = *new(T); return x }

type Box[T any] struct{ v T }

func (b Box[T]) Get() struct{ G T } { return struct{ G T }{b.v} }

func (b *Box[T]) Set(x struct{ S T }) { b.v = x.S }

func Make[T any]() func(T) struct{ F T } { return func(v T) struct{ F T } { return struct{ F T }{v} } }

func Iface[T any](v interface{ Get() T }) T { return v.Get() }

type num struct{}

func (num) Get() int { return 9 }

func Named[T any](v T) (r struct{ R T }, err error) { r.R = v; return }

func small[T any](v T) struct{ v T } { return struct{ v T }{v} }

func main() {
	fmt.Println(Wrap(1), Wrap("s").V, WrapPtr(2).P, WrapList(1, 2), WrapMap("a", 2.5))
	fmt.Println(Take(struct{ X int }{4}), Both(struct{ B string }{"x"}))
	b := Box[int]{5}
	b.Set(struct{ S int }{6})
	fmt.Println(b.Get(), b.Get().G, Make[int]()(3).F, Iface[int](num{}))
	r, err := Named(true)
	fmt.Println(r, err, small(1))
	fmt.Printf("%T\n", Wrap(1))
}
