package main

import "fmt"

func run[T any](fs []func() T) []T {
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

func bump(p *int) { *p += 10 }

func incdec[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1]++
	}
	return run(fs)
}

func viaCopy[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		copy(a[1:], []int{a[1] + 10})
	}
	return run(fs)
}

func viaPtr[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		bump(&a[1])
	}
	return run(fs)
}

func nested[T ~[2][2]int](start T) []T {
	var fs []func() T
	for a := start; a[0][0] < 3; a[0][0]++ {
		fs = append(fs, func() T { return a })
		a[1][1] += 10
	}
	return run(fs)
}

func inClosure[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		func() { a[1] += 10 }()
	}
	return run(fs)
}

func tupleAssign[T ~[3]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		a[1], a[2] = a[2]+1, a[1]+1
	}
	return run(fs)
}

func rangeAssign[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
		for a[1] = range a[0] + 2 {
		}
	}
	return run(fs)
}

func postOnly[T ~[2]int](start T) []T {
	var fs []func() T
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() T { return a })
	}
	return run(fs)
}

type box[T any] struct {
	t T
	n int
}

func boxed[T ~[2]int](start T) []T {
	var fs []func() T
	for b := (box[T]{t: start}); b.n < 3; b.n++ {
		fs = append(fs, func() T { return b.t })
		b.t[1] += 10
	}
	return run(fs)
}

func concrete(start [2]int) [][2]int {
	var fs []func() [2]int
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() [2]int { return a })
		a[1] += 10
	}
	return run(fs)
}

func concretePtr(start [2]int) [][2]int {
	var fs []func() [2]int
	for a := start; a[0] < 3; a[0]++ {
		fs = append(fs, func() [2]int { return a })
		bump(&a[1])
	}
	return run(fs)
}

func main() {
	fmt.Println("incdec:", incdec([2]int{0, 5}))
	fmt.Println("copy:", viaCopy([2]int{0, 5}))
	fmt.Println("ptr:", viaPtr([2]int{0, 5}))
	fmt.Println("nested:", nested([2][2]int{{0, 0}, {0, 5}}))
	fmt.Println("closure:", inClosure([2]int{0, 5}))
	fmt.Println("tuple:", tupleAssign([3]int{0, 5, 7}))
	fmt.Println("range:", rangeAssign([2]int{0, 5}))
	fmt.Println("post only:", postOnly([2]int{0, 5}))
	fmt.Println("boxed:", boxed([2]int{0, 5}))
	fmt.Println("concrete:", concrete([2]int{0, 5}))
	fmt.Println("concrete ptr:", concretePtr([2]int{0, 5}))
}
