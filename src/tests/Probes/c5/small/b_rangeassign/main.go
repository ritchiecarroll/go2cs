package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	i := 0
	for i, a[i] = range []int{7, 8} {
	}
	fmt.Println(i, a)
	m := map[string]map[string]int{"x": {}}
	m["x"]["k"]++
	fmt.Println(m)
}
