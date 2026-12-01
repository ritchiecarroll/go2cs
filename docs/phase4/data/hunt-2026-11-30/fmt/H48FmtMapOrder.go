package main

import (
	"fmt"
	"math"
)

type K struct {
	A int
	B string
}

func main() {
	fmt.Println(map[string]int{"b": 2, "a": 1, "c": 3, "": 0})
	fmt.Println(map[int]string{3: "c", -1: "z", 1: "a"})
	fmt.Println(map[float64]int{math.NaN(): 1, math.Inf(-1): 2, 0: 3, -1.5: 4})
	fmt.Println(map[any]int{"b": 1, 2: 2, 1.5: 3, "a": 4, true: 5, 1: 6})
	fmt.Println(map[K]bool{{2, "a"}: true, {1, "b"}: false, {1, "a"}: true})
	fmt.Println(map[[2]int]int{{2, 1}: 1, {1, 2}: 2})
	fmt.Println(map[bool]int{true: 1, false: 0})
	fmt.Printf("%#v\n", map[string]int{"y": 1, "x": 2})
	var nm map[string]int
	fmt.Printf("%v %#v\n", nm, nm)
}
