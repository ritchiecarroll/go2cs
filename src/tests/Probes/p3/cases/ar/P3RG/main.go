package main

import "fmt"

type vf func(...int) int
type vfs []vf

func main() {
	var u []func(...int) int
	u = append(u, func(xs ...int) int { return len(xs) })
	fmt.Println(len(u), u[0](1, 2, 3))

	var w vfs
	w = append(w, func(xs ...int) int { return len(xs) + 1 })
	fmt.Println(len(w), w[0](1, 2, 3))
}
