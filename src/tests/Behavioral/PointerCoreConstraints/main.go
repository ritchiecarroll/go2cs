package main

import "fmt"

type thing struct {
	n int
	s string
}

// clone mirrors go/types predicates.go clone: flat copy of *p, address of the copy.
func clone[P *T, T any](p P) P {
	c := *p
	return &c
}

// getThrough reads through the pointer-core parameter.
func getThrough[P *T, T any](p P) T {
	return *p
}

// setThrough writes through the pointer-core parameter.
func setThrough[P *T, T any](p P, v T) {
	*p = v
}

// cloneRev swaps the type-parameter order: the erased parameter follows its element.
func cloneRev[T any, P *T](p P) P {
	c := *p
	return &c
}

// pick returns a pointer-core parameter WHOLE (no deref/address involved).
func pick[P *T, T any](a, b P, useA bool) P {
	if useA {
		return a
	}
	return b
}

// cloneChain passes a pointer-core value onward to another erased callee and recurses.
func cloneChain[P *T, T any](p P, depth int) P {
	if depth > 0 {
		return cloneChain(clone(p), depth-1)
	}
	c := *p
	return &c
}

// aliasWrite copies the pointer-core parameter into a local (a Go pointer copy) and writes
// through the copy.
func aliasWrite[P *T, T any](p P, v T) {
	q := p
	*q = v
}

// orZero nil-compares the pointer-core parameter; nil is a legal argument.
func orZero[P *T, T any](p P) T {
	if p == nil {
		var z T
		return z
	}
	return *p
}

// PtrOf is a named constraint interface whose type set is the single pointer term.
type PtrOf[T any] interface{ *T }

// cloneNamed spells the constraint through the named interface directly.
func cloneNamed[P PtrOf[T], T any](p P) P {
	c := *p
	return &c
}

// cloneEmbedded spells the identical type set with the named interface EMBEDDED.
func cloneEmbedded[P interface{ PtrOf[T] }, T any](p P) P {
	c := *p
	return &c
}

// An erased pointer-core parameter handed to an interface holds the POINTER, as in Go: its dynamic type is *ev, it
// is the same pointer, and a nil one is a typed nil. It crossed as the struct VALUE (`%T` main.ev, `{1}`), and a nil
// one panicked. (A P constrained with methods too, `interface{ *T; fmt.Stringer }`, is refused: GO2CS2005.)
type ev struct{ n int }

func (p *ev) String() string { return fmt.Sprint("ev", p.n) }

func typeOf(x any) string { return fmt.Sprintf("%T", x) }

func same(x, y any) bool { return x == y }

func anyType[T any, P interface{ *T }](p P) string      { return typeOf(p) }
func anyTypeBare[P *T, T any](p P) string               { return typeOf(p) }
func anySame[T any, P interface{ *T }](p P, w any) bool { return same(p, w) }
func viaVariadic[T any, P interface{ *T }](p P) string  { return fmt.Sprint(p) }
func viaReturn[T any, P interface{ *T }](p P) any       { return p }
func viaAssign[T any, P interface{ *T }](p P) string    { var x any = p; return typeOf(x) }
func viaAssign2[T any, P interface{ *T }](p P) string   { var x any; x = p; return typeOf(x) }
func viaConv[T any, P interface{ *T }](p P) string      { return typeOf(any(p)) }
func viaCmp[T any, P interface{ *T }](p P, w any) bool  { return p == w }
func viaElt[T any, P interface{ *T }](p P) string       { return typeOf([]any{p}[0]) }
func viaField[T any, P interface{ *T }](p P) string     { return typeOf(struct{ v any }{p}.v) }
func viaMapVal[T any, P interface{ *T }](p P) string    { return typeOf(map[int]any{1: p}[1]) }
func viaKey[T any, P interface{ *T }](p P) int          { return map[any]int{p: 1}[p] }
func viaSend[T any, P interface{ *T }](p P) string {
	c := make(chan any, 1)
	c <- p
	return typeOf(<-c)
}
func viaDeref[T any, P interface{ *T }](p P) string { _ = *p; return typeOf(p) }
func idP[T any, P interface{ *T }](p P) P           { return p }
func viaLocalCopy[T any, P interface{ *T }](p P) string { q := p; return typeOf(q) + " " + typeOf(idP(q)) }

// A plain pointer parameter converted, `any(p)`, rendered its value alias under the pointer's mark (CS0411).
func viaConvT(p *ev) string { return typeOf(any(p)) }

