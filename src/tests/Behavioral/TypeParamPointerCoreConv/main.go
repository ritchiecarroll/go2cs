package main

import "fmt"

type node struct{ v int }

// NodePtr is a defined pointer type: it is in the type set of ~*node.
type NodePtr *node

// Conversion from an approximate pointer type parameter to its core pointer type.
func value[T ~*node](p T) int { return (*node)(p).v }

// Conversion from the core pointer type to the type parameter.
func wrap[T ~*node](q *node) T { return T(q) }

// Dereference of an approximate pointer type parameter, read and write.
func read[T ~*node](p T) int { return (*p).v }

func bump[T ~*node](p T) {
	(*p).v++
	*p = node{v: (*p).v * 10}
}

// A union of exact pointer terms with one core type is not erased either.
func either[T *node | NodePtr](p T) int { return (*node)(p).v + (*p).v }

// An erased parameter converted to its own pointer type is the pointer itself.
func exact[T *node](p T) int { return (*node)(p).v }

// A generic type over an approximate pointer type parameter.
type holder[P ~*node] struct{ p P }

func (h holder[P]) get() int { return (*node)(h.p).v }

func (h holder[P]) same(q *node) bool { return (*node)(h.p) == q }

// Conversions between the type parameter and a named pointer type, and between two such parameters.
func named[T ~*node](p T) NodePtr { return NodePtr(p) }

func fromNamed[T ~*node](np NodePtr) T { return T(np) }

func across[T ~*node, U ~*node](p T) U { return U(p) }

// A pointer type parameter whose value is the zero value (a nil pointer).
func isZero[T ~*node](p T) bool { return (*node)(p) == nil }

// A *node assigned, initialized and returned where the type parameter is expected: Go assigns it to every type in
// ~*node's set.
func (h holder[P]) set(q *node) holder[P] {
	h.p = q
	return h
}

func make1[P ~*node](q *node) P {
	var p P = q
	return p
}

func ret[P ~*node](q *node) P { return q }

// The same assignment on a generic type's exact pointer parameter, as a control.
type exactHolder[P *T, T any] struct{ p P }

func (h exactHolder[P, T]) set(q *T) exactHolder[P, T] {
	h.p = q
	return h
}

// Addresses taken through the dereferenced parameter alias the pointee: a field, the whole pointee, a nested field,
// and the same field under an erased [P *node].
type inner struct{ v int }

type deep struct {
	v  int
	in inner
}

type DeepPtr *deep

func addrField[P ~*deep](p P) *int { return &(*p).v }

func addrSelf[P ~*deep](p P) *deep { return &*p }

func addrNested[P ~*deep](p P) *int { return &(*p).in.v }

func addrExact[P *deep](p P) *int { return &(*p).v }

// A dereference of a field whose type is the parameter, read and written.
type derefHolder[P ~*deep] struct{ p P }

func (h derefHolder[P]) read() int { return (*h.p).v }

func (h derefHolder[P]) write(d deep) { *h.p = d }

type exactDerefHolder[P *T, T any] struct{ p P }

func (h exactDerefHolder[P, T]) get() T { return *h.p }

// A *deep where P is expected, as an argument, a literal element and an appended value, and a P where *deep is
// expected, in a declaration, an assignment, an argument and a return.
func useP[P ~*deep](p P) int { return (*p).v }

func callUseP[P ~*deep](q *deep) int { return useP[P](q) }

func literalsP[P ~*deep](q *deep) (derefHolder[P], []P) {
	ps := []P{q}
	ps = append(ps, q)
	return derefHolder[P]{q}, ps
}

func plainDeep(q *deep) int { return q.v }

func toPlainP[P ~*deep](p P) (int, *deep, *deep) {
	var q *deep = p
	var r *deep
	r = p
	return plainDeep(p), q, r
}

func backP[P ~*deep](p P) *deep { return p }

// len of a pointer-to-array type parameter.
func sizeP[P ~*[3]int](p P) int { return len(p) }

// A pointer term beside an element that adds no term (any, comparable, or a named interface of comparable) leaves
// the type set as it is: the exact term on a function is erased as [T *int] is, and the others take ICorePointer.
type Cmp interface{ comparable }

func incAny[T interface {
	*int
	any
}](p T) {
	*p += 1
}

func readAny[T interface {
	~*node
	any
}](p T) int {
	return (*node)(p).v + (*p).v
}

type cmpHolder[P interface {
	*node
	Cmp
}] struct{ p P }

func (c cmpHolder[P]) read() int { return (*c.p).v }

type approxCmpHolder[P interface {
	~*node
	Cmp
}] struct{ p P }

func (c approxCmpHolder[P]) read() int { return (*c.p).v + (*node)(c.p).v }

