package main

import "fmt"

type readings []float64

func main() {
	fmt.Println(1, append(readings{}, 7/2))
	fmt.Println(2, append(readings{}, ^(7)))
	fmt.Println(3, append(readings{}, 3>>2.0))
}
