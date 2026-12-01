package main

import "fmt"

type wide func(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p int)

func w1(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p int) { fmt.Println("w1", a+p) }
func w2(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p int) { fmt.Println("w2", a+p) }

// a callee of sixteen parameters: a parameter, and a local a literal writes
func param(w wide) {
	defer w(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	w = w2
}

func boxed() {
	w := wide(w1)
	defer w(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	func() { w = w2 }()
}

func main() {
	param(w1)
	boxed()
}
