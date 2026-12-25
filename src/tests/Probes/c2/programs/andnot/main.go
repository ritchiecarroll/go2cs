package main

import "fmt"

func main() {
	var x uint64 = 100
	fmt.Println(x &^ (1<<3 - 1))
}
