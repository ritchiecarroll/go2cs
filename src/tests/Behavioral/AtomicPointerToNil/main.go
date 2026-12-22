// Regression test for atomic.Pointer[T] and the POINTER-TO-NIL distinction.
//
// In Go a pointer is nil or it is not; whether the value it POINTS AT happens to be nil is a
// separate question. `&i` is a real address even when `i == nil`, and `new(any)` is a real
// address holding a nil interface — which is exactly how sync.Map's `expunged` sentinel is
// built (`expunged = new(any)`) and how it stores a nil map value (`e.p.Store(&i)` where
// `i` is a nil `any`).
//
// go2cs's core/sync/atomic holds the ж<T> box directly (a managed pointer cannot survive a GC
// move as a number), and canonicalized "the nil pointer" to a null slot so that a reference
// CompareAndSwap treats all nil pointers as equal. That canonicalization asked `ж<T>.IsNull`,
// which is true both for the nil pointer AND for a real box whose held reference-typed value is
// null — so every `Store(&i)` of a nil interface, and the `expunged` sentinel itself, collapsed
// to nil. sync.Map then lost every nil value it stored (Range skipped the entry, CompareAndSwap
// failed against it) and could not tell a deleted entry from an expunged one. The predicate is
// now the STRUCTURAL one, ж<T>.IsNilPointer.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type node struct {
	id   int
	next *node
}

type list struct {
	first node
	ids   [2]int
	arr   triple
}

type number int
type triple [3]int

// One pointer spelled twice: CompareAndSwap compares the pointers, as `==` does, however each was made.
func equalPointers() {
	nodes := make([]node, 3)
	var p atomic.Pointer[node]
	p.Store(&nodes[1])
	fmt.Println("cas element:", p.Load() == &nodes[1], p.CompareAndSwap(&nodes[2], nil), p.CompareAndSwap(&nodes[1], &nodes[2]),
		p.CompareAndSwap(&nodes[1], nil), p.Load() == &nodes[2], p.CompareAndSwap(&nodes[2], nil), p.Load() == nil, p.CompareAndSwap(nil, &nodes[0]))

	l := &list{}
	p.Store(&l.first)
	fmt.Println("cas field:", p.CompareAndSwap(&l.first, &l.first), p.CompareAndSwap(&l.first, nil), p.Load() == nil)

	var i atomic.Pointer[int]
	i.Store(&l.ids[1])
	fmt.Print("cas int: ", i.CompareAndSwap(&l.ids[0], nil), i.CompareAndSwap(&l.ids[1], &l.ids[0]), " ")
	n := new(number)
	i.Store((*int)(n))
	fmt.Println(i.CompareAndSwap((*int)(n), &nodes[0].id), i.CompareAndSwap(&nodes[0].id, nil), i.Load() == nil)

	var a atomic.Pointer[[3]int]
	a.Store((*[3]int)(&l.arr))
	a.Load()[2] = 7
	fmt.Println("cas array:", a.CompareAndSwap((*[3]int)(&l.arr), nil), a.Load() == nil, l.arr)
}

// A free list whose nodes are the elements of one slice, taken and given back from several goroutines.
func freeList() {
	nodes := make([]node, 8)
	var head atomic.Pointer[node]
	push := func(i int) {
		for {
			old := head.Load()
			nodes[i].next = old
			if head.CompareAndSwap(old, &nodes[i]) {
				return
			}
		}
	}
	var wg sync.WaitGroup
	for i := range nodes {
		nodes[i].id = i
		wg.Add(1)
		go func() { defer wg.Done(); push(i) }()
	}
	wg.Wait()
	sum, count := 0, 0
	for n := head.Load(); n != nil; n = n.next {
		if !head.CompareAndSwap(&nodes[n.id], n.next) {
			fmt.Println("not the head:", n.id)
		}
		sum += n.id
		count++
	}
	fmt.Println("free list:", count, sum, head.Load() == nil)
}

func main() {
	var p atomic.Pointer[any]

	// The zero value is a nil *any.
	fmt.Println("zero:", p.Load() == nil)

	// A pointer to a NIL interface is not the nil pointer, and it round-trips by identity.
	var i any
	pi := &i
	p.Store(pi)
	fmt.Println("store &nil:", p.Load() == nil, p.Load() == pi, *p.Load() == nil)

	// Storing through the pointer is visible through the loaded one (same address).
	*pi = "value"
	fmt.Println("through pointer:", *p.Load())

	// Swap hands back the previous pointer, not nil.
	old := p.Swap(nil)
	fmt.Println("swap out:", old == pi, p.Load() == nil)

	// Swapping a pointer-to-nil back in returns the nil pointer it replaced.
	var j any
	pj := &j
	old = p.Swap(pj)
	fmt.Println("swap in:", old == nil, p.Load() == pj)

	// Two distinct `new(any)` allocations are distinct non-nil pointers, both to a nil interface
	// — the sentinel shape sync.Map's `expunged` relies on.
	a := new(any)
	b := new(any)
	fmt.Println("sentinels:", a == nil, b == nil, a == b, *a == nil)

	// CompareAndSwap must distinguish the nil pointer from a pointer-to-nil, and one
	// pointer-to-nil from another.
	p.Store(a)
	fmt.Println("cas nil:", p.CompareAndSwap(nil, b))
	fmt.Println("cas wrong sentinel:", p.CompareAndSwap(b, nil))
	fmt.Println("cas right sentinel:", p.CompareAndSwap(a, b), p.Load() == b)

	// A nil old value still matches a genuinely nil slot.
	p.Store(nil)
	fmt.Println("cas from nil:", p.CompareAndSwap(nil, a), p.Load() == a)

	// The same distinction for a pointer to a nil POINTER (**T): new(*int) is non-nil.
	var q atomic.Pointer[*int]
	pp := new(*int)
	q.Store(pp)
	fmt.Println("ptr-to-nil-ptr:", q.Load() == nil, q.Load() == pp, *q.Load() == nil)

	equalPointers()
	freeList()
}
