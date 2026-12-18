package main

import (
	"fmt"

	"TypeArgumentImportPath/lib"
)

type Plain[T any] struct{ V T }

func main() {
	fmt.Printf("%T\n", Plain[*lib.Item]{})
	fmt.Printf("%T\n", Plain[[]lib.Item]{})
	fmt.Printf("%T\n", Plain[map[string]*lib.Item]{})
	fmt.Printf("%T\n", Plain[chan lib.Item]{})
	fmt.Printf("%T\n", Plain[func(*lib.Item) string]{})
	fmt.Printf("%T\n", Plain[[2]lib.Item]{V: [2]lib.Item{{N: 1}, {N: 2}}})
	fmt.Printf("%T\n", Plain[[]Plain[*lib.Item]]{})
	fmt.Printf("%T\n", Plain[struct{ X lib.Item }]{})
	fmt.Printf("%T\n", lib.Pair[lib.Item, *lib.Item]{})
	fmt.Printf("%T\n", lib.Pair[[]lib.Item, int]{})
	fmt.Printf("%T\n", Plain[lib.Item]{})
	fmt.Printf("%T %T\n", []lib.Item{}, &lib.Item{})
}
