package main

import "fmt"

type K struct{ A [2]int }

func main() {
	k := K{[2]int{1, 2}}
	m := map[K]string{}
	m[k] = "one-two"
	k.A[0] = 9
	_, ok := m[K{[2]int{1, 2}}]
	_, ok2 := m[k]
	fmt.Println(ok, ok2, len(m))
	for key := range m {
		fmt.Println(key)
	}
	a := [2]int{3, 4}
	ma := map[[2]int]bool{a: true}
	a[1] = 0
	fmt.Println(ma[[2]int{3, 4}], ma[a], ma)
}
