// writer is a sibling package of the program whose `init` must run before the reader's: Go
// initializes an imported package before its importer.
package writer

import "InitImportsInternalPath/store"

// Name keeps the reader's import of this package a named, used import.
var Name = "writer"

func init() {
	store.Log = append(store.Log, "writer-init")
}
