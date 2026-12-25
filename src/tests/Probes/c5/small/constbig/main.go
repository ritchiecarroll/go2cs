package main

import "fmt"

func main() {
	fmt.Println((1<<100)>>98, 300>>40)
	var s int8 = 0x4000000000000000 >> 60
	fmt.Println(s)
}
