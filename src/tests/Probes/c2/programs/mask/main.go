package main

import "fmt"

const bits = 9

func main() {
	var mask uint32 = 1<<bits - 1
	fmt.Println(mask)
}
