package main

import "fmt"

type S struct{ A [2]int }

func main() {
	sl := [][2]int{{1, 2}}
	for _, v := range sl {
		v[0] = 9
	}
	fmt.Println(sl)
	ss := []S{{[2]int{1, 2}}}
	for _, v := range ss {
		v.A[0] = 9
	}
	fmt.Println(ss)
	arr := [1]S{{[2]int{1, 2}}}
	for _, v := range arr {
		v.A[1] = 9
	}
	fmt.Println(arr)
	m := map[int]S{1: {[2]int{1, 2}}}
	for _, v := range m {
		v.A[0] = 9
	}
	fmt.Println(m)
}
