package main

import (
	"fmt"
	"slices"
	"sort"
)

func main() {
	rows := [][2]int{{3, 1}, {1, 2}}
	first := rows[0][:]
	slices.SortFunc(rows, func(a, b [2]int) int { return a[0] - b[0] })
	fmt.Println(rows, first)
	r2 := [][2]int{{3, 1}, {1, 2}}
	f2 := r2[0][:]
	sort.Slice(r2, func(i, j int) bool { return r2[i][0] < r2[j][0] })
	fmt.Println(r2, f2)
}
