package main

import (
	"fmt"

	"pm3/lib"
)

func main() {
	o := lib.NewOuter()
	o.Set("w")
	fmt.Println(o.Name)
}
