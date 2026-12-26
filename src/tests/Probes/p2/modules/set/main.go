package main

import (
	"fmt"
	"sort"

	mapset "github.com/deckarep/golang-set/v2"
)

func collect(s mapset.Set[string]) (r []string) {
	for v := range s.Iter() {
		r = append(r, v)
	}
	sort.Strings(r)
	return r
}

func main() {
	for _, s := range []mapset.Set[string]{mapset.NewSet("a", "b", "c"), mapset.NewThreadUnsafeSet("x", "y")} {
		fmt.Println(collect(s), s.Contains("a"), s.Cardinality())
		it := s.Iterator()
		n := 0
		for range it.C {
			n++
		}
		it.Stop()
		fmt.Println(n, s.Union(s.Clone()).Equal(s), s.Difference(s.Clone()).IsEmpty())
		b, err := s.MarshalJSON()
		fmt.Println(len(b), err)
	}
}
