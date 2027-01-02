package main

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"sync"
)

// GenericBodyArrayCopies: Go copies an array, or a struct holding one, at every value transfer, inside a generic body
// too. A generic body is compiled once for every type argument, so the copy cannot be the value's own Clone(); a copy
// taken there must not see a later write to its source. Each line prints the source after the write, then the copy.

type A struct {
	Arr [2]int
}

type Box[T any] struct {
	v T
}

func (b Box[T]) Get() T       { return b.v }
func (b *Box[T]) Set(v T)     { b.v = v }
func (b Box[T]) Copy() Box[T] { c := b; return c }

func lookup[K comparable, V any](m map[K]V, k K) V { return m[k] }

func at[T any](s []T, i int) T { return s[i] }

func first[T any](s []T) T {
	x := s[0]
	return x
}

func store[T any](dst *T, v T) { *dst = v }

func dup[T any](s []T) { s[1] = s[0] }

func Ptr[T any](v T) *T { return &v }

func ptrOf[T any](s []T) *T { return Ptr(s[0]) }

func ptrs[T any](s []T) []*T {
	var out []*T
	for _, v := range s {
		out = append(out, &v)
	}
	return out
}

func send[T any](s []T) T {
	ch := make(chan T, 1)
	ch <- s[0]
	return <-ch
}

func wrap[T any](s []T) Box[T] { return Box[T]{s[0]} }

func boxes[T any](b Box[T]) Box[T] {
	c := b
	return c
}

func setFirst[T ~[2]int](a T) T {
	b := a
	b[0] = 9
	return a
}

type Stack[E any] struct{ items []E }

func (s *Stack[E]) Push(v E) { s.items = append(s.items, v) }
func (s *Stack[E]) Top() E   { return s.items[len(s.items)-1] }

type Wrap[E any] struct{ V E }

func hold[E any](p Wrap[E]) *Wrap[E] { return &p }

func toAny[T any](x T) any { return any(x) }

func boxThenWrite[T ~[2]int](t T) any {
	x := any(t)
	t[0] = 9
	return x
}

// A pointer method called on a generic value parameter writes the parameter's own copy.
type Tally[T ~[2]int] struct{ v T }

func (t *Tally[T]) bump() { t.v[0]++ }

func bumpParam[T ~[2]int](t Tally[T]) { t.bump() }

// A field read out of a value parameter, returned: the caller writes what it gets back.
func firstField[T ~[2]int](t Tally[T]) T { return t.v }

// A parameter only read keeps the caller's storage only while nothing can write it: here a call writes the
// caller's array between entry and the read, and Go reads its own copy.
var shared [2]int

func writeShared() { shared[0] = 9 }

func readAfterCall[T ~[2]int](t T) int {
	writeShared()
	return t[0]
}

// Ranging a type parameter's value iterates a copy when the loop writes the value, and the value itself when it
// only reads it.
func rangeWrites[T ~[2]int](a T) (s int) {
	for i, x := range a {
		a[1-i] = 100
		s += x
	}
	return
}

func rangeReads[T ~[2]int](a T) (s int) {
	for _, x := range a {
		s += x
	}
	return
}

// A read window runs to the end of the statement holding the last read: a later argument runs before the callee
// takes its entry copy, and a goto brings control back to a read.
var later [2]int

func mutLater() int { later[0] = 9; return 0 }

func pick[T any](x T, _ int) T { return x }

type setter[T any] struct{ v T }

func (r *setter[T]) set(x T, _ int) { r.v = x }

func laterArg[T any](x T, m func() int) T { return pick(x, m()) }

func laterMethod[T any](x T, m func() int) T {
	// Built from x rather than zero: the zero of a struct holding T refuses for an array T (Known issues).
	r := setter[T]{v: x}
	r.set(x, m())
	return r.v
}

func laterFunc[T any](x T, m func() int) T {
	f := pick[T]
	return f(x, m())
}

func gotoBack[T comparable](x, want T, m func() int) (n int) {
	i := 0
loop:
	if x == want {
		n++
	}
	if i < 1 {
		i++
		m()
		goto loop
	}
	return
}

