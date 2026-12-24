// GenericReceiversSameMethod guards two generic types of one package that have a pointer method of one name. A record
// for reflect names a method by its C# parameter types, where both receivers are the same open ж<>, so a record of the
// lengths in one's signature, or of its channels' directions, would name both: go2cs-gen refused it as an error, and the
// package did not build (go.opentelemetry.io/otel/sdk/metric's two bound maps, whose pin methods hold a lock by a
// defer), or golib refused it when reflect first read the package's records, which ended the program. Such a record
// is left out, and the others of the package are read as before.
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

// The record of two's result.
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

// The record of a func-typed parameter.
func (o *one[V]) visit(f func([2]V)) {
	o.mu.Lock()
	defer o.mu.Unlock()
	f([2]V{o.v})
}

func (t *two[V]) visit(f func([3]V)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	f([3]V{1: t.m[1].v})
}

// Without a defer one's receiver is a ref, and its ж form is an overload that another generator adds.
func (o *one[V]) both(v V) [2]V {
	o.v = v
	return [2]V{o.v, v}
}

func (t *two[V]) both(v V) [3]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return [3]V{t.m[0].v, t.m[1].v, v}
}

// A value receiver has such an overload too.
type three[V any] struct{ v V }

func (o three[V]) value(v V) [2]V { return [2]V{o.v, v} }

func (t *two[V]) value(v V) [3]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return [3]V{t.m[0].v, t.m[1].v, v}
}

// The record of an array parameter: both by a defer, then only two, then a value receiver beside two.
func (o *one[V]) arrays(a [2]V) V {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.v = a[1]
	return a[0]
}

func (t *two[V]) arrays(a [3]V) V {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m[0].v = a[2]
	return a[0]
}

func (o *one[V]) mixed(a [2]V) V {
	o.v = a[1]
	return a[0]
}

func (t *two[V]) mixed(a [3]V) V {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m[0].v = a[2]
	return a[0]
}

func (o three[V]) byValue(a [2]V) V { return a[1] }

func (t *two[V]) byValue(a [3]V) V {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m[0].v = a[2]
	return a[0]
}

// The record of a channel's direction: two's is a plain channel, also where neither has a defer.
func (o *one[V]) next(c <-chan V) V {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.v = <-c
	return o.v
}

func (t *two[V]) next(c chan V) V {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.m[1].v = <-c
	return t.m[1].v
}

func (o *one[V]) peek(c <-chan V) int { return len(c) }

func (t *two[V]) peek(c chan V) int { return cap(c) }

func plain(f func([4]int) int) [5]int { return [5]int{f([4]int{1, 2, 3, 4})} }

func main() {
	var t two[int]
	n := 0
	r := t.pin(func(p *int) { n++; *p = n })
	fmt.Println(*r[0], *r[1], len(r))
	t.m[0].visit(func(a [2]int) { fmt.Println(a) })
	t.visit(func(a [3]int) { fmt.Println(a) })
	fmt.Println(t.m[0].both(7), t.both(8))
	fmt.Println(three[int]{8}.value(9), t.value(10))
	fmt.Println(t.m[0].arrays([2]int{11, 12}), t.arrays([3]int{13, 14, 15}), t.m[0].v)
	fmt.Println(t.m[0].mixed([2]int{16, 17}), t.mixed([3]int{18, 19, 20}), t.m[0].v)
	fmt.Println(three[int]{}.byValue([2]int{21, 22}), t.byValue([3]int{23, 24, 25}), t.m[0].v)
	c := make(chan int, 3)
	c <- 26
	c <- 27
	c <- 28
	fmt.Println(t.m[0].next(c), t.next(c), t.m[0].peek(c), t.peek(c))
	fmt.Printf("%T %T\n", (*two[int]).next, (*two[int]).peek)

	p := reflect.TypeOf(plain)
	fmt.Println(plain(func(a [4]int) int { return len(a) }), p.In(0).In(0).Len(), p.Out(0).Len())
	fmt.Println(reflect.TypeOf((*two[int]).pin).NumOut(), reflect.TypeOf((*two[int]).both).Out(0).Kind())
}
