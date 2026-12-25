package main

import "fmt"

const c = 1 + 2i

func main() {
	fmt.Println(c == 1+2i, real(c), c*c)
	switch c {
	case 1 + 2i:
		fmt.Println("yes")
	}
	z := complex(1, 2)
	fmt.Println(z+1, 2*z)
}
