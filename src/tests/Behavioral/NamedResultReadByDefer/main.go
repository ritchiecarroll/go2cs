package main

import (
	"errors"
	"fmt"
)

// Go assigns the named results at `return x`, before the deferred calls run. A deferred literal that only reads a result
// of a struct, array, slice, map or channel type read the value the result had at the defer statement.
type Tok struct{ K, V int }

func (t Tok) show(s string) { fmt.Println(s, t) }

func structResult() (t Tok) {
	defer func() { fmt.Println("struct", t) }()
	return Tok{1, 2}
}

func sliceResult(n int) (xs []int, err error) {
	defer func() { fmt.Println("slice", len(xs), xs, err) }()
	if n == 0 {
		return nil, errors.New("empty")
	}
	return make([]int, n), nil
}

func mapResult() (m map[string]int) {
	defer func() {
		if m != nil {
			m["seen"]++
		}
	}()
	return map[string]int{"a": 1}
}

func arrayResult() (a [3]int) {
	defer func() { fmt.Println("array", a) }()
	return [3]int{1, 2, 3}
}

func chanResult() (c chan int) {
	defer func() { fmt.Println("chan", c != nil, cap(c)) }()
	return make(chan int, 4)
}

func spread() (t Tok, xs []int) {
	defer func() { fmt.Println("spread", t, xs) }()
	return pair()
}

func pair() (Tok, []int) { return Tok{5, 6}, []int{7} }

func same() (t Tok, n int) {
	defer func() { fmt.Println("same", t, n) }()
	t = Tok{8, 9}
	return t, 3
}

func swap() (a, b Tok) {
	defer func() { fmt.Println("swap", a, b) }()
	a, b = Tok{1, 1}, Tok{2, 2}
	return b, a
}

func inLiteral() Tok {
	f := func(n int) (t Tok) {
		defer func() { fmt.Println("literal", t) }()
		return Tok{n, n}
	}
	return f(6)
}

func nested() (t Tok) {
	defer func() {
		func() { t.show("nested") }()
	}()
	inner := func() (u Tok) { return Tok{40, 41} }
	return inner()
}

func panics(n int) (t Tok, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v with %v", r, t)
		}
	}()
	t.K = 7
	defer func() { fmt.Println("before", t) }()
	return Tok{10 / n, 1}, nil
}

func loop() (t Tok) {
	defer func() { fmt.Println("loop", t) }()
	for i := range 5 {
		if i == 3 {
			return Tok{i, i}
		}
	}
	return
}

// The := gives the result err a value, and the return after the defer statement gives it another one.
func cleanup(n int) (name string, err error) {
	opened, err := open(n)
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			fmt.Println("removing", opened, err)
		}
	}()
	if n > 1 {
		return "", errors.New("too big")
	}
	return opened, nil
}

func open(n int) (string, error) {
	if n < 0 {
		return "", errors.New("negative")
	}
	return fmt.Sprint("file", n), nil
}

func argument() (t Tok) {
	defer func(at Tok) { fmt.Println("argument", at, t) }(t)
	return Tok{1, 9}
}

func generic[T any](v T) (r T, rs []T) {
	defer func() { fmt.Println("generic", r, rs) }()
	return v, []T{v}
}

var packageVar = func() (t Tok) {
	defer func() { fmt.Println("package", t) }()
	return Tok{11, 12}
}

var packageLocal = func() {
	x := Tok{1, 1}
	get := func() Tok { return x }
	x = Tok{2, 2}
	fmt.Println("package local", get())
}

func main() {
	fmt.Println(structResult())
	fmt.Println(sliceResult(0))
	fmt.Println(sliceResult(2))
	fmt.Println(mapResult())
	fmt.Println(arrayResult(), cap(chanResult()))
	fmt.Println(spread())
	fmt.Println(same())
	fmt.Println(swap())
	fmt.Println(inLiteral(), nested())
	fmt.Println(panics(0))
	fmt.Println(panics(5))
	fmt.Println(loop(), argument())
	for n := range 4 {
		fmt.Println(cleanup(n - 1))
	}
	fmt.Println(generic(Tok{1, 2}))
	fmt.Println(generic([2]int{3, 4}))
	fmt.Println(packageVar())
	packageLocal()
}
