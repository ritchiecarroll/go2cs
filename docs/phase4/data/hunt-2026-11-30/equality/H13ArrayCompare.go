package main

import (
	"fmt"
	"math"
)

func main() {
	a := [3]int{1, 2, 3}
	b := [3]int{1, 2, 3}
	fmt.Println(a == b, a != b)
	b[2] = 4
	fmt.Println(a == b)
	f := [2]float64{math.NaN(), 1}
	fmt.Println(f == f)
	s := [2]string{"x", "y"}
	fmt.Println(s == [2]string{"x", "y"}, s == [2]string{"x", "z"})
	var z [0]int
	fmt.Println(z == [0]int{})
	i := [2]any{1, "a"}
	fmt.Println(i == [2]any{1, "a"}, i == [2]any{int8(1), "a"})
	n := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println(n == [2][2]int{{1, 2}, {3, 4}})
}
