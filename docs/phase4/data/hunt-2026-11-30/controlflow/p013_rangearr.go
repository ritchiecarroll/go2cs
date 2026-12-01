package main

import "fmt"

type Grid [3]int

func main() {
	arr := [3]int{1, 2, 3}
	// range over array value: copy taken once
	for i, v := range arr {
		arr[2] = 100
		fmt.Print(i, v, " ")
	}
	fmt.Println(arr)
	// range over pointer to array: sees writes
	arr2 := [3]int{1, 2, 3}
	for i, v := range &arr2 {
		arr2[2] = 100
		fmt.Print(i, v, " ")
	}
	fmt.Println(arr2)
	// range over slice of array: sees writes
	arr3 := [3]int{1, 2, 3}
	for i, v := range arr3[:] {
		arr3[2] = 100
		fmt.Print(i, v, " ")
	}
	fmt.Println()
	// nil pointer to array, index-only range: no deref, len is constant
	var np *[4]int
	for i := range np {
		fmt.Print(i, " ")
	}
	fmt.Println("len", len(np))
	// write through pointer range var
	p := &[3]int{5, 6, 7}
	for i := range p {
		p[i] *= 2
	}
	fmt.Println(*p)
	// named array type
	var g Grid = Grid{9, 8, 7}
	for i, v := range g {
		g[i] = v + 1
	}
	fmt.Println(g)
	// array of structs: range value is a copy
	type pt struct{ x int }
	ps := [2]pt{{1}, {2}}
	for _, q := range ps {
		q.x = 50
	}
	for i := range ps {
		ps[i].x += 10
	}
	fmt.Println(ps)
	// slice append during range: length evaluated once
	sl := []int{1, 2}
	for i, v := range sl {
		sl = append(sl, v*10)
		fmt.Print(i, " ")
	}
	fmt.Println(sl)
	// 2D array copy semantics on assignment in range
	m := [2][2]int{{1, 2}, {3, 4}}
	for _, row := range m {
		row[0] = 0
	}
	fmt.Println(m)
	// nil pointer to array with value range: panics
	defer func() { fmt.Println("recovered:", recover()) }()
	for _, v := range np {
		fmt.Println(v)
	}
}
