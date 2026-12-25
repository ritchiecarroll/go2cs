// Conversions to an interface inside a generic function, where a type parameter is part of the pair: an interface to one
// with the same methods that does not embed it, and a generic type to an interface over something made of its parameters.
package main

import "fmt"

// Interfaces to interfaces.

type footer interface{ foo() int }
type Tagged[T any] interface{ foo() int }
type Pair[K comparable, V any] interface{ foo() int }
type Holder[T any] interface{ get() T }
type Keeper[T any] interface{ get() T }

type num int

func (x num) foo() int { return int(x) }
func (x num) get() num { return x }

func named[T any](x Tagged[T]) footer                                 { return x }
func anonymous[T any](x Tagged[T]) interface{ foo() int }             { return x }
func fromAnonymous[T any](x interface{ foo() int }) Tagged[T]         { return x }
func toGeneric[T any](x footer) Tagged[T]                             { return x }
func sameArguments[T any](x Holder[T]) Keeper[T]                      { return x }
func anonymousOverT[T any](x Holder[T]) interface{ get() T }          { return x }
func fromAnonymousOverT[T any](x interface{ get() T }) Holder[T]      { return x }
func toPair[K comparable, V any](x footer) Pair[K, V]                 { return x }
func fromPair[K comparable, V any](x Pair[K, V]) footer               { return x }
func swapped[K, V comparable](x Pair[K, V]) Pair[V, K]                { return x }
func results[T any](x Tagged[T], y footer) (footer, Tagged[T], error) { return x, y, nil }

func local[T any](x any) footer {
	type inner interface{ foo() int }
	return x.(inner)
}

func toLocal[T any](x footer) int {
	type inner interface{ foo() int }
	var l inner = x
	return l.foo()
}

func throughLocal[T any](x Holder[T]) T {
	type inner interface{ get() T }
	var l inner = x
	var k Keeper[T] = l
	return k.get()
}

type Lister[T any] interface {
	Len() int
	At(int) T
}
type list[T any] []T

func (l list[T]) Len() int   { return len(l) }
func (l list[T]) At(i int) T { return l[i] }

func size(x interface{ Len() int }) int { return x.Len() }
func total[T any](x Lister[T]) int      { return size(x) }

func interfaces() {
	fmt.Println(named[int](num(1)), anonymous[int](num(2)), fromAnonymous[int](num(3)), toGeneric[string](num(4)))
	fmt.Println(sameArguments[num](num(5)), anonymousOverT[num](num(6)), fromAnonymousOverT[num](num(7)).get())
	fmt.Println(toPair[int, string](num(8)), fromPair[int, string](num(9)), swapped[int, string](num(10)))
	fmt.Println(results[bool](num(11), num(12)))
	fmt.Println(local[int](num(13)), toLocal[string](num(14)), throughLocal[num](num(15)))
	fmt.Println(total[int](list[int]{1, 2, 3}), total[string](list[string]{"a"}))

	// The value inside is the one that went in, and nil stays nil.
	fmt.Println(anonymous[int](num(2)) == num(2), toGeneric[int](num(4)) == num(4), swapped[int, int](num(1)).(num))
	fmt.Println(anonymous[int](nil) == nil, toGeneric[int](nil) == nil, swapped[int, bool](nil) == nil)
}

// Generic types to interfaces over something else than their bare parameters.

type Value[T any] interface{ Get() T }
type Func[A, B any] interface{ Apply(A) B }
type Finder[K comparable, V any] interface{ Find(K) (V, bool) }
type Sizer interface{ Size() int }

type once[T any] struct{ v []T }

func (o once[T]) Get() []T { return o.v }

type cell[T any] struct {
	v map[string]T
	n int
}

func (c *cell[T]) Get() map[string]T { c.n++; return c.v }
func (c *cell[T]) Count() int        { return c.n }

type lens[A any] struct{ k int }

func (l lens[A]) Apply(x []A) any { return len(x) * l.k }

type fn[A, B any] func(A) B

func (f fn[A, B]) Apply(a []A) []B {
	var r []B
	for _, x := range a {
		r = append(r, f(x))
	}
	return r
}

type box[T any] struct{ v T }

func (x box[T]) Get() T    { return x.v }
func (x box[T]) Size() int { return 1 }

type ref[T any] struct{ v T }

func (x *ref[T]) Get() T    { return x.v }
func (x *ref[T]) Size() int { return 2 }

type table[K comparable, V any] struct{ m map[K][]V }

func (t table[K, V]) Find(k K) ([]V, bool) { v, ok := t.m[k]; return v, ok }

func toSlice[T any](v []T) Value[[]T]                      { return once[T]{v} }
func toMap[T any](v map[string]T) Value[map[string]T]      { return &cell[T]{v: v} }
func toFunc[T any](k int) Func[[]T, any]                   { return lens[T]{k} }
func mapper[A, B any](f func(A) B) Func[[]A, []B]          { return fn[A, B](f) }
func boxed[T any](v []T) Value[[]T]                        { return box[[]T]{v} }
func pointed[T any](v []T) Value[[]T]                      { return &ref[[]T]{v} }
func sizes[T any](v []T) (Sizer, Sizer)                    { return box[[]T]{v}, &ref[map[string]T]{} }
func nested[T any](v T) Value[Value[T]]                    { return box[Value[T]]{box[T]{v}} }
func find[K comparable, V any](k K, v ...V) Finder[K, []V] { return table[K, V]{map[K][]V{k: v}} }
func nilCell[T any]() Value[map[string]T] {
	var p *cell[T]
	return p
}

func genericTypes() {
	fmt.Println(toSlice([]int{1, 2}).Get(), toSlice([]string{"x"}).Get())
	m := toMap(map[string]int{"k": 7})
	fmt.Println(m.Get(), m.Get(), m.(interface{ Count() int }).Count(), nilCell[int]() == nil)
	fmt.Println(toFunc[string](3).Apply([]string{"a", "b"}))
	fmt.Println(mapper(func(i int) string { return fmt.Sprint(i * i) }).Apply([]int{1, 2, 3}))
	fmt.Println(boxed([]int{1}).Get(), pointed([]string{"j"}).Get(), nested(5).Get().Get())
	a, b := sizes([]int{1})
	fmt.Println(a.Size(), b.Size())
	fmt.Println(find("a", 1, 2).Find("a"))
	fmt.Println(find(1, "z").Find(2))
	_, isOnce := toSlice([]int{}).(once[int])
	_, isCell := m.(*cell[int])
	fmt.Printf("%v %v %T %T\n", isOnce, isCell, m, toSlice([]int{}))
}

func main() {
	interfaces()
	genericTypes()
}
