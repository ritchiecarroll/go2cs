// One pointer type goes to generic functions constrained by the Object of api, of meta, of v1/api and of this package. The class
// that carries it there is named from the pointer's type and the interface, and four classes had one name (CS0102).
package main

import (
	"fmt"

	"PointerUnderConstraintsOfOneName/api"
	"PointerUnderConstraintsOfOneName/gen"
	"PointerUnderConstraintsOfOneName/meta"
	v1 "PointerUnderConstraintsOfOneName/v1/api"
)

type Object interface{ Main() string }

type item struct{ s string }

func (i *item) Name() string { i.s += "."; return "name " + i.s }
func (i *item) Kind() string { return "kind " + i.s }
func (i *item) Main() string { return "main " + i.s }
func (i *item) Version() int { return len(i.s) }
func (i *item) Get() float64 { return 1.5 }

type box[T any] struct{ v T }

func (b *box[T]) Name() string { return fmt.Sprint("box ", b.v) }
func (b *box[T]) Kind() string { return fmt.Sprintf("kind %T", b.v) }
func (b *box[T]) Get() T       { return b.v }

func one[T api.Object](t T) string          { return t.Name() }
func two[T meta.Object](t T) string         { return t.Kind() }
func own[T Object](t T) string              { return t.Main() }
func three[T v1.Object](t T) int            { return t.Version() }
func same[T api.Object](a, b T) (T, string) { return b, fmt.Sprintf("%T", a) }
func getA[V any, T api.Closed[V]](t T) V    { return t.Get() }
func getM[V any, T meta.Closed[V]](t T) V   { return t.Get() }
func ptr[T meta.Object](p *T) string        { return (*p).Kind() }
func as[T api.Object](t T) (any, bool)      { _, ok := any(t).(meta.Object); return t, ok }
func eq[T interface {
	comparable
	api.Object
}](a, b T) bool {
	return a == b
}

func main() {
	i := &item{"x"}
	fmt.Println(one(i), two(i), own(i), three(i))
	fmt.Println(gen.Both(i, i), api.Own(i), meta.Own(i), v1.Own(i))
	j, name := same(i, &item{"y"})
	fmt.Println(j.s, name, i.s)
	a, m := &api.Node{}, &meta.Node{S: "s"}
	fmt.Println(one(a), two(a), one(m), two(m), a.N, api.Own(m), meta.Own(a))
	fmt.Println(getA[int](a), getM[string](m), getA[float64](i), getM[float64](i), getA[string](m), getM[int](a))
	b := &box[int]{3}
	fmt.Println(one(b), two(b), one(&box[string]{"q"}), getA[int](b), getM[int](b))
	p := gen.NewPod("p")
	fmt.Println(gen.Here(p), one(p), two(p), gen.Both(p, i))
	fmt.Println(ptr(&i), eq(i, i), eq(i, j))
	v, ok := as(i)
	fmt.Printf("%T %v %v\n", v, ok, v == any(i))
	func() {
		type item = box[bool]
		x := &item{true}
		fmt.Println(one(x), two(x))
	}()
	f, g := one[*item], two[*item]
	fmt.Println(f(j), g(j))
	defer func() { fmt.Println(recover() != nil) }()
	fmt.Println(two[*item](nil))
}
