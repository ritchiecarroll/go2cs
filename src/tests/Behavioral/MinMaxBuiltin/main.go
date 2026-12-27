// Regression test for the Go 1.21 `min` and `max` built-ins.
//
// Go added `min` and `max` as predeclared built-in functions in Go 1.21. They accept one or
// more ordered arguments of the same type and return the smallest / largest. The converter
// emits the calls verbatim (`min(...)` / `max(...)`), so they relied on golib's `builtin`
// static class providing matching generic methods. It previously had none, so any converted
// package using `min`/`max` failed to compile with CS0103 ("the name 'min' does not exist").
// golib now provides generic `min`/`max` constrained to IComparable<T> (covers the numeric
// primitives and @string). crypto/subtle's XORBytes (`min(len(x), len(y))`) was the trigger.
//
// Also: an argument that is a NAMED UNTYPED CONSTANT (`min(n, maxObletBytes)` — runtime
// mgcmark.go with a uintptr sibling; `min(depth, maxProfStackDepth)` — runtime1.go with int32)
// renders as its UntypedInt (BigInteger) static, which the `params ReadOnlySpan<T>` overloads
// reject (CS1503 — params-span element binding does not apply the user-defined implicit
// conversion). The converter casts such an argument to the call's Go-resolved result type:
// `min(n, (uintptr)(limit))`. Literal and typed arguments are unchanged.
//
// And: an argument of a NAMED numeric type is the go2cs-gen wrapper STRUCT, not the underlying
// primitive. golib's two-argument overloads bind `IComparisonOperators<T,T,bool>` (which the
// wrapper declares), but the N-argument `params ReadOnlySpan<T>` overloads bind `IComparable<T>`
// (which it did NOT) — so `min(a-got, got-a, a-got+q, got-a+q)` over crypto/internal/mlkem768's
// `type fieldElement uint16` was CS0315, "no boxing conversion from fieldElement to
// System.IComparable<fieldElement>". The generated wrapper now carries IComparable<T> and its
// CompareTo on the SAME kind-gate as its ordered operators (every numeric kind except complex,
// which Go orders no more than C# does), so a named numeric binds both overload shapes. The three
// named kinds below cover unsigned, floating and signed underlyings.
package main

import "fmt"

const limit = 128 << 10 // untyped
const floor = 16        // untyped

//go:noinline
func clampU(n uintptr) uintptr { return min(n, limit) }

//go:noinline
func clampI(d int32) int32 { return max(d, floor) }

type fieldElement uint16 // the crypto/internal/mlkem768 shape
type ratio float64
type delta int8

// spread is TestDecompressCompress's own call — four arguments of a named UNSIGNED type, so the
// params overload, over wrapper arithmetic that wraps exactly as Go's uint16 does.
//
//go:noinline
func spread(a, b fieldElement) fieldElement {
	return min(a-b, b-a, a-b+3329, b-a+3329)
}

func main() {
	// Two-argument integer min/max (the most common form, e.g. crypto/subtle).
	fmt.Println(min(3, 7)) // 3
	fmt.Println(max(3, 7)) // 7

	// Variadic (three or more arguments).
	fmt.Println(min(5, 2, 9, 1, 4)) // 1
	fmt.Println(max(5, 2, 9, 1, 4)) // 9

	// Single argument is valid in Go.
	fmt.Println(min(42)) // 42

	// Floating-point.
	fmt.Println(min(2.5, 1.5)) // 1.5
	fmt.Println(max(2.5, 1.5)) // 2.5

	// Strings are ordered, so min/max apply lexicographically.
	fmt.Println(min("banana", "apple", "cherry")) // apple
	fmt.Println(max("banana", "apple", "cherry")) // cherry

	// Used with len(), the crypto/subtle pattern.
	x := []byte{1, 2, 3}
	y := []byte{1, 2, 3, 4, 5}
	n := min(len(x), len(y))
	fmt.Println(n) // 3

	// named UNTYPED consts as arguments, typed by the sibling (uintptr and int32)
	fmt.Println(clampU(999999), clampU(7)) // 131072 7
	fmt.Println(clampI(3), clampI(100))    // 16 100
	// both arguments constant, one named-untyped (result type from the typed literal context)
	var big uintptr = 200000
	fmt.Println(min(big, limit, 500)) // 500

	// NAMED numeric types — the generated wrapper struct, not the primitive. Four arguments take
	// the IComparable<T> params overload; two take the IComparisonOperators one. Both must bind.
	a, b, c, d := fieldElement(10), fieldElement(3329), fieldElement(7), fieldElement(500)
	fmt.Println(min(a, b, c, d), max(a, b, c, d)) // 7 3329
	fmt.Println(min(a, c), max(a, c))             // 7 10
	fmt.Println(spread(10, 3))                    // 7

	// named FLOATING underlying
	p, q, r := ratio(2.5), ratio(-1.25), ratio(8)
	fmt.Println(min(p, q, r), max(p, q, r)) // -1.25 8
	fmt.Println(min(p, q), max(p, q))       // -1.25 2.5

	// named SIGNED underlying (negative values order below zero, not by bit pattern)
	i, j, k := delta(-5), delta(3), delta(-100)
	fmt.Println(min(i, j, k), max(i, j, k)) // -100 3
	fmt.Println(min(i, j), max(i, j))       // -5 3

	untypedConstTypes()
	constBeyondType()
}

