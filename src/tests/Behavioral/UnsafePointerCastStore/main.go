package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type node struct{ n int }

type holder struct {
	pad int
	up  unsafe.Pointer
	np  *node
}

var globalUp unsafe.Pointer
var globalNp *node

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func at(p unsafe.Pointer) int {
	if p == nil {
		return -1
	}
	return (*node)(p).n
}

// each runs the four operations on a variable that starts nil, each from nil again.
func each(name string, p *unsafe.Pointer) {
	one, two := &node{1}, &node{2}
	try(name+": load nil", func() any { return atomic.LoadPointer(p) == nil })
	try(name+": store over nil", func() any { atomic.StorePointer(p, unsafe.Pointer(one)); return at(*p) })
	try(name+": load live", func() any { return at(atomic.LoadPointer(p)) })
	try(name+": store nil", func() any { atomic.StorePointer(p, nil); return *p == nil })
	try(name+": swap over nil", func() any { old := atomic.SwapPointer(p, unsafe.Pointer(two)); return fmt.Sprint(old == nil, at(*p)) })
	try(name+": swap to nil", func() any { old := atomic.SwapPointer(p, nil); return fmt.Sprint(at(old), *p == nil) })
	try(name+": cas from nil", func() any {
		ok := atomic.CompareAndSwapPointer(p, nil, unsafe.Pointer(one))
		return fmt.Sprint(ok, at(*p))
	})
	try(name+": cas miss", func() any {
		ok := atomic.CompareAndSwapPointer(p, nil, unsafe.Pointer(two))
		return fmt.Sprint(ok, at(*p))
	})
	try(name+": cas to nil", func() any {
		ok := atomic.CompareAndSwapPointer(p, unsafe.Pointer(one), nil)
		return fmt.Sprint(ok, *p == nil)
	})
}

type table map[string]int

type cell struct {
	p unsafe.Pointer
	n int
}

type nodePtr *node

func deferStore(p **node, w unsafe.Pointer) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), w)
	w = nil
}

