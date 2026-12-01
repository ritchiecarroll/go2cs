package main

import (
	"errors"
	"fmt"
)

func counter() (n int, inc func()) {
	inc = func() { n++ }
	inc()
	inc()
	return
}

func wrap() (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("wrapped: %w", err)
		}
	}()
	return errors.New("base")
}

func shadow() (x int) {
	x = 1
	{
		x := 2
		defer func() { x++ }()
		_ = x
	}
	defer func() { x *= 10 }()
	return x + 1
}

func multi() (a, b int) {
	defer func() { a, b = b, a }()
	return 1, 2
}

func retClosure() (f func() int) {
	v := 0
	f = func() int { v++; return v }
	defer func() { f() }()
	return f
}

func main() {
	n, inc := counter()
	inc()
	fmt.Println(n)
	fmt.Println(wrap())
	fmt.Println(shadow())
	fmt.Println(multi())
	g := retClosure()
	fmt.Println(g())
}
