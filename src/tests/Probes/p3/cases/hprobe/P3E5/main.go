// Review probe: an exported generic function of an imported package builds elements at their zero.
package main

import (
	"fmt"

	"go2cs/P3E5/lib"
)

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func main() {
	show("01 the package's own calls", func() any { a, b, c := lib.Own(); return fmt.Sprint(a, b, c) })
	show("02 Make from the importer, an array", func() any { return lib.Make[[3]int](2) })
	show("03 Make from the importer, ints", func() any { return lib.Make[int](2) })
	show("04 Arr from the importer", func() any { return lib.Arr[[3]int]() })
	show("05 an exported function that passes on to an unexported one", func() any { return lib.Through[[3]int](1) })
	show("06 the same, ints", func() any { return lib.Through[int](1) })
}
