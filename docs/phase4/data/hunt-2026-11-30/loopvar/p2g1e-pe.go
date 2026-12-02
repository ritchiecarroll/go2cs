package main

import "fmt"

type cell struct{ i, n int }

func addTen(p *int) { *p += 10 }

func run[T any](fs []func() T) []T {
	var out []T
	for _, f := range fs {
		out = append(out, f())
	}
	return out
}

// An element's field of a type-parameter array clause variable, written directly and through its address.
func elemField[T ~[2]cell](start T) []T {
	var fs []func() T
	for a := start; a[0].i < 3; a[0].i++ {
		fs = append(fs, func() T { return a })
		a[1].n += 10
	}
	return run(fs)
}

func elemFieldAddr[T ~[2]cell](start T) []T {
	var fs []func() T
	for a := start; a[0].i < 3; a[0].i++ {
		fs = append(fs, func() T { return a })
		addTen(&a[1].n)
	}
	return run(fs)
}

// A struct clause variable: captured first, then written through a field address; a field array sliced; a
// pointer-method call on a field.
type tally struct{ n int }

func (t *tally) add() { t.n += 10 }

type rec struct {
	i   int
	n   int
	arr [2]int
	t   tally
}

func capturedFirst() []rec {
	var fs []func() rec
	for c := (rec{}); c.i < 3; c.i++ {
		fs = append(fs, func() rec { return c })
		addTen(&c.n)
	}
	return run(fs)
}

func fieldSlice() []rec {
	var fs []func() rec
	for c := (rec{}); c.i < 3; c.i++ {
		fs = append(fs, func() rec { return c })
		copy(c.arr[1:], []int{c.arr[1] + 10})
	}
	return run(fs)
}

func fieldMethod() []rec {
	var fs []func() rec
	for c := (rec{}); c.i < 3; c.i++ {
		fs = append(fs, func() rec { return c })
		c.t.add()
	}
	return run(fs)
}

// A read through the address only: the copy back is harmless.
func readOnly() []rec {
	var fs []func() rec
	sum := 0
	for c := (rec{n: 1}); c.i < 3; c.i++ {
		fs = append(fs, func() rec { return c })
		p := &c.n
		sum += *p
	}
	fmt.Println("sum", sum)
	return run(fs)
}

// continue skips the rest of the body after the write.
func withContinue() []rec {
	var fs []func() rec
	for c := (rec{}); c.i < 4; c.i++ {
		fs = append(fs, func() rec { return c })
		addTen(&c.n)
		if c.i%2 == 0 {
			continue
		}
		addTen(&c.n)
	}
	return run(fs)
}

func main() {
	fmt.Println("elem field:", elemField([2]cell{}))
	fmt.Println("elem field addr:", elemFieldAddr([2]cell{}))
	fmt.Println("captured first:", capturedFirst())
	fmt.Println("field slice:", fieldSlice())
	fmt.Println("field method:", fieldMethod())
	fmt.Println("read only:", readOnly())
	fmt.Println("continue:", withContinue())
}
