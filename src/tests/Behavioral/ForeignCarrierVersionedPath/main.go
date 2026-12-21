// A struct field typed by another package's interface-defined type records that type's
// descriptor carrier. The declaring package's import path ends in "inf.v0" while the
// package is named inf, so the carrier must be spelled from the class the package is
// emitted in (inf_package), not from the path (inf_package.v0_package). The reflect
// reads below check the runtime name and package path against Go as well.
package main

import (
	"fmt"
	"reflect"

	inf "ForeignCarrierVersionedPath/inf.v0"
)

type S struct {
	R    inf.Rounder
	name string
}

func main() {
	s := S{R: inf.Half{N: 7}, name: "s"}
	fmt.Println(s.name, s.R.Round())

	f := reflect.TypeOf(s).Field(0)
	fmt.Println(f.Name, f.Type.Name(), f.Type.PkgPath(), f.Type.String(), f.Type.Kind())
}
