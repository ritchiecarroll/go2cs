package main

import "fmt"

// A var initializer in a second file of the package: its literal's locals are declared in this file, so the
// declaration that holds them is this file's, not main.go's.
var second = func() string {
	var err error
	var m map[string]int
	setErr(&err)
	makeMap(&m)
	return fmt.Sprint(err, " ", m)
}