// range over a pointer-to-array type parameter: through the pointer, so the array is not copied.
type ArrPtr *[3]int

func sumRange[P ~*[3]int](p P) int {
	s := 0
	for i := range p {
		s += i
	}
	for _, v := range p {
		s += v
	}
	for i, v := range p {
		(*p)[2] = 10
		s += i * v
	}
	n := 0
	for range p {
		n++
	}
	return s*10 + n
}

func sumRangeExact[P *[3]int](p P) int {
	s := 0
	for i, v := range p {
		s += i + v
	}
	return s
}

// A range with at most the index variable does not evaluate a pointer-to-array operand, so a nil one is fine.
func sumKeys[P ~*[3]int](p P) int {
	s := 0
	for i := range p {
		s += i
	}
	return s
}

// The common spelling of a pointer term beside comparable: a pointer to another type parameter.
func setPair[T any, P interface {
	*T
	comparable
}](t T) (T, bool) {
	var a T
	p := P(&a)
	*p = t
	q := P(new(T))
	return *p, p != q && p != nil
}

type pairHolder[T any, P interface {
	*T
	comparable
}] struct{ t T }

func (h *pairHolder[T, P]) ptr() P { return P(&h.t) }

func (h *pairHolder[T, P]) same() bool { return h.ptr() == h.ptr() }

// A range over a pointer term beside comparable, approximate and exact: the loop goes through the pointer.
func rangeCmpTilde[P interface {
	~*[3]int
	comparable
}](p, q P) int {
	s := 0
	for _, v := range p {
		s += v
	}
	if p == q {
		s += 1000
	}
	return s
}

func rangeCmpExact[P interface {
	*[3]int
	comparable
}](p, q P) int {
	s := 0
	for i, v := range p {
		s += i * v
	}
	if p != q {
		s += 2000
	}
	return s
}

// A P where *deep is expected, each by its own path: an argument to a callee that keeps its pointer, a variadic one, an
// appended value, positional and keyed struct fields and a slice element.
func plainN(q *deep) *deep { return q }

func plainV(qs ...*deep) int { return len(qs) }

type plainHolder struct{ q *deep }

func crossP[P ~*deep](p P) (*deep, int, []*deep, plainHolder, plainHolder, []*deep) {
	var qs []*deep
	qs = append(qs, p)
	return plainN(p), plainV(p, p), qs, plainHolder{p}, plainHolder{q: p}, []*deep{p}
}

// len and cap of an erased pointer-to-array parameter, and of a call that returns one with a core pointer type.
func sizeExact[P *[3]int](p P) (int, int) { return len(p), cap(p) }

func sizeCall[P ~*[3]int](f func() P) int { return len(f()) + cap(f()) }

// A call yielding a nil pointer to an array is still evaluated, once, and its length and capacity are still 3.
func sizeExactCall[P *[3]int](f func() P) int { return len(f()) + cap(f()) }

// An index, an indexed write and a slice through a P to an array, and the address of an array field's element
// through (*p), approximate and nested.
func indexP[P ~*[3]int](p P) int {
	p[1] = 9
	p[2] += 1
	s := p[:]
	t := p[1:]
	return p[0] + p[1] + len(s) + len(t) + s[2]
}

type cell struct{ x int }

func indexElemP[P ~*[2]cell](p P) int {
	p[1].x += 10
	return p[1].x
}

type arrHolder struct{ arr [3]int }

type arrOuter struct{ in arrHolder }

func elemAddrP[P ~*arrHolder](p P) int {
	q := &(*p).arr[1]
	*q = 5
	return (*p).arr[1]
}

func nestedElemAddrP[P ~*arrOuter](p P) int {
	q := &(*p).in.arr[0]
	*q = 4
	return (*p).in.arr[0]
}

func (c *cell) inc() { c.x++ }

func elemIndexAddrP[P ~*[3]int](p P, i int) int {
	q := &p[1]
	*q = 41
	r := &p[i]
	*r += 1
	return p[1] + p[i]
}

func elemFieldAddrP[P ~*[2]cell](p P) int {
	q := &p[1].x
	*q = 7
	c := &p[0]
	c.inc()
	return p[1].x + p[0].x
}

func elemIndexAddrExact[P *[3]int](p P, i int) int {
	q := &p[1]
	*q = 41
	r := &p[i]
	*r += 1
	return p[1] + p[i]
}

func elemFieldAddrExact[P *[2]cell](p P) int {
	q := &p[1].x
	*q = 7
	c := &p[0]
	c.inc()
	return p[1].x + p[0].x
}

