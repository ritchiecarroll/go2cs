package main

import (
	"fmt"
	"unsafe"

	"repro/w2a/lib"
)

// sqlite-cs W2 (S2 x S19): modernc.org/sqlite's vtab.go `type cIndexConstraint = sqlite3.Tsqlite3_index_constraint`, an
// alias of another package's alias of an anonymous struct, where that package's name differs from its directory.
type cIndexConstraint = sqlite3.Tindex_constraint

func main() {
	c := cIndexConstraint{FiColumn: 7, Fop: 2}
	fmt.Println(c.FiColumn, c.Fop, unsafe.Sizeof(c))
}
