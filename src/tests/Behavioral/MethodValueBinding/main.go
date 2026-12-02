// Go evaluates a method value's receiver once, when the method value is bound, and saves a copy of it for a value
// receiver. Each row binds a method value, changes or re-reads the receiver's source, then calls the func value.
package main

import "fmt"

type N int

func (n N) Get() N { return n }

// send waits for gate, so the caller has written the receiver's source before the method reads its copy.
func (n N) send(gate chan bool, ch chan N) { <-gate; ch <- n }

type F float64

func (f F) Get() F { return f }

type B bool

func (b B) Get() B { return b }

type S string

func (s S) Get() S { return s }

type node struct{ kind int }

func (n node) Val() int       { return n.kind }
func (n node) Plus(d int) int { return n.kind + d }
func (n *node) PVal() int     { return n.kind * 100 }
func (n node) show()          { fmt.Println("show", n.kind) }
func (n *node) pshow()        { fmt.Println("pshow", n.kind) }

type C struct{ n int }

func (c C) Get() int { return c.n }

func (c C) report(gate chan bool, ch chan int) { <-gate; ch <- c.n }

func (c C) print(tag string) { fmt.Println(tag, c.n) }

func (n N) printed() N { fmt.Println("printed", n); return n }

var gn N = 5

// Package-level initializers: Go saves each receiver when the var is initialized, before main writes the source.
var gs = []node{{1}}
var pkgIndex = gs[0].Val
var gb N = 3
var pkgBasic = gb.Get
var gw = W{&C{4}}
var pkgPromoted = gw.Get
var pkgForward = later[0].Val // reads a var declared below, so its initializer runs in the package's init order
var later = []node{{6}}

type I interface{ Val() int }

type W struct{ *C }

type V struct{ C }

type G interface{ Get() int }

type SI struct{ G }

type WP struct{ *SI }

type pair struct{ a, b node }

type holder struct{ f func() int }

type VN struct{ node }

var trace []string

func mk() node { trace = append(trace, "mk"); return node{1} }

func hl() int { trace = append(trace, "h"); return 3 }

func useL(a int, f func() int) int { return a + f() }

func twice(f func() int) int { return f() + f() }

func never(f func() int) int { return 0 }

var kept func() int

func keep(f func() int) { kept = f }

func callN(f func() N) N { return f() }

type buf []int

func (b buf) bump() int { b[0]++; return b[0] }

func retIndex(s []node) func() int { return s[0].Val }

// apply calls f after writing the receiver's source through p: f still sees the value saved at binding.
func apply(f func() int, p *node) bool {
	p.kind--
	return f() == 7
}

