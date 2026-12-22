package main

import (
	"fmt"

	lfmt "WitnessForeignConstraintAppend/fmt"
	"WitnessForeignConstraintAppend/keys"
)

// named converts to the standard fmt.Stringer, so package_info.cs records the pair against the standard fmt's
// package class while a sibling package named fmt is referenced too.
type named string

func (n named) String() string { return lfmt.Label(string(n)) }

// mergeUnique is unexported and constrained by ANOTHER package's interface. It appends to the caller's slice and
// returns it, so the caller's backing array must be the one it writes: the result is assigned back, and a caller
// with spare capacity sees the callee's first write through its own slice.
func mergeUnique[T keys.Keyed](merged []T, batch *[]T, seen map[keys.Key]bool) []T {
	for _, item := range *batch {
		if !seen[item.Of()] {
			seen[item.Of()] = true
			merged = append(merged, item)
		}
	}
	return merged
}

func links() []*keys.Link {
	seen := map[keys.Key]bool{}
	var merged []*keys.Link
	for _, batch := range [][]*keys.Link{{{"a"}, {"b"}}, {{"a"}, {"c"}}} {
		merged = mergeUnique(merged, &batch, seen)
	}
	return merged
}

func names() []keys.Key {
	seen := map[keys.Key]bool{}
	var merged []keys.Key
	for _, batch := range [][]keys.Key{{{"x"}, {"y"}}, {{"y"}, {"z"}}} {
		merged = mergeUnique(merged, &batch, seen)
	}
	return merged
}

func main() {
	l := links()
	fmt.Println(len(l), l[0].Target, l[1].Target, l[2].Target)

	// The callee's append lands in the caller's backing array: its first write is visible through spare.
	spare := make([]*keys.Link, 0, 4)
	batch := []*keys.Link{{"q"}}
	grown := mergeUnique(spare, &batch, map[keys.Key]bool{})
	fmt.Println(len(spare), len(grown), spare[:1][0].Target)

	fmt.Println(names())

	var s fmt.Stringer = named("w")
	fmt.Println(s.String())
}
