package main

import (
	"fmt"

	"P3GJ/lib"
)

func main() {
	lib.B()
	lib.A()
	fmt.Println("c:", lib.C())
	fmt.Println("level:", lib.Level())
}
