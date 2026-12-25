package main

import (
	"fmt"

	"example.com/janbcall/lib"
)

func main() {
	t := lib.New()
	fmt.Println(len(t.Branches.GetItems()))
}
