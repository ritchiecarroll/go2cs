package main

import "fmt"

type A4 [4]int
type NS [][2]byte

func ret() any { var s [][2]byte; return s } // 1 return

func main() {
	var s [][2]byte
	var m map[[2]int]bool
	var p []*[4]int
	var q []A4
	var ns NS
	fmt.Println(s, m) // 2 arg x2
	var x any = p     // 3 var
	x = q             // named array elem: not unnamed, not counted
	x = ns            // named slice type: shape counts underlying? (types.Unalias keeps Named) -> no
	_ = []any{s}      // 4 elem
	_ = any(m)        // 5 conv
	_ = x
	var ok []int
	fmt.Println(ok) // control: no array
	_ = ret
}
