package main

import (
	"fmt"
	"reflect"
)

type one struct{ n int }

func (o one) Get() int { return o.n }

type two[T any] struct {
	n int
	t T
}

func (o *two[T]) Both() (int, T) { return o.n, o.t }

type base[K any] struct{ k K }

func (b base[K]) Key() K { return b.k }

func faces[T any](t T) []any {
	type getter[E any] interface{ Get() E }
	type both[E any] interface{ Both() (E, T) }
	var g getter[int] = one{3}
	var b both[int] = &two[T]{4, t}
	n, v := b.Both()
	fmt.Println(g.Get(), n, v)
	_, ok := any(one{5}).(getter[int])
	_, bad := any(one{5}).(getter[string])
	fmt.Println(ok, bad)
	return []any{&b, []both[int]{b}, map[string]both[int]{}}
}

func embeds[T any](t T) any {
	type inner struct{ t T }
	type wrap[K any] struct {
		base[K]
		in  inner
		arr [2]K
		n   int
	}
	w := wrap[string]{base: base[string]{"key"}, in: inner{t}, n: 2}
	w.arr[1] = "last"
	fmt.Println(w.Key(), w.k, w.in.t, w.arr, w.n)
	return w
}

type keyed[K any] interface{ Key() K }

type words interface{ Key() string }

// closed: only one instantiation of the local type has the method that the interface asks for.
func closed[T any](t T) {
	type wrap[K any] struct {
		base[K]
		n int
	}
	var k keyed[string] = wrap[string]{base[string]{"closed"}, 1}
	var w words = wrap[string]{base[string]{"words"}, 2}
	_, ok := any(wrap[int]{}).(words)
	fmt.Println(k.Key(), w.Key(), k.(wrap[string]).n, ok)
}

// tagged: the promoted method is the same for every instantiation.
func tagged[T any](t T) fmt.Stringer {
	type tag[K any] struct {
		label
		k K
	}
	return tag[int]{label{"tag"}, 4}
}

type label struct{ s string }

func (l label) String() string { return l.s }

func name[T any](v T) string { return fmt.Sprintf("%T", pair[T, []T]{a: v}) }

func closures[T any](t T) any {
	f := func(n int) any {
		type box[K any] struct {
			k K
			t T
		}
		p := &box[int]{n, t}
		fmt.Println(name(*p), name(p))
		return *p
	}
	return f(1)
}

func two2[A, B any]() any {
	type box[K any, V comparable] struct {
		k K
		v V
	}
	return box[A, string]{v: "v"}
}

func shadow[T any](t T) string {
	type loc struct{ t T }
	type gen[K any] struct{ l loc }
	return fmt.Sprintf("%T %T %T", gen[int]{}, pair[loc, gen[string]]{}, pair[gen[loc], int]{})
}

func plainLocals() {
	type loc struct{ n int }
	type unused struct{}
	{
		type loc struct{ s string }
		fmt.Printf("%T %T %T\n", loc{}, pair[loc, int]{}, []pair[*loc, unused]{})
	}
	fmt.Printf("%T %T\n", loc{}, pair[map[string]loc, int]{})
	fmt.Println(reflect.TypeOf(loc{}).Name(), reflect.TypeOf(pair[loc, int]{}).Name())
}

func after() {
	type loc struct{ n int }
	fmt.Printf("%T %v\n", base[loc]{}, base[loc]{})
}

func getters() any {
	type getter interface{ Get() int }
	return []getter{one{6}}
}

// declared: an interface type declared in a function is not the unnamed interface with its methods, nor one of the same name in
// another function.
func declared() {
	_, unnamed := getters().([]interface{ Get() int })
	type getter interface{ Get() int }
	_, another := getters().([]getter)
	var g interface{ Get() int } = one{7}
	var h getter = g
	_, back := any([]interface{ Get() int }{h}).([]getter)
	fmt.Println(unnamed, another, back, h.Get(), h == g)
	fmt.Printf("%T %T\n", getters(), []interface{ Get() int }{g})
}

func forms() {
	declared()
	x, y := faces(1), faces("s")
	for i := range x {
		fmt.Printf("%T %T %v\n", x[i], y[i], reflect.TypeOf(x[i]) == reflect.TypeOf(y[i]))
	}
	e1, e2 := embeds(1), embeds(2.5)
	fmt.Printf("%T %T %v %v\n", e1, e2, e1, e1 == e2)
	closed(1)
	t1, t2 := tagged(1), tagged("s")
	fmt.Printf("%T %T %v %v\n", t1, t2, t1, t1 == t2)
	c1, c2 := closures(1), closures("s")
	fmt.Printf("%T %T %v\n", c1, c2, c1 == c2)
	fmt.Printf("%T %T\n", two2[int, bool](), two2[bool, int]())
	fmt.Println(two2[int, bool]() == two2[int, string](), two2[int, bool]() == two2[int, bool]())
	fmt.Println(shadow(1), shadow("s"))
	plainLocals()
	after()
	fmt.Println(reflect.TypeOf(e1).Name(), reflect.TypeOf(e1).PkgPath())
}
