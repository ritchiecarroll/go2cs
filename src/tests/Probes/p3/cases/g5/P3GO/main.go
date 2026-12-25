package main

import (
	"fmt"

	"P3GO/lib"
)

func main() {
	lib.B()
	lib.A()
	fmt.Println("c:", lib.C())
	fmt.Println("level:", lib.Level())
}
