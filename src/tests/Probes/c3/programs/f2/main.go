package main

import "fmt"

func main() {
	var v any = [2]int{1, 2}
	_, ok := v.([3]int)
	fmt.Println(ok)
}
