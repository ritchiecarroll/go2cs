// `(funcType)(nil)` — a CONVERSION of the untyped nil to a func type — must render its operand
// as the plain typed nil, not as a conversion to the func's FIRST PARAMETER type.
//
// It emitted `(Funcꓸꓸꓸ<Point, nint>)((Point)(default!))` and
// `(Actionꓸꓸꓸ<nint>)((nint)(default!))` — CS0030 both, the nil landing on `Point` / `nint`,
// which are exactly those func types' first parameters.
//
// The cause is not in the conversion renderer: `isTypeConversion` has no `*ast.FuncType` arm, so
// a func-type conversion is never classified as one and takes the regular CALL path instead.
// There the variadic-nil disambiguation arm fires — the arm that casts an untyped nil in a
// VARIADIC slot to the ELEMENT type, so C# cannot bind the params-array form and silently drop
// the argument (database/sql's `exec(t, db, "INSERT|…", nil)`, which answered
// "expected 1 arguments, got 0"). On a CONVERSION that arm is meaningless: there is no params
// expansion to disambiguate, the single operand is the conversion SOURCE, and `default!` already
// binds unambiguously to the one delegate target.
//
// The predicate is variadic AND exactly one declared parameter (`i == params.Len()-1` with i=0),
// which is why the sibling spellings below were unaffected — so this file pins the discriminator
// rather than just the symptom.
//
// The variadic CALLS at the end are the controls that must NOT change: they are the shape the arm
// exists for, and `len(args)` is a real behavioral read — if the cast were lost, C# would bind the
// normal form, pass a null array, and print 0.
//
// The D arms reach the same conversion by the routes the variadic predicate does not cover. A
// type-parameter parameter takes the inferred-generic nil arm, which cast the operand to the
// parameter: `(Func<T, T>)((T)(default))`, CS0030. And the UNPARENTHESIZED spelling, which gofmt
// rewrites but the compiler accepts, rendered the type bare in front of the argument list,
// `Func<nint, nint>(default)`, an invocation of a type, CS1955; a real func and a func literal
// through that spelling failed the same way. Each arm prints a read Go answers, at a local, a
// field and a return.
package main

import "fmt"

type Point struct{ X, Y int }

