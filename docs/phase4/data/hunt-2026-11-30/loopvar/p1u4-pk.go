package main

import "fmt"

func appendAny(xs []any, x any) []any { return append(xs, x) }

func appendAll(xs []any, more ...any) []any { return append(xs, more...) }

// The clause variable is boxed into an interface parameter that the callee keeps.
func keepAny[T ~[2]int](start T) []any {
	var kept []any
	for b := start; b[0] < 3; b[0]++ {
		kept = appendAny(kept, b)
	}
	return kept
}

// The same through a variadic interface parameter.
func keepSpread[T ~[2]int](start T) []any {
	var kept []any
	for b := start; b[0] < 3; b[0]++ {
		kept = appendAll(kept, b)
	}
	return kept
}

type holder[T any] struct{ t T }

// The clause variable is an element of a composite literal.
func keepLit[T ~[2]int](start T) []holder[T] {
	var kept []holder[T]
	for b := start; b[0] < 3; b[0]++ {
		h := holder[T]{b}
		kept = append(kept, h)
	}
	return kept
}

// The clause variable is converted to an interface.
func keepConv[T ~[2]int](start T) []any {
	var kept []any
	for b := start; b[0] < 3; b[0]++ {
		kept = append(kept, any(b))
	}
	return kept
}

// A while-style twin: the variable is declared before the loop.
func keepOuter[T ~[2]int](start T) T {
	var prev T
	b := start
	for i := 0; i < 3; i++ {
		b[0]++
		prev = b
	}
	b[1] = 50
	return prev
}

// A nested loop around the hand-over.
func keepNested[T ~[2]int](start T) T {
	var prev T
	for b := start; b[0] < 3; b[0]++ {
		for i := 0; i < 1; i++ {
			prev = b
		}
	}
	return prev
}

func main() {
	x := [2]int{0, 1}
	fmt.Println("keepAny", keepAny(x), x)
	fmt.Println("keepSpread", keepSpread(x), x)
	fmt.Println("keepLit", keepLit(x), x)
	fmt.Println("keepConv", keepConv(x), x)
	fmt.Println("keepOuter", keepOuter(x), x)
	fmt.Println("keepNested", keepNested(x), x)
}
