// GenericNamedPointers: a named pointer type with type parameters, `type ref[T any] *T`, a defined type over an
// instantiation of one, and a pointer type that a generic function or method declares, which is a type of its own for each
// instantiation of the function. foreign.go has the same over another package's types, and unnamed.go over unnamed structs.
package main

import (
	"fmt"
	"reflect"
)

type pair struct{ a, b int }

// A generic named pointer type.
type ref[T any] *T

// A defined type over an instantiation, and a generic one over another.
type pairRef ref[pair]
type again[T any] ref[T]

type num interface{ ~int | ~int64 }

// A constraint on the parameter.
type count[N num] *N

// Two parameters, one used.
type tagged[K comparable, V any] *V

// The pointee names the parameter inside another type.
type list[T any] *[]T
type table[K comparable, V any] *map[K]V
type block[T any] *[3]T

type node[T any] struct {
	val  T
	next link[T]
}

// Mutually recursive with a struct.
type link[T any] *node[T]

func sum[T num](head link[T]) (total T) {
	for p := head; p != nil; p = p.next {
		total += p.val
	}

	return total
}

func set[T any](p ref[T], v T) { *p = v }

func get[T any](p ref[T]) (v T, ok bool) {
	if p == nil {
		return v, false
	}

	return *p, true
}

func bump[N num](c count[N]) N { *c += 2; return *c }

// Types of a function.
func local[T any]() any {
	type ptr *int
	return ptr(nil)
}

func localLive[T any](n *int) any {
	type ptr *int
	return ptr(n)
}

func named[T any](v T) (any, T) {
	type pt *T
	p := pt(&v)
	*p = v
	var q pt = p
	return q, *q
}

func inner[K comparable, V any](k K, v V) string {
	type entry struct {
		k K
		v V
	}
	type ep *entry
	e := entry{k, v}
	p := ep(&e)
	p.v = v
	return fmt.Sprintf("%v %v %T", p.k, p.v, p)
}

type box[T any] struct{ v T }

func (b *box[T]) typed() any {
	type vp *T
	return vp(&b.v)
}

func main() {
	x := 1
	p := ref[int](&x)
	set(p, 5)
	fmt.Println(x, *p, p == ref[int](&x), p != nil)
	fmt.Println(get(p))
	fmt.Println(get(ref[string](nil)))
	fmt.Printf("%T %T\n", p, ref[string](nil))

	pr := pairRef(&pair{1, 2})
	pr.a = 7
	fmt.Println(pr.a, pr.b, *pr)
	fmt.Printf("%T\n", pr)
	ag := again[pair](pr)
	ag.b = 9
	fmt.Println(*pr, (*pair)(ag) == (*pair)(pr))
	fmt.Printf("%T\n", ag)

	n := int64(40)
	fmt.Println(bump(count[int64](&n)), n)
	fmt.Printf("%T\n", count[int64](&n))

	s := "v"
	t := tagged[int, string](&s)
	*t += "w"
	fmt.Println(s)
	fmt.Printf("%T\n", t)

	xs := []int{1, 2}
	l := list[int](&xs)
	*l = append(*l, 3)
	(*l)[0] = 10
	fmt.Println(xs, len(*l))
	m := map[string]int{}
	tb := table[string, int](&m)
	(*tb)["a"] = 1
	fmt.Println(m, len(*tb))
	arr := [3]int{1, 2, 3}
	bl := block[int](&arr)
	bl[1] = 20
	for i, v := range bl {
		fmt.Print(i, "=", v, " ")
	}
	fmt.Println(arr, len(bl), bl[1:])
	fmt.Printf("%T %T %T\n", l, tb, bl)

	var head link[int]
	for i := 1; i <= 4; i++ {
		head = &node[int]{i, head}
	}
	fmt.Println(sum(head), head.next.val)
	fmt.Printf("%T\n", head)

	fmt.Println(local[int]() == local[int](), local[int]() == local[string]())
	fmt.Println(localLive[int](&x) == localLive[int](&x), localLive[int](&x) == localLive[string](&x))
	fmt.Printf("%T %T\n", local[int](), local[string]())
	a, v := named("str")
	fmt.Printf("%T %v\n", a, v)
	fmt.Println(inner("k", 2.5))
	fmt.Printf("%T %T\n", (&box[int]{3}).typed(), (&box[string]{"x"}).typed())

	switch any(p).(type) {
	case *int:
		fmt.Println("*int")
	case ref[string]:
		fmt.Println("ref[string]")
	case ref[int]:
		fmt.Println("ref[int]")
	}

	rt := reflect.TypeOf(p)
	fmt.Println(rt, rt.Name(), rt.Kind(), rt.Elem(), reflect.TypeOf(pr).Name(), reflect.TypeOf(local[int]()).Name())
	rv := reflect.ValueOf(p)
	rv.Elem().SetInt(77)
	fmt.Println(x, reflect.Zero(rt).IsNil())

	keys := map[ref[int]]string{p: "p", nil: "nil"}
	fmt.Println(keys[ref[int](&x)], keys[nil], len(keys))
	ps := []ref[int]{p, nil}
	for _, e := range ps {
		fmt.Print(e == nil, " ")
	}
	fmt.Println()
	func() {
		defer func() { fmt.Println(recover()) }()
		var z ref[int]
		*z = 1
	}()
	foreign()
	unnamed()
}
