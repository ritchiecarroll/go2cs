package main

import "fmt"

func main() {
	n := 40
	x := 1 << (n & 63)
	fmt.Println(x)
	var a any = 1 << (n & 63)
	fmt.Println(a)
	m := 1<<(n&63) - 1
	fmt.Println(m)
}
