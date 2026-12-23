// GenericReceiversSameMethod guards two generic types of one package that have a pointer method of one name, where a
// record for reflect names the method by its C# parameter types: an array result, an array parameter, a channel
// direction. Both receivers are a ж of a type built from a type parameter, which the record can spell only as ж<>, so
// go2cs-gen refused the record as naming two methods (GO2CS0003) and the package did not build
// (go.opentelemetry.io/otel/sdk/metric's bound maps, whose pin methods hold a lock by a defer).
package main

import (
	"fmt"
	"reflect"
	"sync"
)

type one[V any] struct {
	mu sync.Mutex
	v  V
}

type two[V any] struct {
	mu sync.Mutex
	m  [2]one[V]
}

func (o *one[V]) pin(f func(*V)) *V {
	o.mu.Lock()
	defer o.mu.Unlock()
	f(&o.v)
	return &o.v
}

func (t *two[V]) pin(f func(*V)) [2]*V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return [2]*V{t.m[0].pin(f), t.m[1].pin(f)}
}

// Both methods have a record of their own.
func (o *one[V]) pad(a [3]int) [3]int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return a
}

func (t *two[V]) pad(a [5]int) [4]int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return [4]int(a[1:])
}

func (o *one[V]) feed(c chan V) <-chan V {
	o.mu.Lock()
	defer o.mu.Unlock()
	c <- o.v
	return c
}

func (t *two[V]) feed(c chan V) chan<- V {
	t.mu.Lock()
	defer t.mu.Unlock()
	c <- t.m[1].v
	return c
}

// A longer method of the same name, whose last parameter is a type the shorter one's receiver could be.
func (o *one[V]) join(f func(V) int) [1]int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return [1]int{f(o.v)}
}

func (t *two[V]) join(f func(V) int, p *one[V]) [2]int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return [2]int{p.join(f)[0], t.m[1].join(f)[0]}
}

// One of the two has no defer: its receiver is a ref, and its ж form is an overload another generator adds.
func (o *one[V]) mix(c chan V, a [3]V) (<-chan V, [6]V) {
	o.v = a[1]
	return c, [6]V{o.v}
}

func (t *two[V]) mix(c chan V, a [3]V) (chan<- V, [7]V) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return c, [7]V{t.m[0].v}
}

// Neither of the two has one.
func (o *one[V]) raw(c chan V, a [3]V) (<-chan V, [8]V) {
	o.v = a[2]
	return c, [8]V{o.v}
}

func (t *two[V]) raw(c chan V, a [2]V) (chan<- V, [9]V) {
	t.m[1].v = a[0]
	return c, [9]V{t.m[1].v}
}

func signature(f any) string {
	t := reflect.TypeOf(f)
	s := ""
	for i := range t.NumIn() {
		if t.In(i).Kind() == reflect.Array {
			s += fmt.Sprint(" in ", t.In(i).Len())
		}
	}
	for i := range t.NumOut() {
		switch t.Out(i).Kind() {
		case reflect.Array:
			s += fmt.Sprint(" out ", t.Out(i).Len())
		case reflect.Chan:
			s += " " + t.Out(i).ChanDir().String()
		}
	}
	return s
}

func main() {
	var t two[int]
	n := 0
	r := t.pin(func(p *int) { n++; *p = n })
	fmt.Println(*r[0], *r[1], len(r))
	fmt.Println(t.m[0].pad([3]int{1, 2, 3}), t.pad([5]int{1, 2, 3, 4, 5}))

	c := make(chan int, 2)
	fmt.Println(<-t.m[0].feed(c))
	t.feed(c)
	fmt.Println(<-c)
	fmt.Println(t.m[0].join(func(v int) int { return v * 10 }), t.join(func(v int) int { return v * 10 }, &t.m[0]))

	_, m1 := t.m[0].mix(c, [3]int{7, 8, 9})
	_, m2 := t.mix(c, [3]int{7, 8, 9})
	_, r1 := t.m[0].raw(c, [3]int{7, 8, 9})
	_, r2 := t.raw(c, [2]int{7, 8})
	fmt.Println(m1, m2, r1, r2)

	fmt.Println("What reflect reads of each:")
	fmt.Println("pin", signature((*one[int]).pin), signature((*two[int]).pin))
	fmt.Println("pad", signature((*one[int]).pad), signature((*two[int]).pad))
	fmt.Println("feed", signature((*one[int]).feed), signature((*two[int]).feed))
	fmt.Println("join", signature((*one[int]).join), signature((*two[int]).join))
	fmt.Println("mix", signature((*one[int]).mix), signature((*two[int]).mix))
	fmt.Println("raw", signature((*one[int]).raw), signature((*two[int]).raw))
}
