// A defined type over a named pointer type: `type P2 P` with `type P *pair`. In Go P2's underlying type is
// *pair, so P2 is a pointer type exactly like `type P2 *pair`: it is nil-able, reaches the pointee's fields,
// converts to and from *pair and P, and carries no methods.
package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"DefinedNamedPointer/lib"
)

type pair struct {
	A int
	b string
}

type P *pair

// A defined type over the named pointer.
type P2 P

// Depth 2: a defined type over P2.
type P3 P2

// A defined type over an alias of the unnamed pointer: X's underlying type is *pair as well.
type AP = *pair

type X AP

// The cross-package arm: a defined type over another package's named pointer, named through a selector.
type B lib.P

// The interface header, as reflect and the runtime lay it out: a type word and a Data word that holds the pointer.
type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}

func unpackEFace(obj any) *eface {
	return (*eface)(unsafe.Pointer(&obj))
}

func packEFace(rtype, data unsafe.Pointer) (i any) {
	*(*eface)(unsafe.Pointer(&i)) = eface{rtype: rtype, data: data}
	return i
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s: %s\n", name, f())
}

func main() {
	p := pair{A: 3, b: "x"}
	pp := &p

	try("1 P2(nil) in any", func() string {
		var n2 P2
		var v any = n2
		q, ok := v.(P2)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", q == nil)
	})
	try("2 P2 over a live pointer, field write", func() string {
		q := P2(pp)
		q.A = 4
		return fmt.Sprint(q != nil, " ", (*pair)(q) == pp, " ", p.A)
	})
	try("3 conversions between P and P2", func() string {
		var np P = pp
		q := P2(np)
		back := P(q)
		return fmt.Sprint(back == np, " ", (*pair)(back) == pp)
	})
	try("4 P3 (depth 2) over a live pointer", func() string {
		r := P3(P2(pp))
		r.A = 5
		var v any = r
		_, ok := v.(P3)
		return fmt.Sprint(reflect.TypeOf(v), " ", ok, " ", (*pair)(r) == pp, " ", p.A)
	})
	try("5 nil P2 and P3 compare nil", func() string {
		var n2 P2
		var n3 P3
		return fmt.Sprint(n2 == nil, " ", n3 == nil, " ", P(n2) == nil)
	})
	try("6 reflect kind and elem", func() string {
		t := reflect.TypeOf(P2(pp))
		return fmt.Sprint(t.Kind(), " ", t.Elem().Name(), " ", reflect.ValueOf(P2(pp)).Elem().Field(0).Int())
	})
	try("7 nil P to P2 and back", func() string {
		var np P
		q := P2(np)
		back := P(q)
		return fmt.Sprint(q == nil, " ", back == nil, " ", (*pair)(back) == nil, " ", (*pair)(q) == nil)
	})
	try("8 %T through an interface", func() string {
		var n2 P2
		return fmt.Sprintf("%T %T %T %T %T", any(P(pp)), any(P2(pp)), any(P3(P2(pp))), any(n2), any(B(lib.New(1))))
	})
	try("9 depth 2 straight to and from P", func() string {
		var np P = pp
		r := P3(np)
		back := P(r)
		return fmt.Sprint(back == np, " ", (*pair)(r) == pp)
	})
	try("10 cross-package B over lib.P", func() string {
		lp := lib.New(6)
		b := B(lp)
		b.N = 7
		back := lib.P(b)
		var nb B
		var v any = b
		_, ok := v.(B)
		return fmt.Sprint(lp.N, " ", back == lp, " ", ok, " ", nb == nil, " ", lib.P(nb) == nil)
	})
	try("11 P2 through the interface header", func() string {
		var n2 P2
		word := unpackEFace(n2).rtype
		q, ok := packEFace(word, unsafe.Pointer(pp)).(P2)
		q.A = 9
		return fmt.Sprint(ok, " ", (*pair)(q) == pp, " ", p.A, " ", unpackEFace(P2(pp)).data == unsafe.Pointer(pp))
	})
	try("12 X over an alias of *pair", func() string {
		x := X(pp)
		x.A = 10
		back := AP(x)
		var nx X
		return fmt.Sprint(back == pp, " ", p.A, " ", nx == nil, " ", AP(nx) == nil, " ", X(AP(nx)) == nil)
	})
	try("13 nil P and P2 through unsafe.Pointer and uintptr", func() string {
		var np P
		var n2 P2
		return fmt.Sprint(uintptr(unsafe.Pointer(np)), " ", unsafe.Pointer(np) == nil, " ",
			uintptr(unsafe.Pointer(n2)), " ", unsafe.Pointer(n2) == nil, " ", unsafe.Pointer(P2(pp)) == unsafe.Pointer(pp))
	})
	try("14 the box of a P in any", func() string {
		seen := map[any]int{(*pair)(p1(pp)): 1}
		seen[(*pair)(P2(pp))]++
		return fmt.Sprintf("%d %T %T", seen[pp], (*pair)(p1(pp)), (*pair)(p1(nil)))
	})
}

func p1(p P) P { return p }
