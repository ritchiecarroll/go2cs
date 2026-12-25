package main

import "fmt"

func main() {
	n := 15
	var u uint = 15
	x := (1 << (n & 15)) * 1000000
	fmt.Println(x)
	fmt.Println((1 << (n & 15)) * 1000000)
	y := (1<<(u&15))*1000000 + n
	fmt.Println(y)
	k := n * (1 << (u & 31))
	fmt.Println(k)
	z := 1 << (n & 15)
	fmt.Println(z * 1000000)
	var i64 int64 = (3 << (u & 30)) * 4096
	fmt.Println(i64)
	d := (1 << (n & 31)) * 100000 / 7
	fmt.Println(d)
}
