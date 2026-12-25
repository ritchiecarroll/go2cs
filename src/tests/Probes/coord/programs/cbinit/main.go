package main

import (
	"fmt"

	"example.com/cbinit/zz"

	"example.com/cbinit/aa"
	"example.com/cbinit/cb"
)

func init() { fmt.Println("main init") }

func main() {
	fmt.Println(cb.Asserted, cb.Early != 0, cb.Late() != 0, aa.V+zz.V)
}
