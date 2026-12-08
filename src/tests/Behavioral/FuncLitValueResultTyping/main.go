// FuncLitValueResultTyping guards the stated result tuple on a multi-result func literal that is
// used as a VALUE when every fully typed return arm infers a C# element type other than the Go
// result's. Two module shapes:
//
//   - backoff: `f := func() (int, error) { if n > 0 { return 42, nil }; return 1, errors.New("e") }`
//     handed to `Retry[T any](o Op[T])`. The nil arm has no natural type and the other arm's `1` is
//     C# `int`, so the lambda inferred `Func<(int, error)>` where Go says `(nint, error)`: CS0407
//     at `new Op<nint>(f)`.
//   - go-sqlmock: `scan := func() ([]byte, error) { var raw Raw; return raw, fill(&raw) }` passed to
//     `use(func() ([]byte, error))`. The only arm is fully typed as `(Raw, error)`: CS1503.
//
// An untyped literal at a NAMED result element (`return 3, errE` against `(Kind, error)`) is the same
// defect: the literal emits as its basic C# type.
//
// A literal only ever CALLED becomes a local function with an explicit result type and is
// unaffected; an arm set that holds one exactly typed arm keeps inferred typing (C# picks the wider
// declared type). Each case is invoked through the value use and its result printed.
package main

import (
	"errors"
	"fmt"
	"math"
)

type Op[T any] func() (T, error)

func Retry[T any](o Op[T]) (T, error) {
	return o()
}

type Raw []byte

type Kind int

type Flag bool

type Label string

func fill(r *Raw) error {
	*r = Raw("ok")
	return nil
}

func use(f func() ([]byte, error)) {
	b, err := f()
	fmt.Println("use:", string(b), err)
}

func takeInt(f func() (int, error)) {
	n, err := f()
	fmt.Println("takeInt:", n, err)
}

func takeNamed(k func() (Kind, error), f func() (Flag, error), l func() (Label, error)) {
	kv, _ := k()
	fv, _ := f()
	lv, err := l()
	fmt.Println("takeNamed:", kv, fv, lv, err)
}

func takeConsts(i func() (int, error), n func() (int, error), q func() (int8, error), x func() (float64, error), k func() (Kind, error)) {
	iv, _ := i()
	nv, _ := n()
	qv, _ := q()
	xv, _ := x()
	kv, err := k()
	fmt.Println("takeConsts:", iv, nv, qv, xv, kv, err)
}

func takeNamedConsts(l func() (Label, error), f func() (Flag, error)) {
	lv, _ := l()
	fv, err := f()
	fmt.Println("takeNamedConsts:", lv, fv, err)
}

func takeExprs(i func() (int, error), k func() (Kind, error), x func() (float64, error), t func() (Kind, error)) {
	iv, _ := i()
	kv, _ := k()
	xv, _ := x()
	tv, err := t()
	fmt.Println("takeExprs:", iv, kv, xv, tv, err)
}

func takePair(f func() (int, int)) {
	fmt.Println(f())
}

func takeChan(f func() (<-chan int, error)) {
	c, err := f()
	fmt.Println("takeChan:", <-c, err)
}

var errE = errors.New("e")

// backoffShape: a nil arm plus a fully typed arm whose `1` sits at a Go int position, passed
// through a generic named func type.
func backoffShape(n int) {
	f := func() (int, error) {
		if n > 0 {
			return 42, nil
		}
		return 1, errors.New("e")
	}
	fmt.Println(Retry(f))
}

// literalOnlyArm: the single arm is a literal at a Go int position, passed to a plain func parameter.
func literalOnlyArm() {
	g := func() (int, error) {
		return 7, errE
	}
	takeInt(g)
}

// sqlmockShape: the single arm returns a named slice where Go declares []byte.
func sqlmockShape() {
	scan := func() ([]byte, error) {
		var raw Raw
		return raw, fill(&raw)
	}
	use(scan)
}

