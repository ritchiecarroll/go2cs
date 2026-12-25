package main

import (
	"fmt"

	"w7/lib"
)

// sqlite-cs W7: lib's GoTypeAlias record for Sqlite3_vtab_cursor kept the unresolved dynamic-type marker, and this
// importer copied it into its `global using`, which does not parse (CS1730 and a parse cascade).
func main() {
	var c sqlite3.Sqlite3_vtab_cursor = sqlite3.Open()
	c.FpVtab++
	fmt.Println(c.FpVtab)
}
