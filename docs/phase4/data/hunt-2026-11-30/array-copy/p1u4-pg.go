package main

import "fmt"

type pair [2]int

type holder[T ~[2]int] struct{ arr T }

func run[T any](fs []func() T) []T {
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

// A plain local bound to the parameter, captured, then written.
func local[T ~[2]int](start T) (T, T) {
	a := start
	f := func() T { return a }
	a[1] += 10
	return f(), start
}

func localVar[T ~[2]int](start T) T {
	var a T = start
	f := func() T { return a }
	a[1] += 10
	return f()
}

func localAssign[T ~[2]int](start T) T {
	var a T
	a = start
	f := func() T { return a }
	a[1] += 10
	return f()
}

func localAddr[T ~[2]int](start T) T {
	a := start
	p := &a
	f := func() T { return a }
	(*p)[1] += 10
	return f()
}

// Two clause variables bound to the same parameter.
func two[T ~[2]int](start T) ([]T, []T) {
	var fa, fb []func() T
	for a, b := start, start; a[0] < 2; a[0]++ {
		fa = append(fa, func() T { return a })
		fb = append(fb, func() T { return b })
		a[1] += 10
		b[1]++
	}
	return run(fa), run(fb)
}

// A range variable over a slice of the type parameter.
func ranged[T ~[2]int](xs []T) []T {
	var fs []func() T
	for _, a := range xs {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	return run(fs)
}

// A clause variable bound to a field of a parameter.
func field[T ~[2]int](h holder[T]) []T {
	var fs []func() T
	for a := h.arr; a[0] < 2; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	return run(fs)
}

// Written before the capture only.
func before[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 2; a[0]++ {
		a[1] += 10
		fs = append(fs, func() T { return a })
	}
	return run(fs)
}

// Replaced whole after the capture.
func replaced[T ~[2]int](start, alt T) []T {
	var fs []func() T
	for i, a := 0, start; i < 2; i++ {
		fs = append(fs, func() T { return a })
		a = alt
		a[0] += i
	}
	return run(fs)
}

// The parameter itself written after the loop.
func paramAfter[T ~[2]int](start T) ([]T, T) {
	var fs []func() T
	for a := start; a[0] < 2; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	start[0] = 99
	return run(fs), start
}

// The parameter captured by a closure beside the loop.
func paramCaptured[T ~[2]int](start T) ([]T, T) {
	g := func() T { return start }
	var fs []func() T
	for a := start; a[0] < 2; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	return run(fs), g()
}

func main() {
	p := pair{0, 1}
	q := [2]int{0, 1}
	fmt.Println(local(p))
	fmt.Println(local(q))
	fmt.Println(localVar(p), localVar(q), localAssign(p), localAssign(q), localAddr(p), localAddr(q))
	fmt.Println(two(p))
	fmt.Println(two(q))
	xs := []pair{{0, 1}, {5, 6}}
	ys := [][2]int{{0, 1}, {5, 6}}
	fmt.Println(ranged(xs), ranged(ys), xs, ys)
	hp := holder[pair]{p}
	hq := holder[[2]int]{q}
	fmt.Println(field(hp), field(hq), hp, hq)
	fmt.Println(before(p), before(q))
	fmt.Println(replaced(p, pair{7, 8}), replaced(q, [2]int{7, 8}))
	fmt.Println(paramAfter(p))
	fmt.Println(paramAfter(q))
	fmt.Println(paramCaptured(p))
	fmt.Println(paramCaptured(q))
	fmt.Println(p, q)
}
