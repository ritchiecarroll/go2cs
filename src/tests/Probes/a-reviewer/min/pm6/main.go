package main

import (
	"fmt"

	"pm6/lib"
)

func main() {
	o := lib.NewOuter()
	fmt.Println(o.Tag())
}
