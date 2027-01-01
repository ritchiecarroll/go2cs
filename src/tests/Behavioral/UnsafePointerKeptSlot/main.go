// UnsafePointerKeptSlot: the pointer to a variable, `(*unsafe.Pointer)(unsafe.Pointer(&p))`, kept in a variable, a field or an
// element, handed to a function, or returned, and read and written through later; the first word of a struct or an array; and
// an unsafe.Pointer variable written as a *T.
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type pair struct{ p, q *int }

type holder2 struct {
	p unsafe.Pointer
	n int
}

type holder struct {
	n  int
	p  *int
	up unsafe.Pointer
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func set(a *unsafe.Pointer, v unsafe.Pointer) { *a = v }

func setT(a **int, v *int) { *a = v }

// Handed a kept pointer only: nothing at a call says that the slot has another type.
func peek(a *unsafe.Pointer) unsafe.Pointer    { return *a }
func poke(a *unsafe.Pointer, v unsafe.Pointer) { *a = v }
func pass(a *unsafe.Pointer, v unsafe.Pointer) { poke(a, v) }
func peekT(a **int) int                        { return **a }

func swap(a *unsafe.Pointer, v unsafe.Pointer) unsafe.Pointer {
	old := *a
	*a = v
	return old
}

var gp *int
var gup unsafe.Pointer

type A struct {
	n int
	s string
}
type B struct {
	n int
	s string
}

type node struct {
	next *node
	v    int
}

func push(head *unsafe.Pointer, n *node) {
	for {
		old := atomic.LoadPointer(head)
		n.next = (*node)(old)
		if atomic.CompareAndSwapPointer(head, old, unsafe.Pointer(n)) {
			return
		}
	}
}

type slots struct{ a *unsafe.Pointer }

func ret(p **int) *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Pointer(p)) }

// a parameter or a receiver is a variable of its own

type M struct {
	n int
	s string
}

type W struct{ p *M }

type N M

func (m *M) viaWrap() string { return (*W)(unsafe.Pointer(&m)).p.s }

func (m *M) word() bool { return *(*unsafe.Pointer)(unsafe.Pointer(&m)) == unsafe.Pointer(m) }

func (m *M) named() int { return (*(**N)(unsafe.Pointer(&m))).n }

func (m *M) kept(o *M) string {
	a := (*unsafe.Pointer)(unsafe.Pointer(&m))
	*a = unsafe.Pointer(o)
	return m.s
}

func (m *M) atom(o *M) string {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&m)), unsafe.Pointer(o))
	return m.s
}

func paramKept(p, v *int) int {
	a := (*unsafe.Pointer)(unsafe.Pointer(&p))
	*a = unsafe.Pointer(v)
	return *p
}

func paramHanded(p, v *int) int {
	set((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(v))
	return *p
}

func paramDirect(p, v *int) int {
	*(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(v)
	return *p
}

func paramAtomic(p, v *int) bool {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(v))
	return p == v && atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&p))) == unsafe.Pointer(v)
}

func paramTuple(p, v *int) (r int, n int) {
	*(*unsafe.Pointer)(unsafe.Pointer(&p)), n = unsafe.Pointer(v), 4
	return *p, n
}

func paramClosure(p, v *int) int {
	func() {
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		*a = unsafe.Pointer(v)
	}()
	return *p
}

func paramMap(m, o map[string]int) int {
	a := (*unsafe.Pointer)(unsafe.Pointer(&m))
	*a = *(*unsafe.Pointer)(unsafe.Pointer(&o))
	return m["o"]
}

func paramUnsafe(p unsafe.Pointer, v *int) int {
	*(**int)(unsafe.Pointer(&p)) = v
	return *(*int)(p)
}

func result(v *int) (p *int) {
	a := (*unsafe.Pointer)(unsafe.Pointer(&p))
	*a = unsafe.Pointer(v)
	return
}