// namedLiteralArms: an untyped literal at a NAMED result element emits as its basic C# type.
func namedLiteralArms() {
	k := func() (Kind, error) {
		return 3, errE
	}
	f := func() (Flag, error) {
		return true, errE
	}
	l := func() (Label, error) {
		return "x", errE
	}
	takeNamed(k, f, l)
}

// chanDirectionControl: a bidirectional channel returned as a receive-only one; C# carries no
// direction, so the arm already infers the declared tuple.
func chanDirectionControl() {
	ch := func() (<-chan int, error) {
		c := make(chan int, 1)
		c <- 4
		return c, errE
	}
	takeChan(ch)
}

const untypedC = 5

const untypedF = 2.5

const untypedS = "s"

const untypedT = true

const typedK Kind = 3

// untypedConstArms: an untyped numeric named constant emits as golib's UntypedInt or UntypedFloat,
// so the arm's natural element is neither nint nor the declared named type. Local, negated,
// package-qualified and float constants, and one at a named Kind element.
func untypedConstArms() {
	i := func() (int, error) {
		return untypedC, errE
	}
	n := func() (int, error) {
		return -untypedC, errE
	}
	q := func() (int8, error) {
		return math.MaxInt8, errE
	}
	x := func() (float64, error) {
		return untypedF, errE
	}
	k := func() (Kind, error) {
		return untypedC, errE
	}
	takeConsts(i, n, q, x, k)
}

// untypedNamedConstArms: an untyped string or bool constant emits as @string or bool, which is not
// the NAMED result element, the same as a literal there.
func untypedNamedConstArms() {
	l := func() (Label, error) {
		return untypedS, errE
	}
	f := func() (Flag, error) {
		return untypedT, errE
	}
	takeNamedConsts(l, f)
}

// literalExprArms: a constant expression built only from literals emits as written, so its natural
// C# type is the literals' (int), not nint or the named Kind. The float expression's natural double
// already matches float64; it is a control that must keep compiling either way. A TYPED named
// constant in the expression (`typedK * 2`) makes it typed, so that arm stays exact and inferred.
func literalExprArms() {
	i := func() (int, error) {
		return 1 << 3, errE
	}
	k := func() (Kind, error) {
		return 2 * 3, errE
	}
	x := func() (float64, error) {
		return 1.5 * 2, errE
	}
	t := func() (Kind, error) {
		return typedK * 2, errE
	}
	takeExprs(i, k, x, t)
}

// pairShape: the single arm pairs a Go int variable with a literal at a Go int position, so it is
// not exact and the (int, int) tuple is stated.
func pairShape() {
	p := func() (int, int) {
		x := 3
		return x, 4
	}
	takePair(p)
}

// invokedControl: the backoff body, only ever called; it stays a local function.
func invokedControl(n int) {
	h := func() (int, error) {
		if n > 0 {
			return 42, nil
		}
		return 1, errors.New("e")
	}
	v, err := h()
	fmt.Println("invoked:", v, err)
}

// exactArmControl: every fully typed arm is exactly (int, error), so C# infers the declared
// tuple and the emission keeps inferred typing.
func exactArmControl(n int) {
	k := func() (int, error) {
		if n > 0 {
			return n, nil
		}
		return n - 1, errE
	}
	takeInt(k)
}

// assignedControl: target-typed by the declared func variable; the stated tuple is redundant.
func assignedControl() {
	var a func() (int, error)
	a = func() (int, error) {
		return 5, errE
	}
	takeInt(a)
}

// returnedControl: a literal returned as a func value is typed by the enclosing result.
func returnedControl() func() ([]byte, error) {
	return func() ([]byte, error) {
		var raw Raw
		return raw, fill(&raw)
	}
}

func main() {
	backoffShape(1)
	backoffShape(0)
	literalOnlyArm()
	sqlmockShape()
	namedLiteralArms()
	chanDirectionControl()
	untypedConstArms()
	untypedNamedConstArms()
	literalExprArms()
	pairShape()
	invokedControl(1)
	invokedControl(0)
	exactArmControl(3)
	exactArmControl(0)
	assignedControl()
	use(returnedControl())
}
