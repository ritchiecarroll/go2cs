package main

import "fmt"

type S struct{ v [3]int }

func main() {
	arr := [3]int{1, 2, 3}
	for i, v := range arr {
		arr[2] = 100
		fmt.Print(i, v, " ")
	}
	fmt.Println(arr)
	arr2 := [3]int{1, 2, 3}
	for i, v := range &arr2 {
		arr2[2] = 100
		fmt.Print(i, v, " ")
	}
	fmt.Println()
	sl := []int{1, 2, 3}
	for i, v := range sl {
		if i == 0 {
			sl = append(sl, 4)
			sl[2] = 30
		}
		fmt.Print(v, " ")
	}
	fmt.Println(len(sl))
	s := S{[3]int{1, 2, 3}}
	for _, v := range s.v {
		s.v[1] = 9
		fmt.Print(v, " ")
	}
	fmt.Println()
	m := map[int]int{1: 1}
	n := 0
	for k := range m {
		delete(m, k)
		n++
	}
	fmt.Println(n, len(m))
	str := "héllo"
	for i := range str {
		str = "x"
		fmt.Print(i, " ")
	}
	fmt.Println()
}
