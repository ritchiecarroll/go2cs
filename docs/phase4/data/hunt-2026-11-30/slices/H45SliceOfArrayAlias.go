package main

import "fmt"

func main() {
	arr := [4]int{1, 2, 3, 4}
	s := arr[:]
	s[0] = 10
	fmt.Println(arr)
	cp := arr
	s[1] = 20
	fmt.Println(arr, cp)
	s = append(s, 5)
	s[2] = 30
	fmt.Println(arr, s)
	p := &arr
	q := p[1:3]
	q[0] = 200
	fmt.Println(arr)
	for i := range p {
		p[i]++
	}
	fmt.Println(arr, len(p))
	ps := (*[2]int)(s[:2])
	ps[0] = -1
	fmt.Println(s[:2])
	a2 := [2]int(s)
	a2[1] = -2
	fmt.Println(s[:2], a2)
}
