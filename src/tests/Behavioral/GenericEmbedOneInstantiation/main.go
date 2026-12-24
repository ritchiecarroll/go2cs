// A struct that is generic and embeds another generic struct promotes its methods, in its own type parameters: `b[string, int]`
// promotes `val() V` of `a[V]` as `val() int`. One instantiation of such a struct is an interface that a second one is not, by
// value and by pointer.
package main

import (
	"errors"
	"fmt"

	"go2cs/GenericEmbedOneInstantiation/lib"
)

type a[V any] struct{ v V }

func (r *a[V]) get() V            { return r.v }
func (r *a[V]) set(v V)           { r.v = v }
func (r a[V]) val() V             { return r.v }
func (r a[V]) two(v V) (V, error) { return v, errors.New("e") }
func (r a[V]) many(v ...V) []V    { return append(v, r.v) }
func (r a[V]) fn(f func(V) V) V   { return f(r.v) }

type b[K, V any] struct {
	a[V]
	k K
}
type pb[V any] struct{ *a[V] }
type deep[V any] struct {
	n int
	b[string, []V]
}
type own[V any] struct {
	a[V]
	w V
}

func (o own[V]) val() V { return o.w }

type fo[V any] struct {
	lib.Box[V]
	z int
}
type foo[V any] struct{ *lib.Outer[V] }

type src[V any] interface{ get() V }
type emb[V any] struct {
	src[V]
	k V
}

type vals interface {
	val() int
	two(int) (int, error)
	many(...int) []int
	fn(func(int) int) int
}
type ptrs interface {
	vals
	get() int
	set(int)
}
type strs interface {
	val() string
	set(string)
}
type ints interface{ val() []int }
type libv interface {
	Val() int
	Many(...int) []int
	Map() map[string]int
}
type libp interface {
	libv
	Get() int
	Set(int)
}
type gen[V any] interface{ val() V }
type getInt interface{ get() int }

func vv(n string, i vals) {
	x, e := i.two(5)
	fmt.Println(n, i.val(), x, e, i.many(1, 2), i.many(), i.fn(func(k int) int { return k * 10 }))
}
func pp(n string, i ptrs) {
	i.set(i.get() + 1)
	vv(n, i)
}
func lv(n string, i libv)          { fmt.Println(n, i.Val(), i.Many(4, 5), i.Map()) }
func lp(n string, i libp)          { i.Set(i.Get() + 1); lv(n, i) }
func gv[V any](n string, g gen[V]) { fmt.Println(n, g.val()) }

func main() {
	x := b[string, int]{a[int]{1}, "k"}
	vv("value", x)
	pp("pointer", &x)
	pp("again", &x)
	y := b[int, string]{a[string]{"s"}, 4}
	var s strs = &y
	s.set("t")
	fmt.Println(s.val(), y.v)
	pe := pb[int]{&a[int]{7}}
	pp("pointer embed value", pe)
	pp("pointer embed pointer", &pe)
	fmt.Println(pe.v)
	var is ints = deep[int]{1, b[string, []int]{a[[]int]{[]int{8}}, "q"}}
	fmt.Println(is.val())
	d := &deep[int]{}
	d.v = []int{1, 2}
	is = d
	fmt.Println(is.val())
	o := own[int]{a[int]{1}, 2}
	vv("own", o)
	pp("own pointer", &o)
	f := fo[int]{lib.Box[int]{V: 3}, 1}
	lv("lib", f)
	lp("lib pointer", &f)
	fp := foo[int]{&lib.Outer[int]{Box: lib.Box[int]{V: 6}}}
	lp("lib outer", fp)
	lp("lib outer pointer", &fp)
	var g getInt = emb[int]{&a[int]{11}, 1}
	fmt.Println(g.get())
	g = &emb[int]{&a[int]{12}, 1}
	fmt.Println(g.get())
	gv[int]("gen", x)
	gv[int]("gen", &x)
	gv[string]("gen", y)
	gv[[]int]("gen", d)
	var an interface{ val() int } = x
	fmt.Println(an.val())
	an = &o
	fmt.Println(an.val())
	for _, e := range []any{x, &x, y, &y, pe, o, &o, f, d, fp} {
		_, v := e.(vals)
		_, p := e.(ptrs)
		_, st := e.(strs)
		_, l := e.(libp)
		_, i := e.(ints)
		_, gi := e.(gen[int])
		fmt.Printf("%T %v %v %v %v %v %v\n", e, v, p, st, l, i, gi)
	}
	var i1, i2 vals = x, x
	fmt.Println(i1.(b[string, int]).k, fmt.Sprintf("%T", i2))
	spawned()
}
