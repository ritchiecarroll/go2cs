// GenericReceiversSameMethod guards two generic types of one package that have a pointer method of one name. A record
// for reflect names a method by its C# parameter types, where both receivers are the same open ж<>, so a record of the
// lengths in one's signature, or of its channels' directions, would name both: go2cs-gen refused it as an error, and the
// package did not build (go.opentelemetry.io/otel/sdk/metric's two bound maps, whose pin methods hold a lock by a
// defer), or golib refused it when reflect first read the package's records, which ended the program. Such a record
// names the type of its receiver too, and reflect reads each method's own lengths and directions.
package main

import (
	"fmt"
	"reflect"
	"sync"

	"go2cs/GenericReceiversSameMethod/lib"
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

// The exported ones, for reflect's Method: both by a defer, neither, only one.
type One[V any] struct {
	mu sync.Mutex
	v  V
}

type Two[V any] struct {
	mu sync.Mutex
	v  V
}

type Three[V any] struct{ v V }

type Plain struct {
	mu sync.Mutex
	v  int
}

type Fn[V any] func(V)

func (o *One[V]) Box(c <-chan V, a [2]V, f func([4]V)) [2]V {
	o.mu.Lock()
	defer o.mu.Unlock()
	return a
}

func (t *Two[V]) Box(c chan V, a [3]V, f func([5]V)) [3]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return a
}

func (o *One[V]) Ref(c <-chan V, a [2]V, f func([4]V)) [2]V {
	o.v = a[0]
	return a
}

func (t *Two[V]) Ref(c chan<- V, a [3]V, f func([5]V)) [3]V {
	t.v = a[0]
	return a
}

func (o *One[V]) Mix(c <-chan V, a [2]V, f func([4]V)) (<-chan V, [2]V) {
	o.v = a[0]
	return c, a
}

func (t *Two[V]) Mix(c chan V, a [3]V, f func([5]V)) (chan V, [3]V) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return c, a
}

// Two beside a value receiver, a type that is not generic, and a func type.
func (o Three[V]) Val(c <-chan V, a [2]V) [2]V { return a }

func (t *Two[V]) Val(c chan<- V, a [3]V) [3]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return a
}

func (p *Plain) Non(c <-chan int, a [2]int) [2]int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return a
}

func (t *Two[V]) Non(c chan<- V, a [3]V) [3]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return a
}

func (f *Fn[V]) Fun(c <-chan V, a [2]V) [2]V { return a }

func (t *Two[V]) Fun(c chan<- V, a [3]V) [3]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return a
}

// With one parameter more, of the other type.
func (o *One[V]) Far(c <-chan V) [2]V {
	o.mu.Lock()
	defer o.mu.Unlock()
	return [2]V{}
}

func (t *Two[V]) Far(c chan V, o *One[V]) [3]V {
	t.mu.Lock()
	defer t.mu.Unlock()
	return [3]V{}
}

// A name of its own: a ref receiver's ж overload has the lengths too, generic or not.
func (o *One[V]) Own(a [2]V, f func([4]V)) [6]V {
	o.v = a[0]
	return [6]V{}
}

func (p *Plain) Own(a *[7]int, f func([8]int)) [9]int {
	p.v = a[0]
	return [9]int{}
}

func methods(v any) {
	t := reflect.TypeOf(v)
	fmt.Println(t)
	for i := range t.NumMethod() {
		fmt.Println("  ", t.Method(i).Name, t.Method(i).Type)
	}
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

	methods(new(One[int]))
	methods(new(Two[string]))
	methods(Three[int]{})
	methods(new(Three[int]))
	methods(new(Plain))
	methods(new(Fn[int]))
	box, _ := reflect.TypeOf(new(Two[int])).MethodByName("Box")
	fmt.Println(box.Type.In(1).ChanDir(), box.Type.In(2).Len(), box.Type.In(3).In(0).Len(), box.Type.Out(0).Len())
	next, _ := reflect.TypeOf(new(One[int])).MethodByName("Ref")
	fmt.Println(next.Type.In(1).ChanDir(), next.Type.In(2).Len(), next.Type.In(3).In(0).Len(), next.Type.Out(0).Len())
	fmt.Println(reflect.TypeOf((*Two[int]).Box), reflect.TypeOf((*One[int]).Ref))
	r2 := box.Func.Call([]reflect.Value{reflect.ValueOf(new(Two[int])), reflect.ValueOf(c), reflect.ValueOf([3]int{29, 30, 31}), reflect.ValueOf(func([5]int) {})})
	fmt.Println(r2[0])

	for _, s := range []lib.Set[string]{lib.Safe("a", "b"), lib.Unsafe("c")} {
		for v := range s.Iter() {
			fmt.Print(v, " ")
		}

		fmt.Println(s.Pair([2]string{"x", "y"}))
		methods(s)
	}

	for _, f := range lib.Exprs[int]() {
		fmt.Println(reflect.TypeOf(f))
	}
}
