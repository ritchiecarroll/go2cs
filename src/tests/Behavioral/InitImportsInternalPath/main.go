// Cross-package initialization-order guard for a package under an `internal/` path.
//
// A Go `internal` directory is a C# keyword, so the converter escapes it: the package below lives
// in namespace `go.InitImportsInternalPath.@internal`. When that package imports another package
// of the program that initializes, the converter marks its `ᴛᴛinit` with `[GoInitImports(...)]`,
// and go2cs-gen's InitImportsGenerator writes the `ᴛᴛinitImports` it calls. The generator named
// that source after the class's display string, `@` included, and Roslyn refuses an `@` in a
// source's hint name (CS8785); the build then died on the missing `ᴛᴛinitImports` (CS0103).
//
//	store            holds the log and initializes nothing of its own
//	writer           its `init` appends to store.Log
//	internal/reader  its `init` appends to store.Log and CAPTURES it; imports writer by name
//	main             touches only internal/reader
//
// Go prints the writer's entry before the reader's, and the reader's capture holds both. The
// reader is reached from a function body, never a package-level variable, so nothing but the
// generated import hook can run the writer's `init` first.
package main

import (
	"fmt"

	"InitImportsInternalPath/internal/reader"
)

func main() {
	fmt.Println(reader.Captured())
	fmt.Println(reader.Describe())
}
