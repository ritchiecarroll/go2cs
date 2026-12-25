package main

import "fmt"

func main() {
	fmt.Println(-3.5i, -0i, -(0+3.5i), 2.25-0.75i)
	c := -3.5i
	fmt.Println(c, real(c) == 0)
}

const k = -3.5i
const k2 = 2 - 0i

func init() {
	var c64 complex64 = -1.5i
	fmt.Println(k, k2, c64, -(1 + 0i), complex(0, -2))
}
