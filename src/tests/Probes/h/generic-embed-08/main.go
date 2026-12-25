package main

import (
	"fmt"

	"example.com/witness/lib"
)

func main() {
	t := lib.New()
	fmt.Println(len(t.Branches.GetItems()))
}
