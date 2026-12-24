// A generic func type held to a constraint with a method, whose values are given to an interface: the interface value
// keeps the func value and the type argument it was made with.
package main

import "fmt"

type Module interface{ Close() error }

type Caller interface{ Call(n int) string }

type Named interface{ Name() string }

type bound[T Module] func(T, int) string

var current any

func (f bound[T]) Call(n int) string {
	m := current.(T)

	return fmt.Sprint(f(m, n), " ", m.Close())
}

func (f bound[T]) Name() string { return fmt.Sprintf("bound to %T", *new(T)) }

func bind[T Module](f func(T, int) string) Caller { return bound[T](f) }

func describe[T Module](f bound[T]) Named { return f }

type both[K comparable, T Module] func(K, T) string

func (f both[K, T]) Call(n int) string {
	var key K

	return fmt.Sprint(f(key, current.(T)), n)
}

func pair[K comparable, T Module](f both[K, T]) Caller { return f }

type file struct{ name string }

func (f *file) Close() error { return fmt.Errorf("closed %s", f.name) }

type door int

func (d door) Close() error { return nil }

func main() {
	current = &file{"a"}
	c := bind(func(f *file, n int) string { return fmt.Sprint(f.name, n) })
	fmt.Println(c.Call(3))

	named, ok := c.(Named)
	fmt.Println(ok, named.Name())

	_, isFile := c.(bound[*file])
	_, isDoor := c.(bound[door])
	fmt.Println(isFile, isDoor)

	current = door(4)
	fmt.Println(bind(func(d door, n int) string { return fmt.Sprint(int(d) + n) }).Call(5))
	fmt.Println(describe(func(door, int) string { return "" }).Name())
	fmt.Println(pair(func(k string, d door) string { return fmt.Sprintf("%q %d ", k, d) }).Call(6))

	var direct Caller = bound[door](func(d door, n int) string { return fmt.Sprint(n, d) })
	fmt.Println(direct.Call(7))

	calls := []Caller{both[int, door](func(k int, d door) string { return fmt.Sprint(k, d, " ") }), direct}
	for i, call := range calls {
		fmt.Println(call.Call(i))
	}
}
