package main

import "fmt"

var g = [2]int{1, 2}
var gs = struct{ A [2]int }{[2]int{1, 2}}

func get() [2]int       { return g }
func getS() struct{ A [2]int } { return gs }
func two() ([2]int, int) { return g, 1 }

func main() {
	x := get()
	x[0] = 9
	fmt.Println(g, x)
	y := getS()
	y.A[0] = 9
	fmt.Println(gs, y)
	z, _ := two()
	z[1] = 7
	fmt.Println(g, z)
	var w [2]int
	w = get()
	w[0] = 5
	fmt.Println(g, w)
	f := func() [2]int { return g }
	v := f()
	v[1] = 4
	fmt.Println(g, v)
}
