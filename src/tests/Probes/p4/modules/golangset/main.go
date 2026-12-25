package main

import (
	"fmt"
	"slices"
	mapset "github.com/deckarep/golang-set/v2"
)

func main() {
	a := mapset.NewSet(1, 2, 3)
	b := mapset.NewSet(3, 4)
	u := a.Union(b).ToSlice()
	slices.Sort(u)
	fmt.Println("RESULT", u, a.Intersect(b).Cardinality(), a.Contains(2), a.Equal(b))
	n := 0
	for v := range a.Iter() {
		n += v
	}
	fmt.Println("RESULT", n)
}
