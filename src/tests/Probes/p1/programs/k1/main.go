package main

import "fmt"

type do func(n int) (int, error)

type lock struct{ n int }

type base interface{ in() int }

type params []int

type as map[string]int

type object = lock

type out[T any] func(v T) T

func (l lock) in() int { return l.n }

var hook = func(fn do) do { return fn }

func (d do) twice(n int) (int, error) {
	n, err := d(n)
	if err != nil {
		return 0, err
	}
	return d(n)
}

func main() {
	inc := func(n int) (int, error) { return n + 1, nil }
	fmt.Println(hook(inc)(1))
	fmt.Println(do(inc).twice(1))
	var b base = object{3}
	fmt.Printf("%T %v %T %T\n", b, b.in(), hook(inc), params{1})
	fmt.Println(as{"a": 1}, out[int](func(v int) int { return v * 2 })(4))
	type switch_ func() string
	type is func() string
	fmt.Println(is(func() string { return "is" })(), switch_(func() string { return "s" })())
}
