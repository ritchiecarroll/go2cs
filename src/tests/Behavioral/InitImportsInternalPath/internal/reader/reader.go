// reader is the package under `internal/`: its namespace carries the keyword-escaped `@internal`
// segment, and its named import of writer, a package that initializes, gives its `ᴛᴛinit` the
// `[GoInitImports]` attribute whose generated source is under test.
package reader

import (
	"strings"

	"InitImportsInternalPath/store"
	"InitImportsInternalPath/writer"
)

var captured string

func init() {
	store.Log = append(store.Log, "reader-init")
	captured = strings.Join(store.Log, " -> ")
}

// Describe keeps the writer import used; it is called only after the capture.
func Describe() string {
	return "reader imports " + writer.Name
}

// Captured returns the initialization order this package's `init` observed.
func Captured() string {
	return captured
}
