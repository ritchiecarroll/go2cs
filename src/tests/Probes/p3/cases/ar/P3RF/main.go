package main

import "fmt"

type vfns []func(...int) int

func main() {
	var v vfns
	v = append(v, func(xs ...int) int { return len(xs) })
	fmt.Println(len(v), v[0](1, 2, 3))
}