// A type-parameter slot is not an interface: P is the pointer itself there, passed as its box with no typed-nil mark.
func byValU[U any](u U) U                           { return u }
func tpAssign[T any, P interface{ *T }](p P) P      { q := p; var z P; z = q; return z }
func tpAssignParam[T any, P interface{ *T }](p P) P { var z P; z = p; return z }
func tpAppend[T any, P interface{ *T }](p P) []P {
	q := p
	var rp []P
	rp = append(rp, p, q)
	return rp
}
func tpByVal[T any, P interface{ *T }](p P) P        { q := p; return byValU(q) }
func tpByValParam[T any, P interface{ *T }](p P) P   { return byValU(p) }
func anyAppend[T any, P interface{ *T }](p P) string { return typeOf(append([]any{}, p)[0]) }

func main() {
	t1 := thing{n: 1, s: "one"}
	p1 := clone(&t1)
	t1.n = 42 // mutate the original AFTER the clone: the copy must be independent
	fmt.Println(p1.n, p1.s, t1.n)

	n := 7
	pn := clone(&n)
	n = 100
	fmt.Println(*pn, n)

	g := getThrough(&t1)
	fmt.Println(g.n, g.s)

	setThrough(&n, 55)
	fmt.Println(n)

	pr := cloneRev(&t1)
	pr.n = 9
	fmt.Println(pr.n, t1.n)

	// return-whole through P (both branches)
	pa := pick(&t1, p1, true)
	fmt.Println(pa == &t1, pick(&t1, p1, false) == p1)

	// pass-onward + recursion through erased callees
	pc := cloneChain(&n, 3)
	n = 1000
	fmt.Println(*pc, n)

	// pointer copy of P into a local, write through the copy
	aliasWrite(&n, 77)
	fmt.Println(n)

	// nil comparison with a nil argument (explicit instantiation: nil cannot infer P/T)
	fmt.Println(orZero[*int, int](nil), orZero(&n))

	// explicit full and partial instantiation lists at call position
	setThrough[*int, int](&n, 8)
	fmt.Println(n)
	pf := clone[*thing](&t1)
	fmt.Println(pf.s)

	// explicit instantiation as a function VALUE
	fv := clone[*thing, thing]
	pv := fv(&t1)
	t1.s = "changed"
	fmt.Println(pv.s, t1.s)

	// named constraint interface: direct and embedded spellings of the same type set
	pn1 := cloneNamed(&t1)
	pn2 := cloneEmbedded(&t1)
	fmt.Println(pn1.s, pn2.s)

	erasedValues()
	erasedTypeArgs()
	erasedLiterals()
	erasedLocals()
	foldLocals()
	foldRecv()

	// an erased pointer-core parameter into an interface
	v := &ev{n: 1}
	fmt.Println("erased into interface", anyType(v), anyTypeBare(v), anySame(v, any(v)), viaVariadic(v))
	fmt.Println("erased return and assign", typeOf(viaReturn(v)), viaAssign(v), viaAssign2(v), viaConv(v))
	fmt.Println("erased compare and element", viaCmp(v, any(v)), viaElt(v), viaField(v), viaMapVal(v), viaKey(v))
	fmt.Println("erased channel, deref and local", viaSend(v), viaDeref(v), viaLocalCopy(v), viaConvT(v))
	fmt.Println("erased nil into interface", anyType[ev](nil), anyTypeBare[*ev](nil), typeOf(viaReturn[ev](nil)))
	fmt.Println("erased nil compared", viaCmp[ev](nil, nil))

	// an erased pointer-core value into a type-parameter slot, and append into []any
	ap := tpAppend(v)
	fmt.Println("erased into a type-parameter slot", tpAssign(v) == v, tpAssignParam(v) == v, ap[0] == v, ap[1] == v)
	fmt.Println("erased into a type-parameter argument", tpByVal(v) == v, tpByValParam(v) == v, anyAppend(v))
	var nv *ev
	np := tpAppend(nv)
	fmt.Println("erased nil, type-param slot", tpAssign(nv) == nil, tpAssignParam(nv) == nil, np[0] == nil, np[1] == nil)
	fmt.Println("erased nil into a type-parameter argument", tpByVal(nv) == nil, tpByValParam(nv) == nil, anyAppend(nv))
	fmt.Println("erased nil through a type-parameter slot", typeOf(tpByVal(nv)), typeOf(tpAssign(nv)), any(np[0]) == nil)
}
