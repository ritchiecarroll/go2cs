package main

import (
	"fmt"

	"pm5/lib"
)

func main() {
	o := lib.NewOuter()
	q := &o
	fmt.Println(q.Get())
}
