package main

import (
	"fmt"

	"example.com/thirdany/lib"
)

func main() {
	t := lib.New()
	fmt.Println(len(t.Branches.GetItems()))
}