func main() {
	// A named basic receiver under :=, = and a loop.
	n := N(1)
	f := n.Get
	n = 2
	var g func() N
	m := N(3)
	g = m.Get
	m = 4
	fmt.Println("basic", f(), g())
	x := N(10)
	for i := 0; i < 2; i++ {
		fx := x.Get
		x++
		fmt.Println("basic loop", fx())
	}
	fl, bo, st := F(1.5), B(true), S("a")
	ff, fb, fs := fl.Get, bo.Get, st.Get
	fl, bo, st = 2.5, false, "b"
	fmt.Println("basic kinds", ff(), fb(), fs())

	// A go statement on a named basic receiver: the receiver is read at the go statement.
	ch := make(chan N, 20)
	gate := make(chan bool)
	for i := range 20 {
		r := N(i)
		go r.send(gate, ch)
		r = -1000
		_ = r
		gate <- true
	}
	sum := N(0)
	for range 20 {
		sum += <-ch
	}
	fmt.Println("basic go", sum)

	// A promoted value method through a pointer.
	w := W{&C{1}}
	wf := w.Get
	w.n = 9
	pv := &V{C{1}}
	pf := pv.Get
	pv.n = 9
	fmt.Println("promoted", wf(), pf())

	// A method of an embedded interface promoted through a pointer: Go saves the interface value.
	psi := &SI{C{1}}
	fpsi := psi.Get
	wp := WP{&SI{C{1}}}
	fwp := wp.Get
	keep(psi.Get)
	psi.G = C{2}
	wp.G = C{2}
	fmt.Println("promoted iface", fpsi(), fwp(), kept())

	// A receiver that is a call, index, map read, assertion, receive or field chain, in every position.
	trace = nil
	t1 := twice(mk().Val)
	fmt.Println("call arg twice", t1, len(trace))
	trace = nil
	never(mk().Val)
	fmt.Println("call arg never", len(trace))
	s := []node{{7}}
	s[0].kind = 7
	keep(s[0].Val)
	s[0].kind = 9
	fmt.Println("index arg", kept())
	mp := map[string]node{"k": {3}}
	keep(mp["k"].Val)
	mp["k"] = node{4}
	fmt.Println("map arg", kept())
	var a any = node{5}
	keep(a.(node).Val)
	a = node{6}
	fmt.Println("assert arg", kept())
	nc := make(chan node, 3)
	nc <- node{1}
	nc <- node{2}
	nc <- node{3}
	fmt.Println("recv arg", twice((<-nc).Val), len(nc))
	loc := pair{node{1}, node{2}}
	keep(loc.b.Val)
	loc.b.kind = 8
	pl := &pair{node{1}, node{2}}
	k1 := kept
	keep(pl.b.Val)
	pl.b.kind = 8
	fmt.Println("field arg", k1(), kept())
	s[0].kind = 7
	rf := retIndex(s)
	s[0].kind = 9
	fmt.Println("return", rf())
	s[0].kind = 7
	fs2 := []func() int{s[0].Val}
	hs := holder{f: s[0].Val}
	fc := make(chan func() int, 1)
	fc <- s[0].Val
	s[0].kind = 9
	fmt.Println("literal send", fs2[0](), hs.f(), (<-fc)())

	// Near misses that were right before: a var declaration, an interface receiver, a pointer receiver,
	// and a constant receiver, which reads the same value at every call and needs no temp.
	vn := N(1)
	var fv = vn.Get
	vn = 2
	var iv I = node{5}
	fi := iv.Val
	iv = node{6}
	pn := node{7}
	fp := pn.PVal
	pn.kind = 8
	fmt.Println("near miss", fv(), fi(), fp(), callN(N(4).Get))

	// A literal receiver: a struct literal of constants is the same at every call and stays inline; a slice
	// literal shares one backing array between the calls of the saved receiver, so it is copied once.
	fmt.Println("literal receivers", twice(node{3}.Val), twice(buf{1}.bump))
	fk := N(5).Get
	fl4 := node{4}.Val
	fmt.Println("literal assign", fk(), fl4())

	// Under && and in a loop condition, with a receiver that is not an identifier.
	s[0].kind = 7
	ok := len(s) > 0 && apply(s[0].Val, &s[0])
	s[0].kind = 7
	c := 0
	for c < 3 && apply(s[0].Val, &s[0]) {
		c++
	}
	fmt.Println("operand loop", ok, c, s[0].kind)

	// Package-level initializers.
	gs[0].kind = 9
	gb = 8
	gw.n = 7
	later[0].kind = 0
	fmt.Println("package init", pkgIndex(), pkgBasic(), pkgPromoted(), pkgForward())

	// A package-level receiver under :=, go and defer.
	gf := gn.Get
	go gn.send(gate, ch)
	gn = 6
	gate <- true
	fmt.Println("package", gf(), <-ch)

	// go and defer of a promoted method through a pointer.
	ic := make(chan int, 1)
	go w.report(gate, ic)
	w.n = 3
	gate <- true
	fmt.Println("promoted go", <-ic)
	leftCalls()
	leftCalls2()
	valuePromoted()
	copiedLeft()
	copiedRight()
	boundRight()
	conditionCopies()
	commaOkCopies()
	spreadThunks()
	switchCopies()
	tupleSnapshots()
	deferPromoted()

	// A value method deferred beside a pointer method on the same local, and beside a closure that sees a later write.
	deferPair()
	deferBoxed()
	deferBasic()
	arrayCopies()
	funcReceivers()
}

func deferPromoted() {
	w := W{&C{1}}
	defer w.print("promoted defer")
	w.n = 4
}

func deferBoxed() {
	c := make(chan N, 2)
	gate := make(chan bool, 1)
	t := N(1)
	go t.send(gate, c)
	defer func() { fmt.Println("boxed defer", <-c) }()
	defer t.send(gate, c)
	g := func() N { return t }
	pt := &t
	*pt = 2
	gate <- true
	fmt.Println("boxed", g(), <-c)
	gate <- true
}

func deferBasic() {
	n := N(1)
	defer n.printed()
	n = 9
}

func deferPair() {
	t := node{1}
	defer t.show()
	defer t.pshow()
	t.kind = 5
}

