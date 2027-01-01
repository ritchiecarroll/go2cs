// Go's order on the right of a multi-value assignment: gc reads a plain operand after the right
// side's calls.
package main

import "fmt"

func main() {
	define()
	arrays()
	generic("array", [2]int{1, 2}, [2]int{3, 4})
	generic("struct", cell{1, [2]int{2, 3}}, cell{4, [2]int{5, 6}})
	generic("text", "a", "b")
	several()
	words()
}

func define() {
	b := 1
	setB := func() int { b = 10; return 2 }
	m1, m2 := b, setB()
	fmt.Println("define:", m1, m2)

	b = 1
	var n1, n2 int
	n1, n2 = b, setB()
	fmt.Println("assign:", n1, n2)

	x, y := 1, 5
	setY := func() int { x = 10; return y }
	x, y = setY(), x
	fmt.Println("swap through a call:", x, y)
}