// A bound local's window is the same, and a write through a concrete pointer, slice or asserted pointer can reach
// the array it was bound from.
var laterS = [][2]int{{1, 2}}

func mutLaterS() int { laterS[0][0] = 9; return 0 }

func bindLater[T any](s []T, m func() int) T {
	v := s[0]
	return pick(v, m())
}

func bindPtr[T comparable](s []T, p *[2]int, want T) bool {
	v := s[0]
	p[0] = 9
	return v == want
}

func bindSlice[T comparable](s []T, raw []int, want T) bool {
	v := s[0]
	raw[0] = 9
	return v == want
}

func bindAssert[T comparable](s []T, want T) bool {
	v := s[0]
	if p, ok := any(&s[0]).(*[2]int); ok {
		p[0] = 9
	}
	return v == want
}

// A comma-ok map read, a type assertion and a type switch clause bind no copy, so returning the local copies.
func viaCommaOk[T any](m map[string]T, k string) T {
	v, ok := m[k]
	if !ok {
		var z T
		return z
	}
	return v
}

func viaAssert[T any](a any) T {
	v := a.(T)
	return v
}

func viaAssertOk[T any](a any) T {
	v, _ := a.(T)
	return v
}

func viaSwitch[T any](a any) T {
	switch v := a.(type) {
	case T:
		return v
	}
	var z T
	return z
}

// A type switch clause variable of type-parameter type is the clause's own copy: a write through it, or through its
// address, leaves the interface's array alone.
func switchWrite[T ~[2]int](x any) T {
	switch v := x.(type) {
	case T:
		v[0] = 9
		return v
	}
	var zero T
	return zero
}

func switchAddress[T ~[2]int](x any) *T {
	switch v := x.(type) {
	case T:
		p := &v
		(*p)[0] = 8
		return p
	}
	return nil
}

