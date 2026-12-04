// A func value reaching a DEFINED func type, on every path the converter emits a delegate copy for: a conversion,
// an argument, an assignment, a var declaration, a return, a tuple assignment, a composite literal element, and the
// callee of a defer and of a go statement. Each path sees a nil value and a non-nil one, and the conversion also sees
// a package function, a method value, a method expression, a closure and a parameter, and is used as an operand.
//
// Go's conversion never panics: a nil func value stays nil and compares equal to nil after it, and a non-nil one is
// the same function, sharing a closure's state rather than copying it. Calling the nil value is what panics, with the
// runtime's nil-dereference error, which the last lines recover and print.
//
// The shapes are the TypeScript binder's `Visitor(b.bindFunc)` (a method value converted per AST node) and net/http's
// `HandlerFunc(handler)` (a parameter that can be nil at run time).
package main

import "fmt"

// Mapper is a defined func type with a method, the shape of net/http's HandlerFunc.
type Mapper func(int) int

func (m Mapper) Apply(x int) int { return m(x) }

// BinderOp is a defined func type a method EXPRESSION converts to.
type BinderOp func(*binder, int) int

// Cleanup is the defined func type of a deferred call and of a goroutine's callee.
type Cleanup func(string)

type binder struct{ seen int }

func (b *binder) visit(x int) int {
	b.seen++
	return x * 10
}

func double(x int) int { return x * 2 }

// wrap converts a PARAMETER, which can be nil at run time, to the defined type.
func wrap(f func(int) int) Mapper { return Mapper(f) }

// apply takes the defined type, so an argument of the unnamed signature converts at the call.
func apply(m Mapper, x int) int {
	if m == nil {
		return -1
	}

	return m(x)
}

// unwrap returns a value of the defined type where the unnamed signature is declared.
func unwrap(m Mapper) func(int) int { return m }

// pair returns the unnamed signature in a tuple, which a tuple assignment lands in a variable of the defined type.
func pair(f func(int) int) (func(int) int, bool) { return f, f != nil }

// callNil calls m and reports the panic it raises, if any.
func callNil(m Mapper) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()

	m(1)

	return "no panic"
}

func deferred(c Cleanup) {
	defer c("deferred")
	fmt.Println("defer: body runs first")
}

func main() {
	var nilFn func(int) int
	var fv func(int) int = double

	// The conversion, T(x).
	m1 := Mapper(nilFn)
	fmt.Println("conversion of nil is nil:", m1 == nil)
	fmt.Println("conversion of a nil parameter is nil:", wrap(nil) == nil)

	m2 := Mapper(double)
	fmt.Println("conversion of a package func:", m2(21), m2.Apply(4))

	m3 := wrap(fv)
	fmt.Println("conversion of a parameter:", m3(5), m3.Apply(6))

	b := &binder{}
	m4 := Mapper(b.visit)
	fmt.Println("conversion of a method value:", m4(3), m4.Apply(4), b.seen)

	op := BinderOp((*binder).visit)
	fmt.Println("conversion of a method expression:", op(b, 5), b.seen)

	n := 0
	inc := func(x int) int {
		n += x
		return n
	}
	m5 := Mapper(inc)
	m5(2)
	inc(3)
	m5(4)
	fmt.Println("conversion of a closure shares its state:", n)

	// The conversion as an OPERAND, where its C# form needs its own parentheses: called at once, a method called on it,
	// and compared with nil.
	fmt.Println("conversion as an operand:", Mapper(fv)(13), Mapper(fv).Apply(14), Mapper(nilFn) == nil, Mapper(fv) != nil)

	// An argument of the unnamed signature to a parameter of the defined type.
	fmt.Println("argument:", apply(fv, 7), apply(nilFn, 7))

	// An assignment and a var declaration, each way round.
	var back func(int) int = m3
	fmt.Println("assignment to the unnamed signature:", back(8), back != nil)

	var mz Mapper = nilFn
	fmt.Println("var declaration of nil:", mz == nil)

	mz = fv
	fmt.Println("assignment of a value:", mz(9))

	// A return.
	u := unwrap(m2)
	fmt.Println("return:", u(10), unwrap(nil) == nil)

	// A tuple assignment.
	var t Mapper
	var ok bool
	t, ok = pair(double)
	fmt.Println("tuple assignment:", t(11), ok)
	t, ok = pair(nil)
	fmt.Println("tuple assignment of nil:", t == nil, ok)

	// A composite literal's elements.
	ms := []Mapper{fv, nilFn}
	fmt.Println("composite literal:", ms[0](12), ms[1] == nil)

	// The callee of a defer and of a go statement.
	deferred(func(s string) { fmt.Println("defer: callee runs", s) })

	done := make(chan bool)
	var g Cleanup = func(s string) {
		fmt.Println("go: callee runs", s)
		done <- true
	}
	go g("in a goroutine")
	<-done

	// Calling a nil value of the defined type panics, as Go does.
	fmt.Println("call of a converted nil:", callNil(m1))
	fmt.Println("call of a converted nil parameter:", callNil(wrap(nil)))
}
