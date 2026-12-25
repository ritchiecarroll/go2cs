package main

import "fmt"

func main() {
	const huge = 1 << 70
	var f float64 = huge
	fmt.Println(f == 1180591620717411303424, float64(1<<63+1024+1))
	var u uint8 = 200
	fmt.Println(u+100, u<<1, ^u)
}
