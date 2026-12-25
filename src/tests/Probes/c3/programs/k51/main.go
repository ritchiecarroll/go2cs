package main

import "fmt"

func main() {
	m := map[int]map[string]int{1: {}}
	m[1]["a"]++
	m[1]["b"] += 4
	m[1]["b"] |= 3
	fmt.Println(m)
}
