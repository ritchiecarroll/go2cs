package main

import "fmt"

type Value[T any] interface{ Get() T }
type Func[A, B any] interface{ Apply(A) B }

type once[T any] struct{ v []T }

func (o once[T]) Get() []T { return o.v }

type cell[T any] struct {
	v map[string]T
	n int
}

func (c *cell[T]) Get() map[string]T { c.n++; return c.v }
func (c *cell[T]) Count() int         { return c.n }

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

type list[T any] []T

func (l list[T]) Get() []T { return l }

func a[T any](v []T) Value[[]T]                   { return once[T]{v} }
func b[T any](v map[string]T) Value[map[string]T] { return &cell[T]{v: v} }
func c[T any](k int) Func[[]T, any]               { return lens[T]{k} }
func d[A, B any](f func(A) B) Func[[]A, []B]      { return fn[A, B](f) }
func e[T any](v ...T) Value[[]T]                  { return list[T](v) }
func f[T any]() Value[map[string]T] {
	var p *cell[T]
	return p
}
func g[T any](p *cell[T]) Value[map[string]T] { return p }
func use[T any](v Value[[]T]) int            { return len(v.Get()) }
func h[T any](v []T) int                     { return use[T](once[T]{v}) + use(e(v...)) }

type box[T any] struct{ v T }

func (x box[T]) Get() T { return x.v }

type pbox[T any] struct{ v T }

func (x *pbox[T]) Get() T { return x.v }

type sizer interface{ Size() int }

func (x box[T]) Size() int   { return 1 }
func (x *pbox[T]) Size() int { return 2 }

func i[T any](v []T) Value[[]T]           { return box[[]T]{v} }
func j[T any](v []T) Value[[]T]           { return &pbox[[]T]{v} }
func k[T any](v []T) (sizer, sizer)       { return box[[]T]{v}, &pbox[map[string]T]{} }
func l[T any](v T) Value[Value[T]]        { return box[Value[T]]{box[T]{v}} }

type kv[K comparable, V any] interface{ Find(K) (V, bool) }
type table[K comparable, V any] struct{ m map[K][]V }

func (t table[K, V]) Find(k K) ([]V, bool) { v, ok := t.m[k]; return v, ok }
func n[K comparable, V any](k K, v ...V) kv[K, []V] { return table[K, V]{map[K][]V{k: v}} }

func main() {
	fmt.Println(i([]int{1}).Get(), j([]string{"j"}).Get(), l(5).Get().Get())
	s1, s2 := k([]int{1})
	fmt.Println(s1.Size(), s2.Size())
	fmt.Println(n("a", 1, 2).Find("a"))
	fmt.Println(n(1, "z").Find(2))

	fmt.Println(a([]int{1, 2}).Get(), a([]string{"x"}).Get())
	m := b(map[string]int{"k": 7})
	fmt.Println(m.Get(), m.Get(), m.(interface{ Count() int }).Count())
	fmt.Println(c[string](3).Apply([]string{"a", "b"}))
	fmt.Println(d(func(i int) string { return fmt.Sprint(i * i) }).Apply([]int{1, 2, 3}))
	fmt.Println(e(1.5, 2.5).Get(), h([]int{1, 2, 3}))
	fmt.Println(f[int]() == nil)
	p := &cell[int]{}
	q := g(p)
	q.Get()
	fmt.Println(p.n, q == Value[map[string]int](p))
	_, ok := q.(*cell[int])
	_, ok2 := a([]int{}).(once[int])
	fmt.Println(ok, ok2)
	fmt.Printf("%T %T\n", q, a([]int{}))
}
