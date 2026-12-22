// Regression test: a defined type over ANOTHER package's named slice is a slice.
//
// x/text's collate/build has `type entrySort colltab.ContractTrieSet`, with the sort methods that take
// len(fe) and index fe[i]. The base arrives as compiled metadata, and the wrapper the source generator gave
// the local type had no slice surface: len, indexing and range over it did not compile (CS0315, CS0021).
package main

import (
	"fmt"
	"sort"

	"DefinedOverForeignNamedSlice/lib"
)

// The x/text shape.
type entrySort lib.Set

func (fe entrySort) Len() int           { return len(fe) }
func (fe entrySort) Swap(i, j int)      { fe[i], fe[j] = fe[j], fe[i] }
func (fe entrySort) Less(i, j int) bool { return fe[i].N < fe[j].N }

// A local hop over it: the chain reaches the other package at its second step.
type entryView entrySort

// The grpc shape, with the foreign type as the map's value, its key and inside its value.
type setList []map[string]lib.Set
type setPair [2]map[lib.Name]*lib.Entry
type setFeed chan map[string][]lib.Set

func main() {
	s := lib.Set{{K: "c", N: 3}, {K: "a", N: 1}, {K: "b", N: 2}}

	// The sort wrapper shares the base's backing, so sorting it sorts s.
	sort.Sort(entrySort(s))
	fmt.Println(s, s.Total())

	// Slicing keeps the named type, range reads the elements, and the conversions go both ways.
	fe := entrySort(s)
	tail := fe[1:]
	for i, e := range tail {
		fmt.Println(i, e.K, e.N)
	}
	fmt.Println(len(tail), cap(tail), lib.Set(tail).Total())

	// make and append on the wrapper, and the hop over it.
	m := make(entrySort, 1, 4)
	m[0] = lib.Entry{K: "z", N: 26}
	m = append(m, fe[0])
	v := entryView(m)
	fmt.Println(len(v), v[0].K, v[1].K, lib.Set(entrySort(v)).Total())

	list := setList{{"a": s}, nil}
	for i, sets := range list {
		for k, set := range sets {
			fmt.Println(i, k, set.Total())
		}
		fmt.Println(i, len(sets), sets == nil)
	}
	var pair setPair
	pair[1] = map[lib.Name]*lib.Entry{"e": &s[0]}
	for i, entries := range pair {
		fmt.Println(i, len(entries))
	}
	pair[1]["e"].N++
	fmt.Println(s[0].N)
	feed := make(setFeed, 1)
	feed <- map[string][]lib.Set{"b": {s, nil}}
	fmt.Println(len((<-feed)["b"]))
	fmt.Printf("%T %T %T\n", list, pair, feed)
}