func main() {
	// ---- The failing predicate: variadic, exactly ONE declared parameter ----

	a := (func(...int))(nil)
	fmt.Println("A1 variadic-1-param Action nil:", a == nil)

	b := (func(...Point) int)(nil)
	fmt.Println("A2 variadic-1-param Func nil:", b == nil)

	c := (func(...string) (int, bool))(nil)
	fmt.Println("A3 variadic-1-param multi-result nil:", c == nil)

	// ---- Sibling spellings that already compiled: controls ----

	// Variadic but TWO declared parameters, so i == params.Len()-1 was false at i=0.
	d := (func(Point, ...Point) int)(nil)
	fmt.Println("B1 variadic-2-param nil:", d == nil)

	// Non-variadic, one parameter.
	e := (func(Point) int)(nil)
	fmt.Println("B2 non-variadic nil:", e == nil)

	f := (func(int) bool)(nil)
	fmt.Println("B3 non-variadic bool nil:", f == nil)

	// No parameters at all.
	g := (func())(nil)
	fmt.Println("B4 no-param nil:", g == nil)

	// A non-nil func through the same conversion spelling still calls.
	h := (func(...int) int)(sum)
	fmt.Println("B5 conversion of a real func:", h(1, 2, 3))

	// ---- Controls for the arm being guarded: real variadic CALLS with nil arguments ----

	// The database/sql shape the arm exists for. A lost element cast binds C#'s normal form
	// and passes a null array, so these counts would read 0.
	fmt.Println("C1 one nil arg:", countArgs("x", nil))
	fmt.Println("C2 nil among others:", countArgs("x", 1, nil, "y"))
	fmt.Println("C3 no variadic args:", countArgs("x"))
	fmt.Println("C4 spread:", countArgs("x", []any{1, nil, 3}...))
	fmt.Println("C5 typed nil slice arg:", countPtrs(nil, nil))
	fmt.Println("C6 sum:", sum(4, 5, 6))

	// ---- D: the same conversion reached by the routes the A arms do not take ----

	// The UNPARENTHESIZED spelling is the same Go expression. The type rendered bare in front of
	// an argument list reads as an invocation of the type, CS1955.
	d1 := func(int) int(nil)
	fmt.Println("D1 unparenthesized local nil:", d1 == nil)

	var hold holder
	hold.f = func(int) int(nil)
	fmt.Println("D2 unparenthesized field nil:", hold.f == nil)
	fmt.Println("D3 unparenthesized return nil:", unparenthesizedNil() == nil)

	held := holder{f: (func(int) int)(nil)}
	fmt.Println("D4 parenthesized field nil:", held.f == nil)
	fmt.Println("D5 parenthesized return nil:", parenthesizedNil() == nil)

	// A real func through the unparenthesized spelling still calls.
	d6 := func(int) int(double)
	fmt.Println("D6 unparenthesized real func:", d6(21))

	d7 := func(int) int(func(x int) int { return x + 1 })
	fmt.Println("D7 unparenthesized func literal:", d7(41))

	// Inside a generic body the target's parameter is a TYPE PARAMETER, and the arm that casts an
	// untyped nil bound to a type-parameter parameter cast this operand to it: `(Func<T, T>)((T)(default))`.
	fmt.Println("D8 generic local nil:", genericNil[int]() == nil, genericNil[string]() == nil)
	fmt.Println("D9 generic field nil:", genericField[int]().f == nil)

	// The typed nil keeps its type in an interface.
	var boxed any = func(int) int(nil)
	fmt.Println("D10 typed nil in an interface:", boxed == nil, boxed.(func(int) int) == nil)

	conversionsCalled()
}

type holder struct{ f func(int) int }

type genericHolder[T any] struct{ f func(T) T }

func unparenthesizedNil() func(int) int { return func(int) int(nil) }

func parenthesizedNil() func(int) int { return (func(int) int)(nil) }

func genericNil[T any]() func(T) T {
	f := (func(T) T)(nil)
	return f
}

func genericField[T any]() genericHolder[T] {
	return genericHolder[T]{f: func(T) T(nil)}
}

func double(x int) int { return 2 * x }

func sum(xs ...int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

func countArgs(s string, args ...any) int { return len(args) }

func countPtrs(args ...*Point) int { return len(args) }

// A conversion CALLED where it stands: `(func(int) int)(double)(3)`. The C# cast binds looser than the second argument
// list, so it cast what `(double)(3)` returned (CS0246), and a nil one had nothing to invoke (CS0149).
func conversionsCalled() {
	fmt.Println("E1 called where converted:", (func(int) int)(double)(3), func(int) int(double)(4))
	fmt.Println("E2 variadic:", (func(...int) int)(sum)(1, 2, 3), func(...int) int(sum)([]int{4, 5}...))
	fmt.Println((func(int) (string, error))(described)(5))

	text, err := (func(int) (string, error))(described)(6)
	fmt.Println("E3 two results:", text, err)
	fmt.Println("E4 its result called:", (func(func(int) int) func(int) int)(same)(double)(8))

	done := make(chan string)
	go (func(chan string))(finish)(done)
	fmt.Println("E5 go:", <-done)

	defer func() { fmt.Println("E7 nil, called:", recover()) }()
	defer (func(string))(report)("E6 deferred")
	(func())(nil)()
}

func described(n int) (string, error) { return fmt.Sprint("n=", n), nil }

func same(f func(int) int) func(int) int { return f }

func finish(done chan string) { done <- "finished" }

func report(what string) { fmt.Println(what) }
