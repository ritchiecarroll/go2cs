package main

import (
	"encoding/json"
	"fmt"
	"sync"
	"unsafe"
)

// The same for a FUNCTION LITERAL's pointer parameter: it is a variable the literal declares at entry, as a declaration's
// is. `&p` made a pointer to a copy there, and a store through it was lost with no word.

type T struct{ N int }

func (t *T) add()    { t.N++ }
func (t T) get() int { return t.N }

func list(vs ...int) *Node {
	var h *Node
	for i := len(vs) - 1; i >= 0; i-- {
		h = &Node{vs[i], h}
	}
	return h
}

func show(n *Node) (s string) {
	for ; n != nil; n = n.next {
		s += fmt.Sprint(n.val, " ")
	}
	return
}

func setT(q **T, v *T) { *q = v }

var inPackageVar = func(p, o *T) int { q := &p; *q = o; return p.N }

// The everyday form: remove from a linked list through the address of the link.
var remove = func(head *Node, v int) *Node {
	for pp := &head; *pp != nil; {
		if (*pp).val == v {
			*pp = (*pp).next
		} else {
			pp = &(*pp).next
		}
	}
	return head
}

func store[E any](p *E, v E) { *p = v }

func generic[E any](a, b *E) func(*E) *E {
	return func(p *E) *E {
		store(&p, b)
		return p
	}
}

type each func(p *T, use func(**T))

type box struct{ fn func(p *T) *T }

func literalUses() {
	a, b := &T{1}, &T{2}

	fmt.Println(show(remove(list(1, 2, 1, 3, 1), 1)))
	fmt.Println(remove(list(1), 1) == nil)

	x, y := 5, 6
	fmt.Println(*generic(&x, &y)(&x))

	// decode into the parameter, nil at the call
	dec := func(p *T) *T {
		if err := json.Unmarshal([]byte(`{"N":9}`), &p); err != nil {
			fmt.Println(err)
		}
		return p
	}
	fmt.Println(dec(nil).N, dec(&T{}).N)

	// assigned and addressed
	walk := func(p *Node) int {
		q := &p
		s := 0
		for p != nil {
			s += (*q).val
			p = p.next
		}
		*q = &Node{val: 100}
		return s + p.val
	}
	fmt.Println(walk(list(1, 2, 3)))

	// one name twice
	p := a
	in := func(p *T) *T {
		q := &p
		*q = b
		return p
	}
	fmt.Println(in(p).N, p.N)

	// two parameters, a result and a blank
	swap := func(p, q *T, _ *T) (r *T) {
		pp, qq := &p, &q
		*pp, *qq = *qq, *pp
		rr := &r
		*rr = q
		return
	}
	fmt.Println(swap(a, b, nil).N)

	// kept past the call
	var kept []**T
	keep := func(p *T) { kept = append(kept, &p) }
	keep(a)
	keep(b)
	*kept[0] = &T{40}
	fmt.Println((*kept[0]).N, (*kept[1]).N, a.N)

	// a method, by pointer and by value, and a field's address
	m := func(p *T) (int, int) {
		q := &p
		(*q).add()
		n := &p.N
		*n += 10
		*q = b
		return p.get(), b.N
	}
	fmt.Println(m(&T{1}))

	// shared with goroutines
	var wg sync.WaitGroup
	var mu sync.Mutex
	conc := func(p *T) int {
		for i := range 4 {
			wg.Add(1)
			go func() { defer wg.Done(); mu.Lock(); defer mu.Unlock(); q := &p; *q = &T{(*q).N + i} }()
		}
		wg.Wait()
		return p.N
	}
	fmt.Println(conc(&T{0}))

	// nested literals with a parameter each
	nest := func(p *T) int {
		f := func(p *T) int { q := &p; *q = &T{p.N * 10}; return p.N }
		q := &p
		*q = &T{3}
		return f(p) + p.N
	}
	fmt.Println(nest(a))

	// in a struct, a map and as an argument
	bx := box{fn: func(p *T) *T { q := &p; *q = b; return p }}
	mp := map[string]func(*T) *T{"k": func(p *T) *T { store(&p, b); return p }}
	var e each = func(p *T, use func(**T)) { use(&p); fmt.Println(p.N) }
	fmt.Println(bx.fn(a) == b, mp["k"](a) == b)
	e(a, func(pp **T) { *pp = &T{77} })
	fmt.Println(a.N, b.N)

	// a pointer to an array and to a pointer
	arr := func(p *[2]int) int { q := &p; *q = &[2]int{7, 8}; p[0]++; return p[0] + len(p) }
	dbl := func(p **T) int { q := &p; o := &T{12}; *q = &o; return (**p).N }
	fmt.Println(arr(&[2]int{}), dbl(&a), a.N)

	// recursion and a nil receiver
	var rec func(p *Node, d int) int
	rec = func(p *Node, d int) int {
		q := &p
		if d == 0 {
			*q = nil
		}
		if p == nil {
			return 0
		}
		return p.val + rec(p.next, d-1)
	}
	fmt.Println(rec(list(1, 2, 3, 4), 2))
	func(p *T) {
		defer func() { fmt.Println(recover() != nil, p == nil) }()
		q := &p
		fmt.Println((*q).N)
	}(nil)
}

// how the literal is called
func literalCalls() {
	a, b := &T{1}, &T{2}
	stored := func(p *T) int { q := &p; *q = b; return p.N }
	handed := func(p *T) int { setT(&p, b); p.add(); return p.N }
	inner := func(p *T) int {
		func() { q := &p; *q = b }()
		return p.N
	}
	field := func(p *T) int { q := &p.N; *q = 7; return p.N }
	word := func(p *T) int { *(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(b); return p.N }
	fmt.Println(stored(a), handed(a), inner(a), word(a), inPackageVar(a, b), a.N)
	fmt.Println(field(a), a.N)
	func(p *T) { q := &p; *q = b; fmt.Println("called:", p.N) }(a)
	defer func(p *T) { q := &p; *q = b; fmt.Println("deferred:", p.N) }(a)
	c := make(chan int)
	go func(p *T) { q := &p; *q = b; c <- p.N }(a)
	fmt.Println("go:", <-c)
}
