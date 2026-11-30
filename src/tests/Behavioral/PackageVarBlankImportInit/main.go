// Package-variable initialization guard: registration through a blank import.
//
// plugin registers itself from a package-level `var _ = registry.Register(...)` and from its
// init. main imports plugin only for that effect and reads the registry through a function,
// so nothing in the program reads plugin's variables. Go still initializes plugin before
// main: both registrations are present, the variable's first.
package main

import (
	"fmt"

	_ "PackageVarBlankImportInit/plugin"
	"PackageVarBlankImportInit/registry"
)

func main() {
	fmt.Println("main start")
	fmt.Println("registered:", registry.Names())
}
