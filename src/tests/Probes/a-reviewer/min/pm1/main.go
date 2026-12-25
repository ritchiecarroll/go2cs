package main

import (
	"fmt"

	"pm1/lib"
)

func main() {
	o := lib.NewOuter()
	fmt.Println(o.Get())
}
