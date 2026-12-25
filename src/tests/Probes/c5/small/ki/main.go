package main

import "fmt"

func stores() {
	x := []int{1, 2, 3}
	func() {
		defer func() { recover() }()
		x[1], x[3] = 4, 5
	}()
	fmt.Println("stores", x)
}

func define() {
	x := []int{1, 2, 3}
	n := 1
	func() {
		defer func() { recover(); fmt.Println("define", n) }()
		n := 1
		defer func() { fmt.Println("inner", n) }()
		n, v := 2, x[9]
		fmt.Println(n, v)
	}()
}

func storesWorkaround() {
	x := []int{1, 2, 3}
	func() {
		defer func() { recover() }()
		x[1] = 4
		x[3] = 5
	}()
	fmt.Println("stores workaround", x)
}

func defineWorkaround() {
	x := []int{1, 2, 3}
	func() {
		defer func() { recover() }()
		n := 1
		defer func() { fmt.Println("inner workaround", n) }()
		v := x[9]
		n = 2
		fmt.Println(n, v)
	}()
}

type node struct{ a int }

func pair() (int, int) { return 7, 8 }

func more() {
	x := []int{1, 2, 3}
	v, w := 0, 0
	func() {
		defer func() { recover() }()
		v, x[3] = pair()
	}()
	func() {
		defer func() { recover() }()
		a, b := pair()
		w = a
		x[3] = b
	}()
	p := &node{1}
	var q *node
	func() {
		defer func() { recover() }()
		p.a, q.a = 2, 3
	}()
	var m map[string]int
	func() {
		defer func() { recover() }()
		x[0], m["a"] = 50, 60
	}()
	fmt.Println("pair", v, "pair workaround", w, "field", p.a, "map", x)
}

func main() {
	more()
	stores()
	define()
	storesWorkaround()
	defineWorkaround()
}
