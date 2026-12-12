// The near-misses of the unwitnessed pointer-method refusal: shapes beside it that the converter lets through,
// converted and run against Go. Among them, upmlib converts a value of an UNWITNESSED pointer-method type parameter
// to a non-empty interface (a return, an argument holding a nil value, a declaration, a composite-literal element and
// an explicit conversion), which goes through the dynamic type at run time.
//
// The refused shape is not here, because it does not convert (GO2CS2013); it is pinned by
// TestUnwitnessedPointerMethodConvertsToInterface in src/go2cs/pointerMethodConstraint_test.go:
//   - a method called or taken as a value through such a parameter (`a.Pos()`) in a function its own package never
//     instantiates with a pointer, as upmlib's callers would need for a `Sum(a, b N) int { return a.Pos() + b.Pos() }`.
//     Instantiating it in upmlib witnesses it, and a call from here then names upmlib's pair or dynamic witness.
// A value of a WITNESSED pointer-method type parameter (one its package instantiates with a pointer) converted to a
// non-empty interface converts through the dynamic type as well; that test pins it beside the unwitnessed ones.
package main

import (
	"fmt"

	"UnwitnessedPointerMethodNearMiss/upmlib"
)

type Node interface{ Pos() int }

type Lit struct{ v int }

func (l *Lit) Pos() int { return l.v }

func (l *Lit) Bump() { l.v++ }

func kind(n Node) string {
	if l, ok := n.(*Lit); ok {
		return fmt.Sprint("lit ", l.v)
	}
	return "other"
}

// Bumper is a named pointer-method constraint. A witnessed type parameter forwards to another generic only under
// the same named constraint: the same shape spelled inline is refused, and so is a narrower named one
// (TestPointerMethodIdiomIsSelectedAndRefusedOnlyWhereStageOneStops).
type Bumper[S any] interface {
	*S
	Node
	Bump()
}

// PosTwice is instantiated in this package with *Lit (the witnessed path). It reaches the value only through
// its methods and never converts it to Node.
func PosTwice[S any, N Bumper[S]](n N) int {
	a := n.Pos()
	n.Bump()
	return a + n.Pos()
}

// Forward passes the value on as the type parameter itself, to a generic under the same named constraint.
func Forward[S any, N Bumper[S]](n N) int {
	return PosTwice[S, N](n)
}

// Describe converts the value to the empty interface.
func Describe[N interface {
	*S
	Node
}, S any](n N) string {
	var a any = n
	_, isLit := a.(*Lit)
	return fmt.Sprint(isLit, " ", n.Pos())
}

// Pointee passes the value where the parameter is the pointer type itself, and reads the pointee.
func Pointee[N interface {
	*S
	Node
}, S any](n N) S {
	return deref[S](n)
}

func deref[S any](p *S) S { return *p }

// Methodless has a pointer core and no methods, and converts to the empty interface.
func Methodless[P *S, S any](p P) any { return p }

func main() {
	// The witnessed path: an in-package pointer instantiation, used through its methods.
	l := &Lit{v: 3}
	fmt.Println("posTwice", PosTwice(l), l.v)
	fmt.Println("forward", Forward(l), l.v)
	fmt.Println("describe", Describe(l))

	// The box type itself, not an interface.
	fmt.Println("pointee", Pointee(l).v, deref(l).v)
	_, isLit := Methodless(l).(*Lit)
	fmt.Println("methodless", isLit)

	// A non-generic *T to an interface.
	var n Node = l
	fmt.Println("nongeneric", kind(l), kind(n), n.Pos())

	// The generic call made from another package: upmlib's functions instantiated here, with this
	// package's pointer type and with upmlib's own.
	m := &Lit{v: 10}
	fmt.Println("lib load", upmlib.Load(m).v, upmlib.Load(&upmlib.Item{ID: 7}).ID)
	_, libIsLit := upmlib.AsAny(m).(*Lit)
	item, libIsItem := upmlib.AsAny(&upmlib.Item{ID: 8}).(*upmlib.Item)
	fmt.Println("lib any", libIsLit, libIsItem, item.ID)

	// upmlib's generics convert the value to its non-empty Positioner, with this package's pointer type (which
	// nothing here converts to Positioner) and with upmlib's own.
	fmt.Println("lib positioner", upmlib.AsPositioner(m).Pos(), upmlib.AsPositioner(&upmlib.Item{ID: 9}).Pos())
	back, backIsLit := upmlib.AsPositioner(m).(*Lit)
	fmt.Println("lib back", backIsLit, back == m)
	fmt.Println("lib nil box", upmlib.AsPositioner((*Lit)(nil)) == nil, upmlib.NilKind[*Lit](), upmlib.NilKind[*upmlib.Item]())
	fmt.Println("lib total", upmlib.Total(m, &Lit{v: 5}), upmlib.Total[*upmlib.Item]())
	ps := upmlib.Pair(&upmlib.Item{ID: 1}, &upmlib.Item{ID: 2})
	fmt.Println("lib pair", len(ps), ps[0].Pos()+ps[1].Pos())
}
