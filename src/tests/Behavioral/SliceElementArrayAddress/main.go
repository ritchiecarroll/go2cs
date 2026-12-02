// SliceElementArrayAddress guards the address of an ARRAY element whose chain reaches a SLICE element (or another
// place that holds no box of its own): `&local[i].cells[j]`, `&s[1][1]`, `&t.rows[i].cells[j]` through a pointer, and
// a pointer method called on such an element, `s[1].mids[1].counter.inc()`. The C# named a box the variable does not
// have (`Ꮡlocal[i]…`, CS0103) or called `at` on an array value (CS1061); the element's own box is the root, as a
// package slice already had it: `Ꮡ(local, i).at(row.Ꮡcells, j)`. Every row writes through the pointer and reads the
// value back through the root (P3's FOUND of 2026-12-01; G's address-chain roots K3, and K1, K4, K7 beside it).
package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type row struct{ cells [3]int }

type mid struct{ counter counter }

type outer struct{ mids [2]mid }

// pmid embeds counter, so `inc` is promoted onto it.
type pmid struct{ counter }

type pouter struct{ mids [2]pmid }

type holder struct{ rows []row }

type slots struct{ slots [3]counter }

type sh struct{ sl []slots }

var gt = []row{{}, {}, {}}

// P3's root kinds for `&slice[i].arr[j]`.

func localSlice() {
	local := []row{{}, {}}
	p := &local[1].cells[2]
	*p = 5
	fmt.Println("local slice", local[1].cells)
}

func sliceParam(rows []row) {
	p := &rows[1].cells[2]
	*p = 6
}

func (h holder) valueRecv(i, j int) {
	p := &h.rows[i].cells[j]
	*p = 7
}

func ptrParam(t *holder, i, j int) {
	p := &t.rows[i].cells[j]
	*p = 8
}

func ptrLocal() {
	t := &holder{rows: []row{{}, {}}}
	p := &t.rows[1].cells[0]
	*p = 9
	fmt.Println("pointer local", t.rows[1].cells)
}

func structLocalSliceField() {
	var x sh
	x.sl = make([]slots, 2)
	p := &x.sl[1].slots[2]
	p.n = 3
	fmt.Println("struct local slice field", x.sl[1].slots[2].n)
}

func sliceOfArrays() {
	g := [][2]slots{{}, {}}
	p := &g[1][1].slots[0]
	p.n = 4
	fmt.Println("slice of arrays", g[1][1].slots[0].n)
}

func nestedField() {
	s := []outer{{}, {}}
	p := &s[1].mids[1].counter
	p.n = 2
	s[1].mids[1].counter.inc()
	f := s[0].mids[0].counter.inc
	f()
	fmt.Println("nested field and pointer method", s[1].mids[1].counter.n, s[0].mids[0].counter.n)
}

// P3's (c): the promoted pointer method on an array element of a slice element, called and bound.
func promotedMethod() {
	s := []pouter{{}, {}}
	s[1].mids[1].inc()
	g := s[0].mids[1].inc
	g()
	g()
	fmt.Println("promoted method", s[1].mids[1].n, s[0].mids[1].n)
}

func packageSlice() {
	p := &gt[1].cells[2]
	*p = 11
	fmt.Println("package slice", gt[1].cells)
}

// G's witnesses.

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Arr [2]S
type R struct{ f Arr }

func k1NamedArrayField() {
	r := R{f: Arr{{n: 1}, {n: 1}}}
	p := &r.f[1]
	p.n += 5
	fmt.Println("k1 field", r.f[1].n)

	q := R{f: Arr{{n: 1}, {n: 1}}}
	f := q.f[1].Inc
	f()
	fmt.Println("k1 method", q.f[1].n)
}

type El struct{ f Arr }
type Sl []El
type Sa []Arr
type E struct{ e Arr }
type O struct{ *E }

func k3UnderElement() {
	r := Sl{{f: Arr{{n: 1}, {n: 1}}}, {f: Arr{{n: 1}, {n: 1}}}}
	p := &r[1].f[1]
	p.n += 5
	fmt.Println("k3 slice-field-array", r[1].f[1].n)

	s := Sa{{{n: 1}, {n: 1}}, {{n: 1}, {n: 1}}}
	q := &s[1][1]
	q.n += 5
	fmt.Println("k3 slice-array", s[1][1].n)

	o := O{&E{e: Arr{{n: 1}, {n: 1}}}}
	t := &o.e[1]
	t.n += 5
	fmt.Println("k3 embedptr-array", o.e[1].n)
}

type Row [2]S
type Grid [2]Row

var gg Grid = Grid{{{n: 1}, {n: 1}}, {{n: 1}, {n: 1}}}

func (r *Grid) bump() {
	p := &r[1][1]
	p.n += 5
}

func k4ArrayOfArrays() {
	p := &gg[1][1]
	p.n += 5
	fmt.Println("k4 pkgvar", gg[1][1].n)

	x := Grid{{{n: 1}, {n: 1}}, {{n: 1}, {n: 1}}}
	x.bump()
	fmt.Println("k4 ptrrecv", x[1][1].n)
}

type A1 [2]S
type A2 [2]A1
type A3 [2]A2
type E3 struct{ e A3 }
type R3 struct{ E3 }

func k7UnderEmbed() {
	var r R3
	r.e[1][1][1].n = 1
	p := &r.e[1][1][1]
	p.n += 5
	fmt.Println("k7 embed-array3", r.e[1][1][1].n)
}

