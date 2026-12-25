package main

import "fmt"

type F64s []float64

func main() {
	var fs F64s
	fmt.Println(append(fs, 1<<3))
	fmt.Println(len(append(fs, 7/2)))
}
