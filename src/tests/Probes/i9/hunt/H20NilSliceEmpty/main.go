package main

import "fmt"

func main() {
	var a []int
	b := []int{}
	c := make([]int, 0)
	fmt.Println(a == nil, b == nil, c == nil)
	fmt.Println(len(a), cap(a), len(b), cap(b))
	fmt.Printf("%v %v %#v %#v\n", a, b, a, b)
	a = append(a, b...)
	fmt.Println(a == nil)
	a = append(a, 1)
	fmt.Println(a)
	d := b[:0]
	fmt.Println(d == nil, len(d))
	var e []int
	e = e[:0]
	fmt.Println(e == nil)
	for range a[:0] {
		fmt.Println("x")
	}
	var bs []byte
	fmt.Printf("%q %s %x|\n", bs, bs, bs)
	fmt.Println(string(bs) == "")
}