// An UNTYPED constant argument takes the type of the call, which is its typed sibling's type (all
// constants: the default type). A bare literal left as a C# int widened the inferred T instead:
// `max(u8, 1)` was int32, so %T, interface identity, typed assignment and later overflow all
// diverged. Each line prints the result's type and value.
func untypedConstTypes() {
	var i8 int8 = -100
	var u8 uint8 = 200
	var i16 int16 = -300
	var u16 uint16 = 60000
	var i32 int32 = -70000
	var u32 uint32 = 4000000000
	var i64 int64 = -5000000000
	var u64 uint64 = 18000000000000000000
	var up uintptr = 4096
	var n int = 9
	var un uint = 11
	var f32 float32 = 0.5
	var f64 float64 = 0.25
	var s string = "m"
	fe, rt, dl := fieldElement(10), ratio(2.5), delta(-5)

	fmt.Printf("%T %v | %T %v\n", max(i8, 1), max(i8, 1), min(i8, 1), min(i8, 1))
	fmt.Printf("%T %v | %T %v\n", max(u8, 1), max(u8, 1), min(u8, 1), min(u8, 1))
	fmt.Printf("%T %v | %T %v\n", max(i16, 1), max(i16, 1), min(i16, 1), min(i16, 1))
	fmt.Printf("%T %v | %T %v\n", max(u16, 1), max(u16, 1), min(u16, 1), min(u16, 1))
	fmt.Printf("%T %v | %T %v\n", max(i32, 1), max(i32, 1), min(i32, 1), min(i32, 1))
	fmt.Printf("%T %v | %T %v\n", max(u32, 1), max(u32, 1), min(u32, 1), min(u32, 1))
	fmt.Printf("%T %v | %T %v\n", max(i64, 1), max(i64, 1), min(i64, 1), min(i64, 1))
	fmt.Printf("%T %v | %T %v\n", max(u64, 1), max(u64, 1), min(u64, 1), min(u64, 1))
	fmt.Printf("%T %v | %T %v\n", max(up, 1), max(up, 1), min(up, 1), min(up, 1))
	fmt.Printf("%T %v | %T %v\n", max(n, 1), max(n, 1), min(un, 1), min(un, 1))
	fmt.Printf("%T %v | %T %v\n", max(f32, 1), max(f32, 1), min(f64, 1), min(f64, 1))
	fmt.Printf("%T %v\n", max(f32, 1, 2.5), max(f32, 1, 2.5)) // a mixed float/int constant: float32
	fmt.Printf("%T %v | %T %v\n", min(s, "a"), min(s, "a"), max(s, "z"), max(s, "z"))
	fmt.Printf("%T %v | %T %v | %T %v\n", max(fe, 1), max(fe, 1), min(rt, 1), min(rt, 1), max(dl, 1), max(dl, 1))
	fmt.Printf("%T %v | %T %v | %T %v\n", max(1, 2), max(1, 2), max(1, 2.5), max(1, 2.5), min('a', 'b'), min('a', 'b'))

	// The result's type carries into later arithmetic: uint8 wraps, int32 would not.
	x := max(u8, 1)
	x += 100
	fmt.Printf("%T %v\n", x, x) // uint8 44
}

// A call of constants is itself a constant, whose type one of its operands need not fit: `'z' << 32` is an untyped rune
// beyond int32, and the least of it and 3 is 3. The operand's cast to the call's type cut it to 0, and the call was 0.
func constBeyondType() {
	const bigRune = 'z' << 32
	const big = 1 << 40
	const huge = 1 << 100

	var u8 uint8 = min(big, 200)
	var i16 int16 = max(-big, -5)
	var f32 float32 = min(bigRune, 2.5)
	var f64 float64 = min(huge, 1.5)
	var un uint = min(huge, 7)
	var d delta = min(big, 9)
	var fe fieldElement = min(big, 'a', 500)

	fmt.Println(min(bigRune, 3), max(-bigRune, 3), max(bigRune>>32, 'a'))
	fmt.Println(u8, i16, f32, f64, un, d, fe)
	fmt.Println(min(huge, 5), max(-huge, 5), min(huge, big))
	fmt.Printf("%T %T %T\n", min(bigRune, 3), min(huge, big), min(huge, 2.5))

	x := min(bigRune, 3) + 1
	fmt.Printf("%T %v\n", x, x)
}
