package main

import "fmt"

const c = 10i * 10i
const d = 2 + 3i
const e = 1.5i

func main() {
	fmt.Println(c, d, e)
	fmt.Println(real(c), imag(d))
	fmt.Printf("%v %T %v %T\n", c, c, d, d)
	x := c
	fmt.Println(x)
	var y complex64 = d
	fmt.Println(y)
	fmt.Println(c + 1)
	s := fmt.Sprint(e)
	fmt.Println(s)
}
