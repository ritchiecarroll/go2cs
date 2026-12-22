// An interface value's map-key identity must not depend on the STATIC interface
// type it is currently held in. Go compares interface values by (dynamic type,
// dynamic value), so a value obtained by asserting an `Object` to the narrower
// `dependency` is the same key as the `Object` it came from, and looking it back
// up in the original map must hit.
//
// This is the shape go/types' initorder.dependencyGraph relies on: it builds
// M[dependency] by asserting the keys of objMap[Object], then indexes objMap
// with the asserted value. A missed lookup there returns a nil *declInfo and the
// very next field access nil-panics inside the type checker.
//
// sync.Map is the same rule (syncMapKeys): its keys and the values its
// compare-and-swap compares are interface values, so an entry stored under a
// pointer is found through any interface holding that pointer, an unhashable key
// panics, and a NaN is never found again.
package main

import (
	"fmt"
	"math"
	"sync"
)

type Object interface {
	Name() string
}

type dependency interface {
	Object
	isDependency()
}

// pointer-receiver implementor: the dynamic type is *myVar
type myVar struct{ n string }

func (o *myVar) Name() string  { return o.n }
func (o *myVar) isDependency() {}

// value-receiver implementor: the dynamic type is myConst (a struct value)
type myConst struct{ n string }

func (o myConst) Name() string  { return o.n }
func (o myConst) isDependency() {}

// an Object that is NOT a dependency, so the assertion arm is exercised both ways
type myFunc struct{ n string }

func (o *myFunc) Name() string { return o.n }

func main() {
	objMap := make(map[Object]int)
	objMap[&myVar{"var-a"}] = 1
	objMap[&myVar{"var-b"}] = 2
	objMap[myConst{"const-c"}] = 4
	objMap[myConst{"const-d"}] = 8
	objMap[&myFunc{"func-e"}] = 16

	// Narrow each key to `dependency` and use THAT as the key of a second map.
	M := make(map[dependency]bool)
	for obj := range objMap {
		if obj, _ := obj.(dependency); obj != nil {
			M[obj] = true
		}
	}
	fmt.Println("objMap:", len(objMap), "M:", len(M))

	// Index the ORIGINAL map with the narrowed interface value. Every one of
	// these must hit; a miss is what nil-panics the converted type checker.
	// The values are powers of two and the hit count is order-independent, so
	// the output stays deterministic under Go's randomized map iteration.
	hits, sum := 0, 0
	for d := range M {
		v, ok := objMap[d]
		if !ok {
			fmt.Println("MISS:", d.Name())
			continue
		}
		hits++
		sum += v
	}
	fmt.Println("hits:", hits, "sum:", sum)

	// The same value re-widened back to Object must still be the same key.
	for d := range M {
		var o Object = d
		if _, ok := objMap[o]; !ok {
			fmt.Println("MISS after re-widening:", d.Name())
		}
	}

	// Interface-to-interface equality must survive the round trip too.
	for obj := range objMap {
		d, ok := obj.(dependency)
		if !ok {
			continue
		}
		if Object(d) != obj {
			fmt.Println("IDENTITY LOST:", obj.Name())
		}
	}
	fmt.Println("done")
	syncMapKeys()
}

func count(m *sync.Map) (n int) {
	m.Range(func(k, v any) bool { n++; return true })
	return
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panics:", r)
		}
	}()
	f()
}

func syncMapKeys() {
	c, d := &myVar{"c"}, &myVar{"c"}
	var i Object = c
	var n dependency = c

	// Stored under the pointer, found through either interface, and not under another pointer.
	var m sync.Map
	m.Store(c, "alice")
	a, ok := m.Load(i)
	_, other := m.Load(d)
	fmt.Println("load:", a, ok, other)
	a, ok = m.LoadOrStore(n, "bob")
	fmt.Println("load or store:", a, ok)
	a, ok = m.Swap(i, "carol")
	fmt.Println("swap:", a, ok, count(&m))
	m.Delete(n)
	fmt.Println("left after delete:", count(&m))

	// Stored through an interface, found under the pointer.
	m.Store(i, 1)
	a, ok = m.LoadAndDelete(c)
	fmt.Println("load and delete:", a, ok, count(&m))

	// The everyday registry: every entry deleted through the interface the ranging code asserts.
	for j := 0; j < 5; j++ {
		m.Store(&myVar{fmt.Sprint(j)}, j)
	}
	m.Range(func(k, v any) bool { m.Delete(k.(Object)); return true })
	fmt.Println("left after range:", count(&m))

	// The value compare: one pointer through two interfaces, and an old value of another type is false, no panic.
	m.Store("k", c)
	fmt.Println("cas:", m.CompareAndSwap("k", d, 0), m.CompareAndSwap("k", i, c), m.CompareAndDelete("k", n))
	m.Store("k", 1)
	fmt.Println("cas other type:", m.CompareAndSwap("k", []int{1}, 2), m.CompareAndDelete("k", []int{1}))
	m.Store("k", []int{1})
	try("cas on a slice", func() { m.CompareAndSwap("k", []int{1}, 2) })
	m.Delete("k")

	// The nil key's own slot compares the same way.
	m.Store(nil, i)
	fmt.Println("nil key:", m.CompareAndSwap(nil, c, 1), m.CompareAndDelete(nil, 1), count(&m))

	try("store a slice key", func() { m.Store([]int{1}, 1) })
	try("load a map key", func() { m.Load(map[string]int{}) })
	try("delete a func key", func() { m.Delete(func() {}) })

	// A NaN is not equal to itself, boxed once or twice, in sync.Map and in a map.
	nan := any(math.NaN())
	m.Store(nan, 1)
	m.Store(nan, 2)
	_, ok = m.Load(nan)
	plain := map[any]int{nan: 1}
	_, inMap := plain[nan]
	fmt.Println("nan key:", ok, count(&m), inMap)
	m.Store("v", nan)
	fmt.Println("nan value:", m.CompareAndSwap("v", nan, 1))
	keyTypes()
}

type amount int
type label string
type ratio float64

// A key is its type and its value: 1 is an int, an amount and an int64 at once, three keys, whichever box a lookup brings.
func keyTypes() {
	one, zero, a := 1, 0.0, "a"
	keys := func() []any {
		return []any{one, amount(one), int64(one), int32(one), uint8(one), true, float64(one), float32(one), ratio(one), a, label(a),
			zero, ratio(zero), 'a', complex(1, 0), [1]int{one}, [1]amount{amount(one)}, struct{ n int }{one}, struct{ n amount }{1}}
	}
	m, s := map[any]int{}, sync.Map{}
	for i, k := range keys() {
		m[k] = i
		s.Store(k, i)
	}
	right := 0
	for i, k := range keys() {
		v, ok := m[k]
		w, _ := s.Load(k)
		if ok && v == i && w == any(i) {
			right++
		}
	}
	negative := math.Copysign(zero, -1)
	_, two := m[one+1]
	_, b := m[label("b")]
	fmt.Println("key types:", len(m), count(&s), right, m[negative], m[ratio(negative)], two, b)
}
