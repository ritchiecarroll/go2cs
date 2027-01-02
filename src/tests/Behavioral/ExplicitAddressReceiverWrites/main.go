// ExplicitAddressReceiverWrites guards a pointer method reached off an explicit address or an
// explicit dereference on its receiver's path: the method must write the variable, not a copy.
package main

import (
	"fmt"
	"iter"
	"sync"
	"sync/atomic"
)

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

func (i *inner) Add(n int) *inner {
	i.v += n
	return i
}

// kept is the last receiver Keep stored: Keep takes its receiver as a box.
var kept *inner

func (i *inner) Keep(v int) {
	i.v = v
	kept = i
}

// RangeAdd's receiver becomes a box only once its range-over-func loop is lowered: the loop body is a closure that
// captures it.
func (i *inner) RangeAdd(seq iter.Seq[int]) {
	for v := range seq {
		i.v += v
	}
}

// RangeKeep stores its receiver and ranges over a func in its own body, which the converter lowers to a closure.
func (i *inner) RangeKeep(seq iter.Seq[int]) {
	kept = i
	for v := range seq {
		i.v += v
	}
}

type base struct{ inner }

type defined base

type gbase[T any] struct {
	inner
	t T
}

type gdefined[T any] gbase[T]

type outer struct{ base }

// A struct of types whose pointer methods take their receiver as a box.
type st struct {
	mu   sync.Mutex
	once sync.Once
	n    atomic.Int64
}

type wrap struct{ st }

// A void call statement off the dereferenced receiver, inside a pointer method.
func (w *wrap) lockInside() bool {
	(*w).st.mu.Lock()
	ok := w.mu.TryLock()
	(*w).st.mu.Unlock()
	return ok
}

// A method value off the dereferenced receiver, two fields down, inside a pointer method.
func (o *outer) recvValue() func(int) { return (*o).base.inner.Set }

// outers is a DEFINED pointer type over an array: it indexes as its underlying pointer does.
type outers *[2]outer

func one(v int) iter.Seq[int] {
	// Returned by name, so a loop over a call of it stays a lowered loop, which this program tests.
	walk := func(yield func(int) bool) { yield(v) }
	return walk
}

func main() {
	// A call off the explicit address writes d itself.
	var d defined
	d.v = 30
	(&d).inner.Set(31)
	fmt.Println("call:", d.v)

	// A method value off the explicit address binds d itself.
	var m defined
	f := (&m).inner.Set
	f(41)
	fmt.Println("method value:", m.v)

	// The two workarounds for a method value of a method a generic defined type promotes.
	var g gdefined[string]
	w1 := func(v int) { g.Set(v) }
	w1(42)
	fmt.Println("func literal:", g.v)
	w2 := g.inner.Set
	w2(43)
	fmt.Println("field method value:", g.v)

	// Off an explicit dereference, two fields down: a method value, a deferred call, a call
	// for the value its method returns, and a method value inside a pointer method.
	op := &outer{}
	op.v = 50
	mv := (*op).base.inner.Set
	mv(51)
	fmt.Println("deref method value:", op.v)
	func() { defer (*op).base.inner.Set(61) }()
	fmt.Println("deref defer:", op.v)
	(*op).base.inner.Add(10)
	fmt.Println("deref value call:", op.v)
	op.recvValue()(81)
	fmt.Println("deref receiver method value:", op.v)

	// A void call statement off the dereference binds in place, before and after the cure.
	(*op).base.inner.Set(91)
	fmt.Println("deref void call:", op.v)

	// A void call statement off the dereference, for a method that takes its receiver as a
	// box: the lock, the once and the store must reach w, not a copy of w.st.
	w := &wrap{}
	(*w).st.mu.Lock()
	fmt.Println("box lock held:", !w.mu.TryLock())
	(*w).st.mu.Unlock()
	fmt.Println("box lock released:", w.mu.TryLock())
	w.mu.Unlock()
	c := 0
	(*w).st.once.Do(func() { c++ })
	(*w).st.once.Do(func() { c++ })
	fmt.Println("box once:", c)
	(*w).st.n.Store(7)
	fmt.Println("box store:", w.n.Load())
	fmt.Println("box lock inside method held:", !w.lockInside())

	// Inside a range-over-func loop body, which the converter lowers to a closure: a box method
	// and a by-reference method off the dereference both reach op.
	for v := range one(101) {
		(*op).base.inner.Keep(v)
	}
	fmt.Println("range box:", op.v, kept == &op.inner)
	for v := range one(111) {
		(*op).base.inner.Set(v)
	}
	fmt.Println("range by-ref:", op.v)
	op.v = 0
	(*op).base.inner.RangeKeep(one(121))
	fmt.Println("range method box:", op.v, kept == &op.inner)
	op.v = 0
	(*op).base.inner.RangeAdd(one(131))
	fmt.Println("range capture box:", op.v)
	rw := &wrap{}
	for range one(0) {
		(*rw).st.mu.Lock()
	}
	fmt.Println("range box lock held:", !rw.mu.TryLock())

	// An index of a dereferenced pointer to an array under a field is the pointer's own index:
	// a box method, a method value, an address, two indexes, and a by-reference method.
	ap := &[2]outer{}
	(*ap)[1].base.inner.Keep(3)
	fmt.Println("index box:", ap[1].v, kept == &ap[1].inner)
	f15 := (*ap)[0].base.inner.Set
	f15(15)
	fmt.Println("index method value:", ap[0].v)
	p21 := &(*ap)[0].base.inner
	p21.v = 21
	fmt.Println("index address:", ap[0].v)
	aap := &[2][2]outer{}
	(*aap)[1][0].base.inner.Add(2)
	fmt.Println("index two:", aap[1][0].v)
	(*ap)[1].base.inner.Set(5)
	fmt.Println("index by-ref:", ap[1].v)
	aw := &[2]wrap{}
	(*aw)[1].st.mu.Lock()
	fmt.Println("index box lock held:", !aw[1].mu.TryLock())

	// The same through a defined pointer type.
	var np outers = &[2]outer{}
	(*np)[1].base.inner.Keep(5)
	fmt.Println("defined index box:", np[1].v, kept == &np[1].inner)
	f2 := (*np)[1].base.inner.Set
	f2(2)
	fmt.Println("defined index method value:", np[1].v)
	p3 := &(*np)[0].base.inner
	p3.v = 3
	fmt.Println("defined index address:", np[0].v)
}
