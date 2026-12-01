package main

import (
	"fmt"
	"sort"
)

type By[T any] struct {
	xs   []T
	less func(a, b T) bool
}

func (b By[T]) Len() int           { return len(b.xs) }
func (b By[T]) Less(i, j int) bool { return b.less(b.xs[i], b.xs[j]) }
func (b By[T]) Swap(i, j int)      { b.xs[i], b.xs[j] = b.xs[j], b.xs[i] }

type rec struct {
	name string
	age  int
}

func main() {
	rs := []rec{{"c", 3}, {"a", 3}, {"b", 1}}
	sort.Stable(By[rec]{rs, func(a, b rec) bool { return a.age < b.age }})
	fmt.Println(rs)
	ws := []string{"pear", "fig", "apple"}
	sort.Sort(By[string]{ws, func(a, b string) bool { return len(a) < len(b) }})
	fmt.Println(ws, sort.IsSorted(By[string]{ws, func(a, b string) bool { return len(a) < len(b) }}))
}
