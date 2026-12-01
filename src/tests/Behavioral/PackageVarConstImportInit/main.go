// Package-variable initialization guard: an imported package whose only initializer is a constant
// expression over a constant declared in a later file.
//
// lib's UserAgent is relocated out of its field initializer (its constant is declared in
// version.go, after agent.go), so lib initializes only through its package initialization. main
// has initialization work of its own (started), so it drives the program's initialization, and
// lib must be part of it: Go prints "started lib/1.2 lib/1.2".
package main

import (
	"fmt"

	"PackageVarConstImportInit/lib"
)

var started = stamp()

func stamp() string { return "started" }

func main() {
	fmt.Println(started, lib.UserAgent, lib.Agent())
}
