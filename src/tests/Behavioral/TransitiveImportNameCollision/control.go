package main

import (
	"fmt"
	goreflect "reflect"

	"TransitiveImportNameCollision/forked/reflect"
)

// A file that imports the standard package itself, under another name, spells its types through that name.
func importedControl() {
	e := reflect.Equalities{goreflect.TypeOf(0): goreflect.ValueOf(0)}
	fmt.Println("imported control:", e.Len())
}
