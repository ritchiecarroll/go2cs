package main

import "fmt"

func main() {
	var z [0][2]int
	fmt.Println("11", any(z) == any([0][2]int{}))
	fmt.Println("12", any(z) == any([0][3]int{}))
	fmt.Println("13", any([2]int{}) == any([3]int{}), any([0]int{}) == any([0]int8{}))
	fmt.Println("16", any((*[2]int)(nil)) == any((*[3]int)(nil)))
	m := map[any]int{[2]int{}: 1, [3]int{}: 2}
	fmt.Println("17", len(m))
	_, ok := any((*[2]int)(nil)).(*[3]int)
	fmt.Println("18", ok)
	a, b := [2]int{}, [3]int{}
	_, ok = any(&a).(*[3]int)
	fmt.Println("19", ok, any(&a) == any(&b))
	_, ok = any([][2]int{{1, 2}}).([][3]int)
	fmt.Println("20", ok)
	_, ok = any(map[string][2]int{"a": {}}).(map[string][3]int)
	fmt.Println("21", ok)
	_, ok = any(func([2]int) {}).(func([3]int))
	fmt.Println("22", ok)
	_, ok = any(make(chan [2]int)).(chan [3]int)
	fmt.Println("23", ok)
}
