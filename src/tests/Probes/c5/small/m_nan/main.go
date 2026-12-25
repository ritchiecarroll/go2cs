package main

import "fmt"
import "math"

func main() {
	m := map[any]int{}
	m[math.NaN()] = 1
	m[math.NaN()] = 2
	fmt.Println(len(m))
	clear(m)
	fmt.Println(len(m))
}
