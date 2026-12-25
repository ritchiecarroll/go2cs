package main

import "fmt"

type F[E any] func(E)

type G func(int)

type H[T any] func() T

func a() {
	m := map[any]int{"a": 1}
	func() {
		defer func() { fmt.Println(recover()) }()
		var k any = F[int](func(int) {})
		m[k]++
	}()
	fmt.Println(len(m))
}

func b() {
	m := map[any]int{"a": 1}
	func() {
		defer func() { fmt.Println(recover()) }()
		var k any = G(func(int) {})
		m[k]++
	}()
	fmt.Println(len(m))
}

func c() {
	m := map[any]int{"a": 1}
	func() {
		defer func() { fmt.Println(recover()) }()
		var k any = H[string](func() string { return "" })
		m[k] = 2
	}()
	func() {
		defer func() { fmt.Println(recover()) }()
		m[F[string](nil)] = 2
	}()
	fmt.Println(len(m))
}

func main() { a(); b(); c() }
