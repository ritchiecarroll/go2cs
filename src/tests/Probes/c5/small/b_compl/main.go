package main

import "fmt"

func main() {
	z := complex(1, 2)
	fmt.Println(z+1, 2*z, z*0.5)
	const c = 3 + 0i
	fmt.Println(int(real(c)), c)
}