func main() {
	var ap unsafe.Pointer
	each("local", &ap)
	each("new", new(unsafe.Pointer))
	each("global", &globalUp)
	h := &holder{}
	each("field", &h.up)
	s := make([]unsafe.Pointer, 2)
	each("element", &s[1])
	var a [2]unsafe.Pointer
	each("array element", &a[1])

	// A *node variable through the cast.
	var np *node
	try("*node local: load nil", func() any { return atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&np))) == nil })
	try("*node local: store over nil", func() any {
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&np)), unsafe.Pointer(&node{3}))
		return np.n
	})
	try("*node local: load live", func() any { return atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&np))) != nil })
	try("*node local: store nil", func() any {
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&np)), nil)
		return np == nil
	})
	try("*node global: load nil", func() any { return atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&globalNp))) == nil })
	try("*node global: store over nil", func() any {
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&globalNp)), unsafe.Pointer(&node{4}))
		return globalNp.n
	})
	try("*node field: load nil", func() any { return atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&h.np))) == nil })
	try("*node field: store over nil", func() any {
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&h.np)), unsafe.Pointer(&node{5}))
		return h.np.n
	})
	try("*node local: swap over nil", func() any {
		old := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&np)), unsafe.Pointer(&node{6}))
		return fmt.Sprint(old == nil, np.n)
	})
	np = nil
	try("*node local: cas from nil", func() any {
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&np)), nil, unsafe.Pointer(&node{7}))
		return fmt.Sprint(ok, np.n)
	})

	// The typed pointer, for comparison.
	var tp atomic.Pointer[node]
	try("Pointer[node]: load nil", func() any { return tp.Load() == nil })
	try("Pointer[node]: store, swap", func() any { tp.Store(&node{8}); old := tp.Swap(nil); return fmt.Sprint(old.n, tp.Load() == nil) })

	// A nil address panics in all four, and leaves the next nil address nil.
	var none *unsafe.Pointer
	try("nil address: load", func() any { return atomic.LoadPointer(none) })
	try("nil address: store", func() any { atomic.StorePointer(none, unsafe.Pointer(&node{9})); return "stored" })
	try("nil address: swap", func() any { return atomic.SwapPointer(none, unsafe.Pointer(&node{9})) })
	try("nil address: cas", func() any { return atomic.CompareAndSwapPointer(none, nil, unsafe.Pointer(&node{9})) })
	try("nil address: read", func() any { return *none })

	// Results used as an unsafe.Pointer, unsafe.Pointer variables as operands, and plain stores through the cast.
	np = &node{12}
	try("*node local: load passed on", func() any { return at(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&np)))) })
	try("*node local: swap old passed on", func() any {
		old := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&np)), unsafe.Pointer(&node{13}))
		return fmt.Sprint(at(old), np.n)
	})
	cur := unsafe.Pointer(np)
	try("*node local: cas hit by variable", func() any {
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&np)), cur, unsafe.Pointer(&node{14}))
		return fmt.Sprint(ok, np.n)
	})
	try("*node local: cas miss by variable", func() any {
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&np)), cur, nil)
		return fmt.Sprint(ok, np.n)
	})
	w := unsafe.Pointer(&node{15})
	try("*node local: store variable", func() any {
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&np)), w)
		return np.n
	})
	try("*node local: cas to nil", func() any {
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&np)), w, nil)
		return fmt.Sprint(ok, np == nil)
	})

	try("plain: local", func() any {
		var q *node
		*(*unsafe.Pointer)(unsafe.Pointer(&q)) = unsafe.Pointer(&node{16})
		return q.n
	})
	try("plain: local nil", func() any {
		q := &node{17}
		*(*unsafe.Pointer)(unsafe.Pointer(&q)) = nil
		return q == nil
	})
	try("plain: local variable", func() any {
		var q *node
		*(*unsafe.Pointer)(unsafe.Pointer(&q)) = w
		return q.n
	})
	try("plain: field", func() any {
		*(*unsafe.Pointer)(unsafe.Pointer(&h.np)) = unsafe.Pointer(&node{18})
		return h.np.n
	})
	try("plain: global", func() any {
		*(*unsafe.Pointer)(unsafe.Pointer(&globalNp)) = unsafe.Pointer(&node{19})
		return globalNp.n
	})
	try("plain: element", func() any {
		e := make([]*node, 2)
		*(*unsafe.Pointer)(unsafe.Pointer(&e[1])) = unsafe.Pointer(&node{20})
		return e[1].n
	})
	try("plain: through pointer", func() any {
		var q *node
		pq := &q
		*(*unsafe.Pointer)(unsafe.Pointer(pq)) = unsafe.Pointer(&node{21})
		return q.n
	})
	try("plain: uintptr", func() any {
		var u uintptr
		*(*unsafe.Pointer)(unsafe.Pointer(&u)) = w
		return u != 0
	})
	try("plain: uintptr nil", func() any {
		u := uintptr(1)
		*(*unsafe.Pointer)(unsafe.Pointer(&u)) = nil
		return u == 0
	})

	try("plain: through pointer live", func() any {
		q := &node{22}
		pq := &q
		*(*unsafe.Pointer)(unsafe.Pointer(pq)) = unsafe.Pointer(&node{23})
		return q.n
	})
	try("plain: through pointer nil", func() any {
		q := &node{24}
		pq := &q
		*(*unsafe.Pointer)(unsafe.Pointer(pq)) = nil
		return q == nil
	})
	try("map: store nil", func() any {
		m := map[string]int{"a": 1}
		*(*unsafe.Pointer)(unsafe.Pointer(&m)) = nil
		return m == nil
	})
	try("map: store another map's word", func() any {
		m2 := map[string]int{"b": 2}
		m3 := map[string]int{}
		*(*unsafe.Pointer)(unsafe.Pointer(&m3)) = *(*unsafe.Pointer)(unsafe.Pointer(&m2))
		m2["c"] = 3
		return fmt.Sprint(m3["b"], m3["c"])
	})
	try("map: through pointer nil", func() any {
		m := map[string]int{"a": 1}
		pm := &m
		*(*unsafe.Pointer)(unsafe.Pointer(pm)) = nil
		return m == nil
	})
	try("named map: store nil", func() any {
		var m table = table{"a": 1}
		*(*unsafe.Pointer)(unsafe.Pointer(&m)) = nil
		return m == nil
	})
	try("chan: store nil", func() any {
		c := make(chan int, 1)
		*(*unsafe.Pointer)(unsafe.Pointer(&c)) = nil
		return c == nil
	})
	try("chan: store another chan's word", func() any {
		c1 := make(chan int, 1)
		var c2 chan int
		*(*unsafe.Pointer)(unsafe.Pointer(&c2)) = *(*unsafe.Pointer)(unsafe.Pointer(&c1))
		c1 <- 4
		return <-c2
	})
	try("func: store nil", func() any {
		f := func() int { return 1 }
		*(*unsafe.Pointer)(unsafe.Pointer(&f)) = nil
		return f == nil
	})
	try("uintptr: through pointer", func() any {
		var u uintptr
		pu := &u
		*(*unsafe.Pointer)(unsafe.Pointer(pu)) = w
		return u != 0
	})
	try("map: another map's word through pointers", func() any {
		m2 := map[string]int{"b": 2}
		var m3 map[string]int
		p2, p3 := &m2, &m3
		*(*unsafe.Pointer)(unsafe.Pointer(p3)) = *(*unsafe.Pointer)(unsafe.Pointer(p2))
		return m3["b"]
	})
	try("plain: a for loop's post statement", func() any {
		var q *node
		for i := 0; i < 1; *(*unsafe.Pointer)(unsafe.Pointer(&q)) = w {
			i++
		}
		return q.n
	})
	try("*node through pointer: deferred store of a variable", func() any {
		var q *node
		deferStore(&q, w)
		return q.n
	})
	try("literal: a nil variable by position", func() any {
		var z unsafe.Pointer
		c := cell{z, 2}
		cs := []cell{{z, 3}, {w, 4}}
		return fmt.Sprint(c.p == nil, c.n, cs[0].p == nil, at(cs[1].p))
	})
	try("named pointer: load", func() any {
		var q nodePtr
		isNil := atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&q))) == nil
		q = &node{25}
		return fmt.Sprint(isNil, at(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&q)))))
	})
}
