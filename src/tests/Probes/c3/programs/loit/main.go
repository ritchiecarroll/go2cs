package main

import (
	"fmt"
	"iter"
	"slices"

	"github.com/samber/lo/it"
)

type nums iter.Seq[int]

func main() {
	s := slices.Values([]int{1, 2, 2, 3, 4, 4, 5})
	fmt.Println(slices.Collect(it.Filter(s, func(v int) bool { return v%2 == 0 })))
	fmt.Println(slices.Collect(it.Uniq(s)), slices.Collect(it.Take(s, 3)))
	n := it.Concat(nums(s), nums(slices.Values([]int{9})))
	fmt.Printf("%T\n", n)
	for v := range n {
		fmt.Print(v, " ")
	}
	fmt.Println()
	fmt.Println(slices.Collect(it.Map(s, func(v int) string { return fmt.Sprint(v * v) })))
	for c := range it.Chunk(s, 3) {
		fmt.Print(c)
	}
	fmt.Println()
}
