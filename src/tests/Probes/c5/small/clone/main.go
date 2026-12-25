package main

import (
	"fmt"
	"slices"
)

type Names []string

func main() {
	fmt.Println(slices.Clone(Names{}) == nil, slices.Clone([]string{}) == nil, slices.Clone(Names(nil)) == nil)
	fmt.Println(slices.Repeat(Names{}, 2) == nil, slices.Clone(Names{"a"}))
}
