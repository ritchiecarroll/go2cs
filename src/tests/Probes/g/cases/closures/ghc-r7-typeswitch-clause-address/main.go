// R7: a type-switch clause variable that a closure captures and whose address is taken (or that a pointer-method
// value binds) is not boxed: &v boxes a copy, so writes through the pointer are lost. Struct and basic clause
// variables are boxed and correct; slice, map, pointer, interface, func, chan and type-parameter ones are not.
package main

import "fmt"

type NS []int

func (s *NS) Push(x int) { *s = append(*s, x) }

func main() {
	var x any = NS{1}
	switch v := x.(type) {
	case NS:
		show := func() { fmt.Println("closure sees", v) }
		p := &v
		*p = append(*p, 7)
		push := v.Push
		push(8)
		show()                  // Go: [1 7 8]
		fmt.Println("body", v) // Go: [1 7 8]
	}
}
