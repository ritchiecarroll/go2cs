package main

import (
	"fmt"

	"example.com/twodeepid/lib"
)

func find[T any](list []T, is func(T) bool) int {
	for i, v := range list {
		if is(v) {
			return i
		}
	}
	return -1
}

func main() {
	t := lib.New()
	fmt.Println(find(t.Branches.GetItems(), func(b *lib.Item) bool { return b.Name == "b" }))
	fmt.Println(t.Branches.Len(), t.Branches.Filter(), t.Branches.Focus())
}
