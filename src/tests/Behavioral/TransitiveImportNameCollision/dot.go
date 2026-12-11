package main

import (
	"fmt"

	. "TransitiveImportNameCollision/forked/reflect"
)

// A file that dot-imports the fork binds no name for it, but still has the standard package's name in scope.
func dotControl() {
	e := Equalities{}
	q := Eqs{3: 4}
	fmt.Println("dot control:", e.Add(1).Len(), q.Sum())
}
