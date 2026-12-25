package main

import (
	"os"
	"sort"
)

func sorted(xs []int) []int {
	sort.Ints(xs)
	return xs
}

func args() int { return len(os.Args) - len(os.Args) }
