package main

import "fmt"

// An untyped complex constant takes Go's default type, complex128, wherever it meets an interface slot: a call
// argument (fmt), a var of interface type, a slice element, a map value, a return, a channel send. The converter keeps
// a named untyped complex constant as golib's UntypedComplex wrapper, so each slot must box a complex128, not the
// wrapper. A typed complex constant, a complex variable, real() and imag() are the near misses.

const d = 2 + 3i

const e = 1i

const half = d / 2

const typed complex64 = 1 + 1i

func boxed() any { return e }

func main() {
	fmt.Println(d, e, half)
	fmt.Printf("%T %v %T %v\n", d, d, half, half)
	fmt.Println(fmt.Sprint(d), fmt.Sprintf("%v|%.1f", d+1, d))

	var x any = d
	fmt.Printf("var: %T %v\n", x, x)

	xs := []any{d, e}
	fmt.Printf("slice: %T %v\n", xs[0], xs)

	m := map[string]any{"d": d}
	fmt.Printf("map: %T %v\n", m["d"], m["d"])

	r := boxed()
	fmt.Printf("return: %T %v\n", r, r)

	ch := make(chan any, 1)
	ch <- d
	fmt.Printf("chan: %T %v\n", <-ch, x == any(complex128(d)))

	// Near misses.
	c := d
	fmt.Printf("near: %T %v %T %v %v %v\n", c, c, typed, typed, real(d), imag(d))
}
