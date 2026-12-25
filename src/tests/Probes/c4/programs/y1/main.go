package main

import (
	"cmp"
	"fmt"
	"sort"
)

type id int

func (i id) String() string { return fmt.Sprintf("id%d", int(i)) }

type Ord[T cmp.Ordered] []T

func (o Ord[T]) Len() int           { return len(o) }
func (o Ord[T]) Less(i, j int) bool { return o[i] < o[j] }
func (o Ord[T]) Swap(i, j int)      { o[i], o[j] = o[j], o[i] }

func Sorted[T interface {
	cmp.Ordered
	fmt.Stringer
}](xs ...T) Ord[T] {
	o := Ord[T](xs)
	sort.Sort(o)
	return o
}

func main() { fmt.Println(Sorted(id(5), id(2))) }
