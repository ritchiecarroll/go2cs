package main

import (
	"fmt"

	"pm7/lib"
)

func main() {
	o := lib.NewOuter()
	f := o.Tag
	fmt.Println(f())
}
