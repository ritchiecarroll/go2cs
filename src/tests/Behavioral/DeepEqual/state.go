package main

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"weak"
)

type mark struct{ X int }

type valueHolder struct {
	Name string
	V    reflect.Value
}

type counters struct {
	hits atomic.Int64
	last atomic.Pointer[mark]
}

// hiddenState compares structs of the standard library whose value is not in an exported field: a
// reflect.Value, an atomic.Pointer, a sync.Map, a sync.WaitGroup, a sync.Pool and a weak.Pointer.
func hiddenState() {
	p, q, r := &mark{1}, &mark{1}, &mark{2}
	vp, vq, vr := reflect.ValueOf(p), reflect.ValueOf(q), reflect.ValueOf(r)
	fmt.Println("Value:", reflect.DeepEqual(vp, vp), reflect.DeepEqual(vp, reflect.ValueOf(p)), reflect.DeepEqual(vp, vq), reflect.DeepEqual(vp, vr))
	fmt.Println("Value of a field:", reflect.DeepEqual(vp.Elem().Field(0), vp.Elem().Field(0)), reflect.DeepEqual(vp.Elem().Field(0), vq.Elem().Field(0)))
	fmt.Println("Value, elem:", reflect.DeepEqual(vp.Elem(), vp.Elem()), reflect.DeepEqual(vp.Elem(), vq.Elem()))
	fmt.Println("Value, type:", reflect.DeepEqual(vp, reflect.ValueOf(&r)), reflect.DeepEqual(reflect.Value{}, reflect.Value{}), reflect.DeepEqual(vp, reflect.Value{}))
	fmt.Println("Value in a struct:", reflect.DeepEqual(valueHolder{"a", vp}, valueHolder{"a", vp}), reflect.DeepEqual(valueHolder{"a", vp}, valueHolder{"a", vr}))
	fmt.Println("Value in a slice:", reflect.DeepEqual([]reflect.Value{vp, vq}, []reflect.Value{vp, vq}), reflect.DeepEqual([]reflect.Value{vp, vq}, []reflect.Value{vp, vr}))
	marks := []mark{{1}, {1}}
	first, second, again := reflect.ValueOf(marks).Index(0), reflect.ValueOf(marks).Index(1), reflect.ValueOf(marks).Index(0)
	fmt.Println("Value of an element:", reflect.DeepEqual(first, again), reflect.DeepEqual(first, second), first == again, first == second, len(map[reflect.Value]int{first: 1, second: 2, again: 3}))
	m, n := map[string]int{"a": 1}, map[string]int{"a": 1}
	fmt.Println("Value of a map:", reflect.DeepEqual(reflect.ValueOf(m), reflect.ValueOf(m)), reflect.DeepEqual(reflect.ValueOf(m), reflect.ValueOf(n)))

	constants()

	var a, b counters
	fmt.Println("atomics:", reflect.DeepEqual(&a, &b))
	a.last.Store(p)
	fmt.Println("one stored:", reflect.DeepEqual(&a, &b))
	b.last.Store(q)
	fmt.Println("equal pointees:", reflect.DeepEqual(&a, &b))
	b.last.Store(p)
	fmt.Println("one pointer:", reflect.DeepEqual(&a, &b))
	a.last.Store(nil)
	b.last.Store(nil)
	fmt.Println("both nil:", reflect.DeepEqual(&a, &b))
	b.hits.Add(1)
	fmt.Println("one hit:", reflect.DeepEqual(&a, &b))

	var m1, m2 sync.Map
	fmt.Println("sync.Map, unused:", reflect.DeepEqual(&m1, &m2))
	m1.Store("k", 1)
	fmt.Println("sync.Map, one entry:", reflect.DeepEqual(&m1, &m2), reflect.DeepEqual(&m1, &m1))
	m2.Store("k", 1)
	fmt.Println("sync.Map, one entry each:", reflect.DeepEqual(&m1, &m2))

	var w1, w2 sync.WaitGroup
	fmt.Println("WaitGroup, unused:", reflect.DeepEqual(&w1, &w2))
	w1.Add(1)
	fmt.Println("WaitGroup, 1 and 0:", reflect.DeepEqual(&w1, &w2))
	w2.Add(1)
	fmt.Println("WaitGroup, 1 and 1:", reflect.DeepEqual(&w1, &w2))
	w1.Done()
	w2.Done()
	fmt.Println("WaitGroup, done:", reflect.DeepEqual(&w1, &w2), reflect.DeepEqual(&w1, new(sync.WaitGroup)))

	var p1, p2 sync.Pool
	fmt.Println("Pool, unused:", reflect.DeepEqual(&p1, &p2))
	p1.Put(1)
	fmt.Println("Pool, one used:", reflect.DeepEqual(&p1, &p2), reflect.DeepEqual(&p1, &p1))
	newer := sync.Pool{New: func() any { return 1 }}
	fmt.Println("Pool, New set:", reflect.DeepEqual(&newer, &sync.Pool{New: newer.New}))

	fmt.Println("weak:", reflect.DeepEqual(weak.Make(p), weak.Make(p)), reflect.DeepEqual(weak.Make(p), weak.Make(q)), reflect.DeepEqual(weak.Pointer[mark]{}, weak.Pointer[mark]{}))
	fmt.Println(p.X, q.X, r.X)
}