// G's K3 under a local array: a field reached through an element's EMBEDDED POINTER, the array itself unboxed.
type Ep struct{ e S }
type Elp struct{ *Ep }
type Ap [2]Elp

func k3EmbedPtrUnderArrayElement() {
	var r Ap = Ap{Elp{&Ep{e: S{n: 1}}}, Elp{&Ep{e: S{n: 1}}}}
	{
		p := &r[1].e
		p.n += 5
	}
	fmt.Println("k3 array-embedptr", r[1].e.n)
}

// P3's SHOULD-FIX 1: the promoted pointer method on an array element of a slice element, deferred and in a go literal.
func deferGoPromoted() {
	ps := []pouter{{}, {}}
	func() {
		defer ps[0].mids[1].inc()
	}()
	done := make(chan bool)
	go func() {
		defer func() { done <- true }()
		defer ps[1].mids[0].inc()
	}()
	<-done
	fmt.Println("defer go promoted", ps[0].mids[1].n, ps[1].mids[0].n)
}

// P3's SHOULD-FIX 2: a POINTER to an array as the chain's root.
func pointerToArrayRoot() {
	pr := &[2]row{}
	p := &pr[1].cells[2]
	*p = 8
	fmt.Println("pointer to array", pr[1].cells)
}

// P3's F1: a pointer-method VALUE through an element's embedded pointer, the array unboxed (and under a struct local).
func mkAp() Ap { return Ap{Elp{&Ep{}}, Elp{&Ep{}}} }

func (e *Ep) Bump() { e.e.n++ }

type Hp struct{ a Ap }

func methodValueEmbedPtr() {
	r := mkAp()
	f := r[0].Bump
	f()
	var h Hp
	h.a[1] = Elp{&Ep{}}
	g := h.a[1].Bump
	g()
	g()
	fmt.Println("method value embedptr", r[0].e.n, h.a[1].e.n)
}

// P3's SHOULD-FIX of 2026-12-02: a shift in the outer index of the deferred receiver (the element box is read past it).
func shiftIndexDefer(i int) {
	pss := [][]pouter{{{}, {}}, {{}, {}}}
	func() {
		defer pss[i>>1][0].mids[1].inc()
		defer pss[(i>>1)<<0][1].mids[0].inc()
	}()
	fmt.Println("shift index defer", pss[1][0].mids[1].n, pss[1][1].mids[0].n)
}

// P3's NIT of 2026-12-02: a bracket, a comma or a quote inside a string or rune key (the box scan skips the literal).
func stringKeyDefer() {
	mss := map[string][]pouter{"a)b": {{}, {}}, "e]": {{}, {}}, "q\"]": {{}, {}}}
	mr := map[rune][]pouter{')': {{}, {}}}
	func() {
		defer mss["a)b"][1].mids[0].inc()
		defer mss["e]"][0].mids[1].inc()
		defer mss["q\"]"][1].mids[1].inc()
		defer mr[')'][0].mids[0].inc()
	}()
	// Raw-string keys become verbatim strings; one opening with a quote begins with three (`@"""q"`).
	msr := map[string][]pouter{`"q`: {{}, {}}, `a"]"b`: {{}, {}}}
	func() {
		defer msr[`"q`][1].mids[0].inc()
		defer msr[`a"]"b`][0].mids[1].inc()
	}()
	fmt.Println("raw string key defer", msr[`"q`][1].mids[0].n, msr[`a"]"b`][0].mids[1].n)
	fmt.Println("string key defer", mss["a)b"][1].mids[0].n, mss["e]"][0].mids[1].n, mss["q\"]"][1].mids[1].n, mr[')'][0].mids[0].n)
}

// P3's FOUND of 2026-12-02: the method value through a value FIELD of the unboxed array element.
type wrap struct{ in Elp }
type wrap2 struct{ w wrap }

func methodValueFieldHop() {
	r := [2]wrap{{Elp{&Ep{}}}, {Elp{&Ep{}}}}
	f := r[0].in.Bump
	f()
	f()
	var q [2]wrap2
	q[1].w.in = Elp{&Ep{}}
	g := q[1].w.in.Bump
	g()
	fmt.Println("method value field hop", r[0].in.e.n, q[1].w.in.e.n)
}

// Near misses: the whole array of a slice element, and an element of a local array (no slice on the chain).
func nearMisses() {
	s := []outer{{}, {}}
	pm := &s[1].mids
	pm[0].counter.n = 6
	var a [2]row
	pa := &a[1].cells[1]
	*pa = 7
	fmt.Println("near miss", s[1].mids[0].counter.n, a[1].cells)
}

func main() {
	localSlice()
	rows := []row{{}, {}}
	sliceParam(rows)
	fmt.Println("slice param", rows[1].cells)
	h := holder{rows: []row{{}, {}}}
	h.valueRecv(1, 1)
	fmt.Println("value receiver", h.rows[1].cells)
	ptrParam(&h, 0, 2)
	fmt.Println("pointer param", h.rows[0].cells)
	ptrLocal()
	structLocalSliceField()
	sliceOfArrays()
	nestedField()
	promotedMethod()
	packageSlice()
	k1NamedArrayField()
	k3UnderElement()
	k4ArrayOfArrays()
	k7UnderEmbed()
	k3EmbedPtrUnderArrayElement()
	deferGoPromoted()
	pointerToArrayRoot()
	methodValueEmbedPtr()
	shiftIndexDefer(2)
	stringKeyDefer()
	methodValueFieldHop()
	nearMisses()
}
