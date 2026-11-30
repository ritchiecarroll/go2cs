// Package-variable initialization guard: a package variable opens a driver that a blank import
// registered.
//
// Go initializes the blank-imported driver (its init registers "d") before any variable of
// this package, so conn finds it. zlabel.go also holds a variable that reads a later one,
// which makes the converter order this package's variables explicitly.
package main

import (
	"fmt"

	_ "PackageVarDriverInit/driver"
	"PackageVarDriverInit/registry"
)

var conn = registry.Open("d")

func main() { fmt.Println(conn, label) }
