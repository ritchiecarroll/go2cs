package main

import (
	"fmt"
	"reflect"
)

type A [0][2]int

func main() {
	fmt.Printf("01 %T\n", [0][2]int{})
	var z [0][2]int
	fmt.Printf("02 %T %v %d\n", z, z, len(z))
	fmt.Printf("03 %T\n", A{})
	fmt.Printf("04 %T\n", [][2]int{})
	fmt.Printf("05 %T\n", [1][2]int{})
	fmt.Printf("06 %T\n", [2][0]int{})
	fmt.Printf("07 %T\n", map[string][2]int{})
	fmt.Printf("08 %T\n", struct{ a [0][2]int }{})
	fmt.Printf("09 %T\n", &z)
	fmt.Println("10", reflect.TypeOf(z).Len(), reflect.TypeOf(z).Elem())
	fmt.Println("11", any(z) == any([0][2]int{}))
	fmt.Println("12", any(z) == any([0][3]int{}))
	fmt.Println("13", any([2]int{}) == any([3]int{}), any([0]int{}) == any([0]int8{}))
	fmt.Println("14", reflect.TypeOf([][2]int{}) == reflect.TypeOf([][3]int{}))
	fmt.Println("15", reflect.TypeOf(map[int][2]int{}) == reflect.TypeOf(map[int][3]int{}))
	fmt.Println("16", any((*[2]int)(nil)) == any((*[3]int)(nil)))
	m := map[any]int{[2]int{}: 1, [3]int{}: 2, [0][2]int{}: 3, [0][3]int{}: 4}
	fmt.Println("17", len(m))
	_, ok := any((*[2]int)(nil)).(*[3]int)
	fmt.Println("18", ok)
}
