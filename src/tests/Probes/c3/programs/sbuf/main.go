package main

import "fmt"

type h struct {
	a [2]int8
	n int8
}

func pairs(n int) (int, int) {
	var s [][2]int
	s = append(s, [2]int{n, 2})
	c := cap(s)
	s = s[:cap(s)]
	s[len(s)-1][1] = 5
	return c, s[len(s)-1][1]
}

func small(n int8) (int, int8, int) {
	var s [][2]int8
	for i := range n {
		s = append(s, [2]int8{i, i})
	}
	c := cap(s)
	s = s[:cap(s)]
	s[c-1][1] = 5
	return c, s[c-1][1], len(s[c-1])
}

func holders(n int8) (int, int8) {
	var s []h
	s = append(s, h{n: n})
	c := cap(s)
	s = s[:c]
	s[c-1].a[1] = 7
	return c, s[c-1].a[1]
}

func main() {
	fmt.Println(pairs(1))
	fmt.Println(small(3))
	fmt.Println(small(17))
	fmt.Println(holders(3))
}