type record struct {
	X    int
	Name string
	Tags []string
	Any  any
}

// constants compares reflect.Values of one constant, and of the small numbers, the empty string and
// the nil slice, for which Go keeps one address each.
func constants() {
	of, equal := reflect.ValueOf, reflect.DeepEqual
	small, empty, off := len(os.Args)%1+7, strings.Repeat("a", 0), len(os.Args) < 0
	fmt.Println("one constant:", equal(of(500), of(500)), equal(of("ab"), of("ab")), equal(of(1.5), of(1.5)), equal(of(record{X: 1, Name: "a"}), of(record{X: 1, Name: "a"})), equal(of(record{X: 1, Any: 2}), of(record{X: 1, Any: 2})))
	fmt.Println("two constants:", equal(of(500), of(501)), equal(of("ab"), of("ac")), equal(of(1.5), of(2.5)), equal(of(record{X: 1, Name: "a"}), of(record{X: 1, Name: "b"})), equal(of(1), of(uint(1))))
	fmt.Println("small:", equal(of(small), of(small)), equal(of(empty), of(empty)), equal(of(off), of(off)), equal(of(small), of(small+1)), equal(of(off), of(!off)))
	fmt.Println("nil slice:", equal(of([]int(nil)), of([]int(nil))), equal(of([]int{1}), of([]int{1})), equal(of([]int(nil)), of([]int{1})))
	t := reflect.TypeOf(record{})
	fmt.Println("zero:", equal(reflect.Zero(t), reflect.Zero(t)), equal(reflect.Zero(t), of(record{Tags: []string{"a"}})), equal(of(struct{}{}), of(struct{}{})))
	places()
}

// places reads a field twice from one struct, in an interface and behind a pointer: it is one place.
func places() {
	of, equal := reflect.ValueOf, reflect.DeepEqual
	r := record{X: 1, Name: "a", Tags: []string{"a", "b"}, Any: []int{1}}
	other := record{X: 1, Name: "a", Tags: []string{"a", "b"}, Any: []int{1}}
	v, w, slot := of(r), of(other), of(&r).Elem()
	for i := range v.NumField() {
		fmt.Print(equal(v.Field(i), v.Field(i)), equal(slot.Field(i), slot.Field(i)), equal(v.Field(i), slot.Field(i)), " ")
	}
	fmt.Println()
	fmt.Println("one place:", equal([]reflect.Value{v.Field(2), v.Field(3)}, []reflect.Value{v.Field(2), v.Field(3)}), equal(v.Field(2), w.Field(2)), equal(v.Field(3), w.Field(3)), equal(v.Field(2), v.Field(2).Slice(0, 1)))
	rows := of([][]int{{1}, {1}})
	fmt.Println("rows:", equal(rows.Index(0), rows.Index(0)), equal(rows.Index(0), rows.Index(1)))
}
