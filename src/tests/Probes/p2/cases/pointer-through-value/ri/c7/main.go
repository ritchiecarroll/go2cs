package main

import (
	"fmt"

	"example.com/probe/lib"
)

func main() {
	o := lib.NewDeep("a")
	fmt.Println(lib.Set(o, "b"), lib.F(o))
}