func main() {
	x, y := 1, 2
	f := 2.5

	// a *T variable, written as an unsafe.Pointer
	try("saved", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		*a = unsafe.Pointer(&y)
		return *p
	})
	try("saved twice", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		*a = nil
		n := p == nil
		*a = unsafe.Pointer(&y)
		*p = 5
		return fmt.Sprint(n, y, *(*int)(*a))
	})
	try("handed", func() any {
		p := &x
		set((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(&y))
		return *p
	})
	try("handed kept", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		first := *(*int)(peek(a))
		poke(a, unsafe.Pointer(&y))
		second := *p
		pass(a, unsafe.Pointer(&x))
		return fmt.Sprint(first, second, *p, peek(a) == unsafe.Pointer(&x))
	})
	try("handed kept map", func() any {
		m, m2 := map[string]int{"a": 1}, map[string]int{"b": 2}
		a, b := (*unsafe.Pointer)(unsafe.Pointer(&m)), (*unsafe.Pointer)(unsafe.Pointer(&m2))
		poke(a, peek(b))
		return m["b"]
	})
	try("handed own", func() any {
		s := []unsafe.Pointer{nil, unsafe.Pointer(&y)}
		poke(&s[0], peek(&s[1]))
		return *(*int)(s[0])
	})
	try("back handed kept", func() any {
		up := unsafe.Pointer(&y)
		a := (**int)(unsafe.Pointer(&up))
		return peekT(a)
	})
	try("swap", func() any {
		p := &x
		old := swap((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(&y))
		return fmt.Sprint(*p, *(*int)(old), old == unsafe.Pointer(&x))
	})
	try("read after", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		p = &y
		return *a == unsafe.Pointer(&y)
	})
	try("func value", func() any {
		p := &x
		f := atomic.StorePointer
		f((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(&y))
		return *p
	})
	try("atomic saved", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		ok := atomic.CompareAndSwapPointer(a, unsafe.Pointer(&x), unsafe.Pointer(&y))
		old := atomic.SwapPointer(a, nil)
		n := p == nil
		atomic.StorePointer(a, unsafe.Pointer(&x))
		return fmt.Sprint(ok, old == unsafe.Pointer(&y), n, *p, atomic.LoadPointer(a) == unsafe.Pointer(&x))
	})
	try("field", func() any {
		h := &holder{p: &x}
		a := (*unsafe.Pointer)(unsafe.Pointer(&h.p))
		*a = unsafe.Pointer(&y)
		return *h.p
	})
	try("offset", func() any {
		h := &holder{p: &x}
		a := (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(h), unsafe.Offsetof(h.p)))
		*a = unsafe.Pointer(&y)
		return *h.p
	})
	try("element", func() any {
		s := []*int{&x, &x}
		a := (*unsafe.Pointer)(unsafe.Pointer(&s[1]))
		*a = unsafe.Pointer(&y)
		return *s[1]
	})
	try("global", func() any {
		a := (*unsafe.Pointer)(unsafe.Pointer(&gp))
		*a = unsafe.Pointer(&y)
		return *gp
	})
	try("tuple", func() any {
		p, q := &x, &x
		a, b := (*unsafe.Pointer)(unsafe.Pointer(&p)), (*unsafe.Pointer)(unsafe.Pointer(&q))
		*a, *b = unsafe.Pointer(&y), nil
		return fmt.Sprint(*p, q == nil)
	})
	try("two swapped", func() any {
		p, q := &x, &y
		a, b := (*unsafe.Pointer)(unsafe.Pointer(&p)), (*unsafe.Pointer)(unsafe.Pointer(&q))
		*a, *b = *b, *a
		return fmt.Sprint(*p, *q)
	})
	try("map", func() any {
		m, m2 := map[string]int{"a": 1}, map[string]int{"b": 2}
		a := (*unsafe.Pointer)(unsafe.Pointer(&m))
		*a = *(*unsafe.Pointer)(unsafe.Pointer(&m2))
		return m["b"]
	})
	try("struct first", func() any {
		v := pair{p: &x}
		return (*int)(*(*unsafe.Pointer)(unsafe.Pointer(&v))) == &x
	})
	try("struct nested", func() any {
		v := struct{ in pair }{pair{p: &x}}
		return (*int)(*(*unsafe.Pointer)(unsafe.Pointer(&v))) == &x
	})
	try("struct unsafe", func() any {
		v := holder2{unsafe.Pointer(&x), 7}
		return (*int)(*(*unsafe.Pointer)(unsafe.Pointer(&v))) == &x
	})
	try("struct func", func() any {
		v := struct{ f func() int }{}
		return *(*unsafe.Pointer)(unsafe.Pointer(&v)) == nil
	})
	try("struct map", func() any {
		v := struct{ f map[int]int }{map[int]int{}}
		return *(*unsafe.Pointer)(unsafe.Pointer(&v)) == nil
	})
	try("struct number", func() any {
		v := struct{ a, b uintptr }{16, 5}
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&v)))
	})
	try("struct store", func() any {
		v := pair{p: &x}
		a := (*unsafe.Pointer)(unsafe.Pointer(&v))
		*a = unsafe.Pointer(&y)
		return *v.p
	})
	try("struct store direct", func() any {
		v, w := pair{p: &x}, holder2{unsafe.Pointer(&x), 3}
		*(*unsafe.Pointer)(unsafe.Pointer(&v)) = unsafe.Pointer(&y)
		*(*unsafe.Pointer)(unsafe.Pointer(&w)) = unsafe.Pointer(&y)
		return fmt.Sprint(*v.p, *(*int)(w.p), w.n)
	})
	try("struct atomic", func() any {
		v := pair{p: &x}
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&v)), unsafe.Pointer(&y))
		return fmt.Sprint(*v.p, atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&v))) == unsafe.Pointer(&y))
	})
	try("array store direct", func() any {
		v := [2]*int{&x, &x}
		*(*unsafe.Pointer)(unsafe.Pointer(&v)) = unsafe.Pointer(&y)
		return fmt.Sprint(*v[0], *v[1])
	})
	try("array first", func() any {
		v := [2]*int{&x, &y}
		return (*int)(*(*unsafe.Pointer)(unsafe.Pointer(&v))) == &x
	})
	try("array number", func() any {
		v := [2]uintptr{16, 5}
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(&v)))
	})
	// an unsafe.Pointer variable, written as a *T
	try("back direct", func() any {
		var up unsafe.Pointer
		*(**int)(unsafe.Pointer(&up)) = &y
		return *(*int)(up)
	})
	try("back saved", func() any {
		up := unsafe.Pointer(&x)
		a := (**int)(unsafe.Pointer(&up))
		first := **a
		*a = &y
		return fmt.Sprint(first, *(*int)(up), up == unsafe.Pointer(&y))
	})
	try("back handed", func() any {
		var up unsafe.Pointer
		setT((**int)(unsafe.Pointer(&up)), &y)
		return *(*int)(up)
	})
	try("back field", func() any {
		h := &holder{}
		*(**int)(unsafe.Pointer(&h.up)) = &y
		return *(*int)(h.up)
	})
	try("back element", func() any {
		s := make([]unsafe.Pointer, 2)
		*(**int)(unsafe.Pointer(&s[1])) = &y
		return *(*int)(s[1])
	})
	try("back global", func() any {
		*(**int)(unsafe.Pointer(&gup)) = &y
		return *(*int)(gup)
	})
	try("back nil", func() any {
		up := unsafe.Pointer(&x)
		*(**int)(unsafe.Pointer(&up)) = nil
		return up == nil
	})
	try("float bits", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		*a = unsafe.Pointer(&f)
		return *p
	})
	try("other struct", func() any {
		p := &A{1, "a"}
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		b := &B{2, "b"}
		*a = unsafe.Pointer(b)
		return p.s
	})
	try("list", func() any {
		var head *node
		h := (*unsafe.Pointer)(unsafe.Pointer(&head))
		for i := range 3 {
			push(h, &node{v: i})
		}
		return fmt.Sprint(head.v, head.next.v, head.next.next.v, head.next.next.next == nil)
	})
	try("map nil", func() any {
		m := map[string]int{"a": 1}
		a := (*unsafe.Pointer)(unsafe.Pointer(&m))
		*a = nil
		return m == nil
	})
	try("uintptr", func() any {
		u := uintptr(5)
		a := (*unsafe.Pointer)(unsafe.Pointer(&u))
		*a = unsafe.Pointer(uintptr(16))
		return u
	})
	try("int", func() any {
		u := 5
		a := (*unsafe.Pointer)(unsafe.Pointer(&u))
		*a = nil
		return u
	})
	try("uintptr atomic", func() any {
		u := uintptr(5)
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&u)), unsafe.Pointer(uintptr(16)))
		return fmt.Sprint(u, atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&u)), unsafe.Pointer(uintptr(16)), nil), u)
	})
	try("func", func() any {
		g, h := func() int { return 1 }, func() int { return 2 }
		a := (*unsafe.Pointer)(unsafe.Pointer(&g))
		*a = *(*unsafe.Pointer)(unsafe.Pointer(&h))
		return g()
	})
	try("chan", func() any {
		c, d := make(chan int, 1), make(chan int, 1)
		d <- 4
		a := (*unsafe.Pointer)(unsafe.Pointer(&c))
		*a = *(*unsafe.Pointer)(unsafe.Pointer(&d))
		return <-c
	})
	try("string read", func() any {
		s := "abc"
		a := (*unsafe.Pointer)(unsafe.Pointer(&s))
		return *(*byte)(*a)
	})
	try("slice read", func() any {
		s := []int{7, 8}
		a := (*unsafe.Pointer)(unsafe.Pointer(&s))
		return *(*int)(*a)
	})
	try("iface read", func() any {
		var e any
		a := (*unsafe.Pointer)(unsafe.Pointer(&e))
		n := *a == nil
		e = 3
		return fmt.Sprint(n, *a == nil)
	})
	try("int32 kept", func() any {
		s := [4]int32{1, 0, 3, 0}
		a := (*unsafe.Pointer)(unsafe.Pointer(&s))
		*a = nil
		return s[0]
	})
	try("returned", func() any {
		p := &x
		*ret(&p) = unsafe.Pointer(&y)
		return *p
	})
	try("compare", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		return fmt.Sprint(a == ret(&p), unsafe.Pointer(a) == unsafe.Pointer(&p), a != nil)
	})
	try("back", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		q := (**int)(unsafe.Pointer(a))
		*q = &y
		return *p
	})
	try("slots", func() any {
		p := &x
		s := slots{(*unsafe.Pointer)(unsafe.Pointer(&p))}
		*s.a = unsafe.Pointer(&y)
		return fmt.Sprint(*p, *(*int)(*s.a))
	})
	try("nil pointer", func() any {
		var pp **int
		a := (*unsafe.Pointer)(unsafe.Pointer(pp))
		return a == nil
	})
	try("nil deref", func() any {
		var pp **int
		a := (*unsafe.Pointer)(unsafe.Pointer(pp))
		return *a
	})
	try("goroutine", func() any {
		p := &x
		a := (*unsafe.Pointer)(unsafe.Pointer(&p))
		done := make(chan bool)
		go func() { atomic.StorePointer(a, unsafe.Pointer(&y)); done <- true }()
		<-done
		return *p
	})
	m1, m2 := &M{1, "m"}, &M{2, "o"}
	try("receiver", func() any {
		return fmt.Sprint(m1.viaWrap(), m1.word(), m1.named(), m1.kept(m2), m1.atom(m2), m1.s)
	})
	try("parameter", func() any {
		return fmt.Sprint(paramKept(&x, &y), paramHanded(&x, &y), paramDirect(&x, &y), paramAtomic(&x, &y), paramClosure(&x, &y))
	})
	try("parameter tuple", func() any {
		r, n := paramTuple(&x, &y)
		return fmt.Sprint(r, n)
	})
	try("parameter other", func() any {
		return fmt.Sprint(paramMap(nil, map[string]int{"o": 3}), paramUnsafe(unsafe.Pointer(&x), &y), *result(&y), x)
	})
	otherViews()
}
