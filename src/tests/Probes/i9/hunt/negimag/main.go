package main

import "fmt"

func main() {
	fmt.Println(-3.5i, -0i, -(0+3.5i), 2.25-0.75i)
	c := -3.5i
	fmt.Println(c, real(c) == 0)
}
