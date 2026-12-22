package main

import "fmt"

type handler func(int) int

func is(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func main() {
	// A literal is never nil, on either side of the comparison, wherever the comparison stands.
	a := func() int { return 1 } == nil
	fmt.Println("declared", a)
	var b bool = func(x int) int { return x } != nil
	fmt.Println("typed", b)
	c := nil == func() {}
	fmt.Println("nil first", c)
	d := (func() int { return 1 }) == nil
	fmt.Println("parenthesized", d)
	if func() {} != nil {
		fmt.Println("condition")
	}
	fmt.Println("argument", func() string { return "s" } == nil, is(nil != func() {}))
	f := !(func() {} == nil) && func() error { return nil } != nil
	fmt.Println("operand", f)
	var any1 any = func() int { return 1 } == nil
	fmt.Println("boxed", any1)
	n := 3
	g := func() int { n++; return n } == nil
	fmt.Println("capturing, not called", g, n)
	h := handler(func(x int) int { return x + 1 }) == nil
	fmt.Println("converted", h)
	func() bool { return func() {} == nil }()
	r := func() bool { return func() {} != nil }()
	fmt.Println("returned", r)
	switch func() {} == nil {
	case true:
		fmt.Println("nil")
	case false:
		fmt.Println("switch")
	}
	// Called, the literal's result is what is compared.
	var p *int
	q := func() *int { return p }() == nil
	fmt.Println("called", q)
	fmt.Println("pointer captured", func() *int { return p } != nil)
	fmt.Println("two results", func(s string) (int, error) { return len(s), nil } == nil)
}
