package main

import "fmt"

type S struct{ A [2]int }

func main() {
	a := [2]int{1, 2}
	var b [2]int
	p := &b
	*p = a
	a[0] = 9
	fmt.Println(a, b)
	s := S{[2]int{1, 2}}
	var t S
	q := &t
	*q = s
	s.A[0] = 9
	fmt.Println(s, t)
	arr := [2]S{}
	arr[0] = s
	s.A[1] = 8
	fmt.Println(arr[0], s)
	sl := make([]S, 1)
	sl[0] = s
	s.A[0] = 7
	fmt.Println(sl[0], s)
	mp := map[int]S{}
	mp[1] = s
	s.A[0] = 6
	fmt.Println(mp[1], s)
}
