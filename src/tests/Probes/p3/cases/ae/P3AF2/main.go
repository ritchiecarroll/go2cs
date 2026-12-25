package main

import "fmt"

type F64s []float64
type F32s []float32

func main() {
	var fs F64s
	fs = append(fs, 7/2)
	fs = append(fs, 1/2)
	fs = append(fs, 5%3)
	fs = append(fs, 1<<3, 2)
	fs = append(fs, 1<<3, 2.5)
	var f3 F32s
	f3 = append(f3, 1<<3)
	f3 = append(f3, 7/2, 1)
	fmt.Println(fs, f3)
}