func main() {
	n := &node{v: 7}
	np := NodePtr(n)

	fmt.Println(value(n), value(np))

	w1 := wrap[*node](n)
	w2 := wrap[NodePtr](n)
	fmt.Println(w1 == n, (*node)(w2) == n, w1.v, (*w2).v)

	fmt.Println(read(n), read(np))
	bump(n)
	fmt.Println(n.v)
	bump(np)
	fmt.Println(n.v, read(np))

	fmt.Println(either(n), either(np))
	fmt.Println(exact(n))

	h := holder[NodePtr]{p: np}
	fmt.Println(h.get(), h.same(n), h.same(&node{v: n.v}))

	fmt.Println((*node)(named(n)) == n, (*node)(fromNamed[*node](np)) == n, (*node)(across[NodePtr, *node](np)).v)

	var zero holder[*node]
	fmt.Println(zero.same(nil), zero.same(n), isZero(zero.p), isZero(np))

	var nilp NodePtr
	fmt.Println((*node)(nilp) == nil, wrap[NodePtr](nil) == nil)

	s1 := holder[NodePtr]{}.set(n)
	s2 := holder[*node]{}.set(nil)
	fmt.Println(s1.get(), s1.same(n), (*node)(s2.p) == nil)
	fmt.Println((*node)(make1[NodePtr](n)) == n, make1[*node](n).v, (*node)(ret[NodePtr](n)).v, ret[*node](nil) == nil)
	e := exactHolder[*node, node]{}.set(n)
	fmt.Println(e.p == n, e.p.v)

	d := &deep{v: 1}
	dp := DeepPtr(d)
	*addrField(d) = 10
	*addrNested(dp) = 20
	fmt.Println(d.v, d.in.v, addrSelf(d) == d, addrSelf(dp) == d)
	*addrExact(d) = 70
	fmt.Println(d.v)

	dh := derefHolder[DeepPtr]{p: dp}
	dh.write(deep{v: 30})
	fmt.Println(dh.read(), d.v, exactDerefHolder[*deep, deep]{p: d}.get().v)

	fmt.Println(callUseP[DeepPtr](d))
	lh, lps := literalsP[DeepPtr](d)
	fmt.Println(len(lps), (*deep)(lps[1]) == d, lh.read())
	pa, pq, pr := toPlainP(dp)
	fmt.Println(pa, pq == d, pr == d, backP(dp) == d)
	fmt.Println(sizeP(&[3]int{1, 2, 3}))
	x := 4
	incAny(&x)
	fmt.Println(x, readAny(n), readAny(np), cmpHolder[*node]{p: n}.read(), approxCmpHolder[NodePtr]{p: np}.read())

	ra := [3]int{1, 2, 3}
	fmt.Println(sumRange(&ra), ra[2])
	rb := [3]int{1, 2, 3}
	fmt.Println(sumRange(ArrPtr(&rb)), rb[2], sumRangeExact(&[3]int{1, 2, 3}), sumKeys[ArrPtr](nil))

	pv, pok := setPair[int](5)
	ph := &pairHolder[node, *node]{t: node{v: 3}}
	(*ph.ptr()).v = 4
	fmt.Println(pv, pok, ph.t.v, (*ph.ptr()).v, ph.same())
	rc := [3]int{4, 6, 8}
	rd := rc
	fmt.Println(rangeCmpTilde(&rc, &rc), rangeCmpExact(&rc, &rd))

	cn, cv, cqs, ch1, ch2, cds := crossP(dp)
	fmt.Println(cn == d, cv, len(cqs), cqs[0] == d, ch1.q == d, ch2.q == d, cds[0] == d)
	calls := 0
	sl, sc := sizeExact(&[3]int{})
	sn := sizeCall(func() ArrPtr { calls++; return &rb })
	fmt.Println(sl, sc, sn, calls)
	nilCalls := 0
	nilP := func() ArrPtr { nilCalls++; return nil }
	nilQ := func() *[3]int { nilCalls++; return nil }
	fmt.Println(sizeCall(nilP), sizeExactCall(nilQ), len(nilQ()), cap(nilP()), nilCalls)
	ia := [3]int{1, 2, 3}
	ic := [2]cell{{1}, {3}}
	var ah arrHolder
	var ao arrOuter
	fmt.Println(indexP(&ia), ia, indexElemP(&ic), ic, elemAddrP(&ah), ah, nestedElemAddrP(&ao), ao)
	ja, jc, ka, kc := [3]int{1, 2, 3}, [2]cell{{1}, {2}}, [3]int{1, 2, 3}, [2]cell{{1}, {2}}
	fmt.Println(elemIndexAddrP(&ja, 2), ja, elemFieldAddrP(&jc), jc, elemIndexAddrExact(&ka, 2), ka, elemFieldAddrExact(&kc), kc)
	nestedIndex()
	slicedConv()
}
