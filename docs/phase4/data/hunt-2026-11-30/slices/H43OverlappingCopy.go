package main

import "fmt"

func main() {
	s := []int{1, 2, 3, 4, 5}
	n := copy(s[1:], s)
	fmt.Println(n, s)
	t := []int{1, 2, 3, 4, 5}
	n = copy(t, t[2:])
	fmt.Println(n, t)
	u := []int{1, 2, 3}
	n = copy(u, u)
	fmt.Println(n, u)
	b := make([]byte, 3)
	n = copy(b, "héllo")
	fmt.Println(n, b)
	arr := [5]int{1, 2, 3, 4, 5}
	copy(arr[1:], arr[:])
	fmt.Println(arr)
	var nilS []int
	fmt.Println(copy(nilS, s), copy(s, nilS))
}
