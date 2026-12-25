// Parenthesized destinations in a tuple assignment: a swap, and a swap through pointers.
package main

import "fmt"

func main() {
	x, y := 1, 2
	(x), (y) = y, x
	fmt.Println("01 swap, both parenthesized |", x, y)
	p, q := new(int), new(int)
	*p, *q = 3, 4
	(*p), (*q) = *q, *p
	fmt.Println("02 swap through pointers |", *p, *q)
	a := []int{5, 6}
	(a[0]), a[1] = a[1], a[0]
	fmt.Println("03 swap of elements, first parenthesized |", a)
	i := 0
	(i), a[i] = 1, 9
	fmt.Println("04 index read before the store |", i, a)
}
