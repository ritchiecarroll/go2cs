package main

import "fmt"

func main() {
	x := []byte{'a'}
	n := 2
	if func() bool { x[0]++; return true }() {
		fmt.Println(string(x))
	} else if func() bool { x[0] = 'z'; return true }() {
		fmt.Println("no")
	}
	for i := 0; func() bool { x[0]++; return i < n }(); i++ {
		fmt.Println(string(x))
	}
	y := func() byte { return x[0] }() + 1
	fmt.Println(y, func() byte { return x[0] }())
	if v := 1; v == 2 {
	} else if func() bool { x[0] = 'q'; return x[0] == 'q' }() {
		fmt.Println(string(x))
	}
}
