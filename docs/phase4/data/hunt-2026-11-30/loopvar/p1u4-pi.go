package main

import "fmt"

func collect[T any](fs []func() T) []T {
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

// The parameter is bound by the boxed clause variable and written after the loop.
func writtenAfter[T ~[2]int](start T) ([]T, T) {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	start[1] = 99
	return collect(fs), start
}

// A boxed local outside a loop is the parameter's only use.
func boxedLocal[T ~[2]int](start T) T {
	a := start
	f := func() T { return a }
	a[1] += 10
	return f()
}

// The clause variable is captured and never written in the body.
func snapshot[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
	}
	return collect(fs)
}

// A callback writes the caller's array while the loop runs.
func callback[T ~[2]int](start T, mut func()) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
		mut()
	}
	return collect(fs)
}

// The callback runs before the loop binds the parameter.
func callbackFirst[T ~[2]int](start T, mut func()) []T {
	var fs []func() T
	mut()
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
	}
	return collect(fs)
}

// The parameter is read again after a loop that calls out.
func readAfter[T ~[2]int](start T, mut func()) ([]T, T) {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
		mut()
	}
	return collect(fs), start
}

// Two clause variables bound from one parameter; one is boxed.
func twoVars[T ~[2]int](start T) ([]T, T) {
	var fs []func() T
	var last T
	for a, b := start, start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1] += 10
		b[1]++
		last = b
	}
	return collect(fs), last
}

// The clause variable's address is kept and written.
func addressKept[T ~[2]int](start T) []T {
	var ps []*T
	for a := start; a[0] < 3; a[0]++ {
		ps = append(ps, &a)
		a[1] += 10
	}
	var out []T
	for _, p := range ps {
		out = append(out, *p)
	}
	return out
}

// The loop is entered twice from one parameter.
func twice[T ~[2]int](start T) []T {
	var fs []func() T
	for k := 0; k < 2; k++ {
		for a := start; a[0] < 2; a[0]++ {
			fs = append(fs, func() T { return a })
			a[1] += 10
		}
	}
	return collect(fs)
}

// The loop is entered twice and the body writes the parameter.
func twiceWritten[T ~[2]int](start T) ([]T, T) {
	var fs []func() T
	for k := 0; k < 2; k++ {
		for a := start; a[0] < 2; a[0]++ {
			fs = append(fs, func() T { return a })
			a[1] += 10
			start[1]++
		}
	}
	return collect(fs), start
}

type pair [2]int

func main() {
	x := [2]int{0, 1}
	r1, s1 := writtenAfter(x)
	fmt.Println("writtenAfter", r1, s1, x)
	fmt.Println("boxedLocal", boxedLocal(x), x)
	fmt.Println("snapshot", snapshot(x), x)
	y := [2]int{0, 1}
	fmt.Println("callback", callback(y, func() { y[1] += 1000; y[0] = 7 }), y)
	y = [2]int{0, 1}
	fmt.Println("callbackFirst", callbackFirst(y, func() { y[1] += 1000 }), y)
	y = [2]int{0, 1}
	r2, s2 := readAfter(y, func() { y[1] += 1000 })
	fmt.Println("readAfter", r2, s2, y)
	r3, l3 := twoVars(x)
	fmt.Println("twoVars", r3, l3, x)
	fmt.Println("addressKept", addressKept(x), x)
	fmt.Println("twice", twice(x), x)
	r4, s4 := twiceWritten(x)
	fmt.Println("twiceWritten", r4, s4, x)
	p := pair{0, 5}
	fmt.Println("named", snapshot(p), boxedLocal(p), addressKept(p), p)
}