// A for-clause variable of type-parameter type, captured and written by element, flows back to the next iteration.
func clauseCapture[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

func addTen(p *int) { *p += 10 }

// The same clause variable written only through the address of its element also flows back.
func clauseAddressWrite[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		addTen(&a[1])
	}
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

type cell struct{ i, n int }

// A field of an element of a type-parameter clause variable, written or addressed, also flows back.
func clauseElemField[T ~[2]cell](start T) []T {
	var fs []func() T
	for a := start; a[0].i < 3; a[0].i++ {
		fs = append(fs, func() T { return a })
		a[1].n += 10
	}
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

func clauseElemFieldAddr[T ~[2]cell](start T) []T {
	var fs []func() T
	for a := start; a[0].i < 3; a[0].i++ {
		fs = append(fs, func() T { return a })
		addTen(&a[1].n)
	}
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

type A3 [3]int

func (a A3) Put(out *string) { *out = fmt.Sprint([3]int(a)) }

type putter interface{ Put(out *string) }

// A deferred method reads its receiver when the function returns, so the receiver keeps its copy: w writes the
// caller's array before then.
func deferRecv[T putter](a T, w func(), out *string) {
	defer a.Put(out)
	w()
}

func deferBoundRecv[T putter](s []T, w func(), out *string) {
	x := s[0]
	defer x.Put(out)
	w()
}

// A for-clause variable handed on in the body is not read for the last time: the post statement writes it after.
func clausePrev[T ~[2]int](start T) T {
	var prev T
	for b := start; b[0] < 3; b[0]++ {
		prev = b
	}
	return prev
}

func keep(kept []any, x any) []any { return append(kept, x) }

func clauseKeepAny[T ~[2]int](start T) []any {
	var kept []any
	for b := start; b[0] < 3; b[0]++ {
		kept = keep(kept, b)
	}
	return kept
}

// A range key, a range value and a received value of type-parameter type, address taken, are each the iteration's
// own variable; so is a range value of a struct type holding the parameter. With an array type argument, each must
// take the iteration's value and never refuse the zero it replaces.
func mapPtrs[K comparable, V any](m map[K]V) (*K, *V) {
	var pk *K
	var pv *V
	for k, v := range m {
		pk, pv = &k, &v
	}
	return pk, pv
}

func chanPtrs[T any](c chan T) []*T {
	var out []*T
	for v := range c {
		out = append(out, &v)
	}
	return out
}

type Cell[T any] struct{ v T }

func cellPtrs[T any](s []Cell[T]) []*Cell[T] {
	var out []*Cell[T]
	for _, c := range s {
		out = append(out, &c)
	}
	return out
}

func main() {
	m := map[string][2]int{"k": {1, 2}}
	r := lookup(m, "k")
	r[0] = 9
	fmt.Println("map read returned as T:", m["k"], r)

	b := Box[[2]int]{[2]int{1, 2}}
	g := b.Get()
	g[0] = 9
	fmt.Println("method field read:", b.v, g)

	s := [][2]int{{1, 2}, {3, 4}}
	e := at(s, 0)
	e[0] = 9
	fmt.Println("slice element returned:", s[0], e)

	f := first(s)
	f[0] = 9
	fmt.Println("slice element through a local:", s[0], f)

	var d [2]int
	src := [2]int{1, 2}
	store(&d, src)
	d[0] = 9
	fmt.Println("store through a pointer:", src, d)

	s2 := [][2]int{{1, 2}, {3, 4}}
	dup(s2)
	s2[1][0] = 9
	fmt.Println("element to element:", s2[0], s2[1])

	s3 := [][2]int{{1, 2}}
	p := ptrOf(s3)
	p[0] = 9
	fmt.Println("address of a parameter, generic caller:", s3[0], *p)

	s4 := [][2]int{{1, 2}, {3, 4}}
	ps := ptrs(s4)
	ps[0][0] = 9
	fmt.Println("address of a range value:", s4[0], *ps[0])

	s5 := [][2]int{{1, 2}}
	c := send(s5)
	c[0] = 9
	fmt.Println("channel send:", s5[0], c)

	s6 := [][2]int{{1, 2}}
	w := wrap(s6)
	w.v[0] = 9
	fmt.Println("composite element:", s6[0], w.v)

	b7 := Box[[2]int]{[2]int{1, 2}}
	c7 := boxes(b7)
	c7.v[0] = 9
	fmt.Println("generic struct copied in a generic body:", b7.v, c7.v)

	b8 := Box[[2]int]{[2]int{1, 2}}
	c8 := b8.Copy()
	c8.v[0] = 9
	fmt.Println("generic struct copied by its own method:", b8.v, c8.v)

	fmt.Println("array core type:", setFirst([2]int{1, 2}))

	// Explicit instantiation and an instantiated function value: the body copies on entry.
	ka := [2]int{1, 2}
	k1 := Ptr[[2]int](ka)
	kf := Ptr[[2]int]
	k2 := kf(ka)
	ka[0] = 7
	fmt.Println("explicit instantiation:", ka, *k1, *k2)

	// A method of a generic type, in both directions.
	sa := [2]int{1, 2}
	b9 := Box[[2]int]{}
	b9.Set(sa)
	sa[0] = 9
	g9 := b9.Get()
	g9[1] = 8
	fmt.Println("generic method set and get:", sa, b9.v, g9)

	st := &Stack[[2]int]{}
	pa := [2]int{9, 2}
	st.Push(pa)
	pa[0] = 5
	top := st.Top()
	top[1] = 7
	fmt.Println("generic method push and top:", pa, st.items[0], top)

	bs := Box[A]{}
	as := A{[2]int{1, 2}}
	bs.Set(as)
	as.Arr[0] = 6
	gs := bs.Get()
	gs.Arr[1] = 9
	fmt.Println("generic method, struct element:", as, bs.v, gs)

	// A parameter whose type contains the type parameter.
	wv := Wrap[[2]int]{[2]int{1, 2}}
	h := hold(wv)
	wv.V[0] = 9
	fmt.Println("parameter type containing T:", wv.V, h.V)

	// An explicit conversion to any inside a generic body.
	ca := [2]int{1, 2}
	xa := toAny(ca)
	ca[0] = 4
	fmt.Println("explicit any in a generic body:", ca, xa)
	fmt.Println("explicit any, then a write to the parameter:", boxThenWrite([2]int{1, 2}))
	ta := Tally[[2]int]{[2]int{1, 2}}
	bumpParam(ta)
	ff := firstField(ta)
	ff[1] = 9
	fmt.Println("pointer method on a value parameter, then a field read:", ta.v, ff)

	// Standard library generic bodies.
	orig := [][2]int{{1, 2}, {3, 4}}
	cl := slices.Clone(orig)
	cl[0][0] = 9
	fmt.Println("slices.Clone:", orig[0], cl[0])

	ins := slices.Insert([][2]int{{5, 6}}, 0, orig[1])
	ins[0][0] = 9
	fmt.Println("slices.Insert:", orig[1], ins[0])

	del := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	kept := del[2]
	del = slices.Delete(del, 0, 1)
	del[1][0] = 9
	fmt.Println("slices.Delete:", kept, del)

	rv := [][2]int{{1, 2}, {3, 4}}
	slices.Reverse(rv)
	rv[0][0] = 9
	fmt.Println("slices.Reverse:", rv)

	so := [][2]int{{3, 4}, {1, 2}}
	sort.Slice(so, func(i, j int) bool { return so[i][0] < so[j][0] })
	so[0][0] = 9
	fmt.Println("sort.Slice:", so)

	mv := map[string][2]int{"a": {1, 2}}
	mc := maps.Clone(mv)
	x := mc["a"]
	x[0] = 9
	fmt.Println("maps.Clone:", mv["a"], mc["a"])

	vals := slices.Collect(maps.Values(mv))
	vals[0][0] = 9
	fmt.Println("maps.Values:", mv["a"], vals[0])

	all := [][2]int{{1, 2}}
	// Named, so the loop stays a lowered loop, which this row tests.
	elements := slices.All(all)
	for _, v := range elements {
		v[0] = 9
	}
	fmt.Println("slices.All:", all[0])

	var sm sync.Map
	sm.Store("a", [2]int{1, 2})
	l1, _ := sm.Load("a")
	a1 := l1.([2]int)
	a1[0] = 9
	l2, _ := sm.Load("a")
	fmt.Println("sync.Map:", l2, a1)

	sv := [][2]int{{1, 2}}
	cv := slices.Collect(slices.Values(sv))
	cv[0][0] = 9
	fmt.Println("slices.Values:", sv[0], cv[0])

	mf := [][2]int{{1, 2}, {3, 4}}
	mx := slices.MaxFunc(mf, func(a, b [2]int) int { return a[0] - b[0] })
	mx[0] = 9
	fmt.Println("slices.MaxFunc:", mf[1], mx)

	mm := map[string][2]int{"a": {1, 2}}
	cp := map[string][2]int{}
	maps.Copy(cp, mm)
	fmt.Println("maps.Copy:", mm["a"], cp["a"])

	ks := map[[2]int]bool{{1, 2}: true}
	keys := slices.Collect(maps.Keys(ks))
	keys[0][0] = 9
	fmt.Println("maps.Keys:", ks[[2]int{1, 2}], keys[0])

	rep := slices.Repeat([][2]int{{1, 2}}, 2)
	rep[0][0] = 9
	fmt.Println("slices.Repeat:", rep)

	cc := [][2]int{{1, 2}}
	con := slices.Concat(cc, cc)
	con[0][0] = 9
	fmt.Println("slices.Concat:", cc[0], con)

	ov := [2]int{1, 2}
	once := sync.OnceValue(func() [2]int { return ov })
	o1 := once()
	o1[0] = 9
	fmt.Println("sync.OnceValue:", once(), o1)

	var sr sync.Map
	sr.Store("a", [2]int{1, 2})
	sr.Range(func(k, v any) bool { a := v.([2]int); a[0] = 9; return true })
	l3, _ := sr.Load("a")
	fmt.Println("sync.Map.Range:", l3)

	// iter.Pull with an array element type refuses when called: its state holds a zero of the element (Known
	// issues). ArrayTypeArgZeroRefusals pins that refusal, so this row does not repeat it.

	// Near misses: an int type argument copies as a C# struct does.
	mi := map[string]int{"k": 1}
	ri := lookup(mi, "k")
	ri++
	fmt.Println("near miss, int map read:", mi["k"], ri)
	si := []int{1, 2}
	dup(si)
	si[1] = 9
	fmt.Println("near miss, int element to element:", si)

	shared = [2]int{1, 2}
	fmt.Println("read-only parameter, caller's array written by a call:", readAfterCall(shared), shared)
	ra := [2]int{1, 2}
	fmt.Println("range over a type parameter's value:", rangeWrites(ra), rangeReads(ra), ra)

	later = [2]int{1, 2}
	fmt.Println("later argument runs code:", laterArg(later, mutLater), later)
	later = [2]int{1, 2}
	fmt.Println("later argument, method:", laterMethod(later, mutLater), later)
	later = [2]int{1, 2}
	fmt.Println("later argument, func value:", laterFunc(later, mutLater), later)
	later = [2]int{1, 2}
	fmt.Println("goto back to a read:", gotoBack(later, [2]int{1, 2}, mutLater), later)

	laterS[0] = [2]int{1, 2}
	fmt.Println("bound local, later argument runs code:", bindLater(laterS, mutLaterS), laterS[0])
	bs1 := [][2]int{{1, 2}}
	fmt.Println("bound local, write through a pointer:", bindPtr(bs1, &bs1[0], [2]int{1, 2}), bs1[0])
	bs2 := [][2]int{{1, 2}}
	fmt.Println("bound local, write through a slice:", bindSlice(bs2, bs2[0][:], [2]int{1, 2}), bs2[0])
	bs3 := [][2]int{{1, 2}}
	fmt.Println("bound local, write after a type assertion:", bindAssert(bs3, [2]int{1, 2}), bs3[0])

	vm := map[string][2]int{"a": {1, 2}}
	r1 := viaCommaOk(vm, "a")
	r1[0] = 9
	var ia any = [2]int{1, 2}
	r2 := viaAssert[[2]int](ia)
	r2[0] = 9
	r3 := viaAssertOk[[2]int](ia)
	r3[0] = 9
	r4 := viaSwitch[[2]int](ia)
	r4[0] = 9
	fmt.Println("comma-ok, assertion and switch binds returned:", vm["a"], ia, r1, r2, r3, r4)

	var swa any = [2]int{1, 2}
	sw := switchWrite[[2]int](swa)
	sp := switchAddress[[2]int](swa)
	fmt.Println("type switch write, address:", sw, *sp, swa)
	fmt.Println("for clause captured, element write:", clauseCapture([2]int{0, 5}))
	fmt.Println("for clause captured, address write:", clauseAddressWrite([2]int{0, 5}))
	fmt.Println("for clause captured, element field write and address:", clauseElemField([2]cell{}), clauseElemFieldAddr([2]cell{}))

	da := A3{1, 2, 3}
	var dout string
	deferRecv(da, func() { da[0] = 99 }, &dout)
	ds := []A3{{1, 2, 3}}
	var bout string
	deferBoundRecv(ds, func() { ds[0][0] = 99 }, &bout)
	fmt.Println("deferred receiver, bound deferred receiver:", dout, bout)
	fmt.Println("for clause handed on, kept as any:", clausePrev([2]int{0, 1}), clauseKeepAny([2]int{0, 1}))

	zm := map[[2]int][2]int{{1, 2}: {3, 4}}
	zk, zv := mapPtrs(zm)
	zk[0], zv[0] = 5, 7
	fmt.Println("address of a range key and value:", *zk, *zv, zm)

	zch := make(chan [2]int, 2)
	zch <- [2]int{1, 2}
	zch <- [2]int{3, 4}
	close(zch)
	zcps := chanPtrs(zch)
	zcps[0][0] = 9
	fmt.Println("address of a received range value:", *zcps[0], *zcps[1])

	zcs := []Cell[[2]int]{{[2]int{1, 2}}}
	zcp := cellPtrs(zcs)
	zcp[0].v[0] = 4
	fmt.Println("address of a range struct holding the parameter:", zcs[0], *zcp[0])

	constraintCopies()

	laterWrites()
	deferredReceivers()

	sameAssignment()

	namedResults()
}