// A call written to the left of a copied receiver still runs first.
func leftCalls() {
	trace = nil
	r := useL(hl(), mk().Val)
	a, f := hl(), mk().Val
	var x int
	var k func() int
	x, k = hl(), mk().Val
	ch := make(chan node, 1)
	ch <- node{2}
	q := useL(hl(), (<-ch).Val)
	lit := holder{f: useLf(hl(), mk().Val)}
	fmt.Println("left calls", r, a, f(), x, k(), q, lit.f(), trace)
}

func useLf(a int, f func() int) func() int { return func() int { return a + f() } }

// The same order holds in a binary operand, a return, a method value with parameters and a deferred call.
func leftCalls2() {
	trace = nil
	s := hl() + twice(mk().Val)
	ra, rf := leftReturn()
	p := useP(hl(), mk().Plus)
	leftDefer()
	fmt.Println("left calls 2", s, ra, rf(), p, trace)
}

func leftReturn() (int, func() int) { return hl(), mk().Val }

func useP(a int, f func(int) int) int { return f(a) }

func leftDefer() {
	defer useL(hl(), mk().Val)
	trace = append(trace, "body")
}

func mkvn() VN    { trace = append(trace, "mkvn"); return VN{node{3}} }
func mkpn() *node { trace = append(trace, "mkpn"); return &node{2} }

// A value method promoted through value embeds copies the outer value at binding; a pointer method on a call's
// pointer result keeps its call in Go's order under :=.
func valuePromoted() {
	trace = nil
	b := useL(hl(), mkvn().Val)
	t := twice(mkvn().Val)
	vs := []VN{{node{5}}}
	g := vs[0].Val
	keep := func(f func() int) func() int { return f }(vs[0].Val)
	vs[0].kind = 9
	a, f := hl(), mkpn().PVal
	fmt.Println("value promoted", b, t, g(), keep(), a, f(), trace)
}

type CI struct{ n int }

func (c CI) Get() int  { return c.n }
func (c *CI) Inc() int { c.n++; return 0 }

type WI struct{ *CI }

var pci CI
var tis = []node{{1}}

func bumpPci() int  { pci.n = 10; return 0 }
func writeTis() int { tis[0].kind = 9; return 0 }

// A copied receiver with no call of its own is still copied after the calls written to its left.
func copiedLeft() {
	var c CI
	a := useL(c.Inc(), c.Get)
	b := useL(bumpPci(), pci.Get)
	w := WI{&CI{}}
	d := useL(w.Inc(), w.Get)
	e := useL(writeTis(), tis[0].Val)
	tis[0].kind = 1
	m := map[int]func() int{writeTis(): tis[0].Val}
	fmt.Println("copied left", a, b, d, e, m[0]())
}

type VI struct{ CI }

func use3(a int, f func() int, b int) int { return a + f() + b }

func store(f func() int) int { kept = f; stores++; return 0 }

var stores int

func setCI(p *CI, v int) int { p.n = v; return 0 }

// A copied receiver that runs nothing is read after the statement's calls, as gc reads any other operand, so a call
// written to its right that writes it runs first.
func copiedRight() {
	c := CI{100}
	a := use3(0, c.Get, c.Inc())
	v := VI{CI{100}}
	b := use3(0, v.Get, v.Inc())
	m := CI{100}
	d := use3(m.Inc(), m.Get, m.Inc())
	w := WI{&CI{100}}
	e := use3(0, w.Get, w.Inc())
	s := []CI{{100}}
	g := use3(0, s[0].Get, s[0].Inc())
	fmt.Println("copied right", a, b, d, e, g)
}

// A method value in a switch tag copies its receiver once, before the cases; one in a lone label copies it when the
// label is tried. A type switch guard is evaluated once too, also for an arm that re-binds it with more than one type.
func switchCopies() {
	c := CI{1}
	switch store(c.Get) {
	case 0:
		c.Inc()
		fmt.Println("switch tag", kept())
	}
	d := CI{2}
	switch {
	case d.n > 5:
	case store(d.Get) == 0:
		d.Inc()
		fmt.Println("switch label", kept())
	}
	e := CI{3}
	switch {
	case store(e.Get) == 0:
		e.Inc()
		fallthrough
	case e.n > 100:
		fmt.Println("switch fallthrough", kept())
	}
	g := CI{4}
	stores = 0
	switch v := any(store(g.Get)).(type) {
	case int, string:
		g.Inc()
		fmt.Println("switch guard", v, kept(), stores)
	}
	k := CI{100}
	r1, r2, r3, r4 := 0, 0, 0, 0
	switch x := any(use3(0, k.Get, k.Inc())).(type) {
	case int, int8:
		r1 = x.(int)
	}
	switch x := any(use3(0, k.Get, k.Inc())).(type) {
	case int:
		r2 = x
	}
	p := &CI{100}
	switch x := any(use3(0, p.Get, p.Inc())).(type) {
	case int:
		r3 = x
	}
	gi = C{100}
	switch x := any(use3(0, gi.Get, resetGI())).(type) {
	case int:
		r4 = x
	}
	fmt.Println("switch guard right", r1, r2, r3, r4)
}

