package main

import "fmt"

type S struct{ E any }

func try(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func main() {
	try("array of any", func() {
		a := [1]any{[]int{1}}
		b := [1]any{[]int{1}}
		fmt.Println(a == b)
	})
	try("struct of any", func() {
		x := S{map[int]int{}}
		y := S{map[int]int{}}
		fmt.Println(x == y)
	})
	try("map key array of any", func() {
		m := map[[1]any]int{}
		m[[1]any{func() {}}] = 1
	})
	try("iface holding struct", func() {
		var i, j any = S{[]int{}}, S{[]int{}}
		fmt.Println(i == j)
	})
	try("different dynamic types skip", func() {
		var i, j any = S{[]int{}}, 1
		fmt.Println(i == j)
	})
}
