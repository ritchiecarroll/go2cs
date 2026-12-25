package main

import (
	"fmt"

	"example.com/genval/lib"
)

func use(get func() []*lib.Item) int { return len(get()) }

func main() {
	t := lib.New()
	fmt.Println(use(t.Branches.GetItems))
}