// A tuple's receiver snapshot stands for the method value's receiver alone, never for the variable elsewhere in the
// statement.
func tupleSnapshots() {
	d := CI{0}
	fn, a := d.Get, d.Inc()
	e := CI{0}
	fn2, a2 := e.Get, setCI(&e, 7)
	g := CI{3}
	fn3, p := g.Get, &g
	p.n = 30
	k := CI{4}
	fn5, fn6 := k.Get, k.Inc
	fn6()
	fmt.Println("tuple snapshots", fn(), a, d.n, fn2(), a2, e.n, fn3(), g.n, fn5(), k.n)
}

func (c *CI) PGet() int { return c.n }

// A method value that binds its receiver without a copy, an interface or a pointer, reads it after the statement's
// calls too: a later call that reassigns it is seen.
func boundRight() {
	var i G = C{5}
	a := use3(0, i.Get, func() int { i = C{6}; return 0 }())
	p := &CI{7}
	b := use3(0, p.PGet, func() int { p = &CI{8}; return 0 }())
	fmt.Println("bound right", a, b)
}

var pcc = CI{50}
var pkgRight = use3(0, pcc.Get, pcc.Inc())

// A copy sequenced inside a condition (a lone label, a second label, the right operand of &&, a loop condition) reads
// its receiver after the condition's calls as well, and a value method through a pointer copies the pointee after them.
func conditionCopies() {
	b := CI{100}
	switch {
	case use3(0, b.Get, b.Inc()) == 101:
		fmt.Println("condition lone label case")
	default:
		fmt.Println("condition lone label default")
	}
	k := CI{0}
	switch {
	case use3(0, k.Get, k.Inc()) == 1, store(k.Get) == 7:
		fmt.Println("condition two labels case")
	default:
		fmt.Println("condition two labels default")
	}
	a := CI{100}
	if len(trace) >= 0 && use3(0, a.Get, a.Inc()) == 101 {
		fmt.Println("condition and true")
	} else {
		fmt.Println("condition and false")
	}
	d := CI{100}
	n := 0
	for use3(0, d.Get, d.Inc()) < 103 && n < 10 {
		n++
	}
	e := &CI{100}
	x := use3(0, e.Get, e.Inc())
	v := &VI{CI{100}}
	y := use3(0, v.Get, v.Inc())
	z := 0
	if use3(0, e.Get, e.Inc()) == 102 {
		z = 1
	}
	fmt.Println("condition loop and pointee", n, d.n, x, y, z, pkgRight)
}

var gi G

func resetGI() int { gi = C{200}; return 0 }

// A comma-ok form and a select receive read a copied receiver after the calls in their operand too.
func commaOkCopies() {
	g := CI{100}
	v, isInt := any(use3(0, g.Get, g.Inc())).(int)
	m := map[int]string{0: "x"}
	h := CI{100}
	w, has := m[use3(0, h.Get, h.Inc())-101]
	chs := []chan int{make(chan int, 1), make(chan int, 1)}
	chs[1] <- 7
	a := CI{100}
	got := 0
	select {
	case r := <-chs[use3(0, a.Get, a.Inc())-100]:
		got = r
	default:
		got = -1
	}
	fmt.Println("comma ok", v, isInt, w, has, got)
}

var spreadDone = make(chan bool, 4)

func two() (int, int) { return 1, 2 }

func (n N) Pair(a, b int) { fmt.Println("spread pair N", int(n), a, b); spreadDone <- true }

func (c C) Pair(a, b int) { fmt.Println("spread pair C", c.n, a, b); spreadDone <- true }

// A deferred or spawned call whose arguments spread a multi-value call saves its receiver at the statement: a named
// basic local, and a value method promoted through an embedded pointer, each written after the statement.
func spreadThunks() {
	func() {
		n := N(3)
		defer n.Pair(two())
		go n.Pair(two())
		n = 30
		<-spreadDone
	}()
	<-spreadDone
	func() {
		w := W{&C{4}}
		defer w.Pair(two())
		go w.Pair(two())
		w.n = 40
		<-spreadDone
	}()
	<-spreadDone
}
