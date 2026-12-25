package main

import (
	"fmt"

	"example.com/third/lib"
)

func main() {
	t := lib.New()
	fmt.Println(len(t.Branches.GetItems()))
}
