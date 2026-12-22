// A value of a type defined over a named array type, `type board grid` with `type grid [2]int`, compared with a plain
// array: in both orders, in a switch, and beside the named types of the chain.
package main

import "fmt"

type grid [2]int
type board grid
type table board

func find(t table, options ...[2]int) int {
	for i, option := range options {
		if t == option {
			return i
		}
	}
	return -1
}

func main() {
	b := board{1, 2}
	a := [2]int{1, 2}
	z := [2]int{0, 9}
	var zero [2]int
	fmt.Println(b == a, a == b, b == z, b != z, z != b, board{} == zero, zero != board{})
	fmt.Println(table(b) == a, a != table(b), b == [2]int{1, 2}, grid(b) == a, board(a) == b, table(z) == z)
	switch b {
	case z:
		fmt.Println("z")
	case a:
		fmt.Println("a")
	}
	switch a {
	case b:
		fmt.Println("b")
	}
	fmt.Println(find(table{0, 9}, a, z), find(table{5, 5}, a, z))
	p := &b
	p[0] = 0
	p[1] = 9
	fmt.Println(*p == z, b == a, any(b) == any(z), any([2]int(b)) == any(z))
}
