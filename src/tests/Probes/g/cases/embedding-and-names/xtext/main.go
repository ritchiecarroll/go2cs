package main

import (
	"fmt"
	"sort"

	"repro/lib"
)

// x/text collate/build: `type entrySort colltab.ContractTrieSet`, a defined type over ANOTHER package's named slice,
// with sort methods that take len and index it.
type foreignSort lib.Set

func (fe foreignSort) Len() int           { return len(fe) }
func (fe foreignSort) Swap(i, j int)      { fe[i], fe[j] = fe[j], fe[i] }
func (fe foreignSort) Less(i, j int) bool { return fe[i].N < fe[j].N }

// Control: the same shape over a SAME-package named slice.
type localSet []lib.Entry

type localSort localSet

func (le localSort) Len() int           { return len(le) }
func (le localSort) Swap(i, j int)      { le[i], le[j] = le[j], le[i] }
func (le localSort) Less(i, j int) bool { return le[i].N < le[j].N }

func main() {
	s := lib.Set{{"c", 3}, {"a", 1}, {"b", 2}}
	sort.Sort(foreignSort(s))
	fmt.Println(s)
	l := localSet{{"z", 9}, {"y", 8}}
	sort.Sort(localSort(l))
	fmt.Println(l)
}
