package main

import "fmt"

var global []int
var gb []byte
var gs []string

func main() {
	var caps []int
	for i := 0; i < 20; i++ {
		global = append(global, i)
		caps = append(caps, cap(global))
	}
	fmt.Println(caps)
	caps = caps[:0]
	for i := 0; i < 40; i++ {
		gb = append(gb, byte(i))
		caps = append(caps, cap(gb))
	}
	fmt.Println(caps)
	caps = caps[:0]
	for i := 0; i < 10; i++ {
		gs = append(gs, "x")
		caps = append(caps, cap(gs))
	}
	fmt.Println(caps)
	big := make([]int, 1000)
	global = append(big, 1)
	fmt.Println(cap(global))
	global = append([]int{}, make([]int, 5)...)
	fmt.Println(cap(global))
}
