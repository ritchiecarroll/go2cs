package main

import (
	"fmt"
	"math"
)

func main() {
	for _, p := range [][2]int{{7, 2}, {-7, 2}, {7, -2}, {-7, -2}, {0, 5}} {
		fmt.Println(p[0]/p[1], p[0]%p[1])
	}
	var m int64 = math.MinInt64
	var n int64 = -1
	fmt.Println(m/n, m%n)
	var m8 int8 = -128
	var n8 int8 = -1
	fmt.Println(m8/n8, m8%n8)
	var u uint32 = 7
	fmt.Println(u/2, u%2)
	defer func() { fmt.Println("recovered:", recover()) }()
	z := 0
	fmt.Println(1 / z)
}
