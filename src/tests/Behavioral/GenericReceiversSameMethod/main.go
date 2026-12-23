// GenericReceiversSameMethod guards two generic types of one package that have a pointer method of one name. A record
// for reflect names a method by its C# parameter types, where both receivers are the same open ж<>, so a record of the
// lengths in one's signature would name both: go2cs-gen refused it as an error, and the package did not build
// (go.opentelemetry.io/otel/sdk/metric's two bound maps, whose pin methods hold a lock by a defer). Such a record is
// left out, and the others of the package are read as before.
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

	p := reflect.TypeOf(plain)
	fmt.Println(plain(func(a [4]int) int { return len(a) }), p.In(0).In(0).Len(), p.Out(0).Len())
	fmt.Println(reflect.TypeOf((*two[int]).pin).NumOut(), reflect.TypeOf((*two[int]).both).Out(0).Kind())
}
