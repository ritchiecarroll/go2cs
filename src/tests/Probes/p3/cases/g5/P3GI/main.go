package main

import (
	"fmt"

	"P3GI/lib"
)

func main() {
	lib.B()
	lib.A()
	fmt.Println("level:", lib.Level())
}
