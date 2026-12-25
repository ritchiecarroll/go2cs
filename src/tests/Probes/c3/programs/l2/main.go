package main

import "fmt"

func third(x any) {
	type T struct{ A int }
	w := []struct{ X T }{{T{3}}}
	w[0].X.A++
	fmt.Println("third", w)
	switch v := x.(type) {
	case []struct{ X T }:
		fmt.Println("mine", len(v))
	default:
		fmt.Println("not mine")
	}
}

func fourth() any {
	type T struct{ B string }
	w := []struct{ X T }{{T{"q"}}}
	w[0].X.B += "!"
	fmt.Println("fourth", w)
	return w
}

func main() {
	third(fourth())
}
