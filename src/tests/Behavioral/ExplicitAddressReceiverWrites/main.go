// ExplicitAddressReceiverWrites guards a pointer method reached off an explicit address or an
// explicit dereference on its receiver's path: the method must write the variable, not a copy.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

func (i *inner) Add(n int) *inner {
	i.v += n
	return i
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
}
