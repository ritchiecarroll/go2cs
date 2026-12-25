// G1 probe 2: shapes G1's rule accepts (the copy is dropped) whose use outlives the read window: a deferred call's
// argument or receiver, a method value, a bound local deferred. Each line prints what Go prints; the C# must match.
package main

import "fmt"

type A3 [3]int

func (a A3) Sum() int { return a[0] + a[1] + a[2] }

func (a A3) Put(out *string) { *out = fmt.Sprint([3]int(a)) }

type summer interface {
	Sum() int
	Put(out *string)
}

func show[T any](x T, out *string) { *out = fmt.Sprint(x) }

// The deferred call's argument is evaluated at the defer; w writes the caller's array after it.
func deferArg[T any](a T, w func(), out *string) {
	defer show(a, out)
	w()
}

// The deferred method's receiver is evaluated at the defer.
func deferRecv[T summer](a T, w func(), out *string) {
	defer a.Put(out)
	w()
}

// A method value binds a copy of its receiver when it is evaluated.
func methodValue[T summer](a T, w func()) int {
	f := a.Sum
	w()
	return f()
}

// A local bound from a slice element, deferred; the element is written in place after the defer.
func deferBound[T ~[3]int](s []T, out *string) {
	x := s[0]
	defer show(x, out)
	s[0][0] = 99
}

// A local bound from a slice element, read through a method value after the element is written.
func boundMethodValue[T summer](s []T, w func()) int {
	x := s[0]
	f := x.Sum
	w()
	return f()
}

// A deferred call reading the parameter through a field-free index.
func deferIndex[T ~[3]int](a T, w func(), out *string) {
	defer show(a[0], out)
	w()
}

// A local bound from a slice element is the deferred method's receiver; the element is written after the defer.
func deferBoundRecv[T summer](s []T, w func(), out *string) {
	x := s[0]
	defer x.Put(out)
	w()
}

// Not generic: a local array is a deferred method's receiver, and is written after the defer.
func deferLocalRecv(out *string) {
	c := A3{1, 2, 3}
	defer c.Put(out)
	c[0] = 99
}

func main() {
	{
		c := A3{1, 2, 3}
		var out string
		func() { deferArg(c, func() { c[0] = 99 }, &out) }()
		fmt.Println("defer arg:", out)
	}
	{
		c := A3{1, 2, 3}
		var out string
		func() { deferRecv(c, func() { c[0] = 99 }, &out) }()
		fmt.Println("defer receiver:", out)
	}
	{
		c := A3{1, 2, 3}
		fmt.Println("method value:", methodValue(c, func() { c[0] = 99 }))
	}
	{
		s := []A3{{1, 2, 3}}
		var out string
		func() { deferBound(s, &out) }()
		fmt.Println("defer bound:", out)
	}
	{
		s := []A3{{1, 2, 3}}
		fmt.Println("bound method value:", boundMethodValue(s, func() { s[0][0] = 99 }))
	}
	{
		c := A3{1, 2, 3}
		var out string
		func() { deferIndex(c, func() { c[0] = 99 }, &out) }()
		fmt.Println("defer index:", out)
	}
	{
		s := []A3{{1, 2, 3}}
		var out string
		func() { deferBoundRecv(s, func() { s[0][0] = 99 }, &out) }()
		fmt.Println("defer bound receiver:", out)
	}
	{
		var out string
		deferLocalRecv(&out)
		fmt.Println("defer local receiver (not generic):", out)
	}
}
