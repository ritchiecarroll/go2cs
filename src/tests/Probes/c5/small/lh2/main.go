package main

import "fmt"

type Name string
type Names []Name
type Ints []int64
type Flags []bool
type Fns []func() int

func main() {
	var names Names
	names = append(names, "a", "b")
	fmt.Printf("%T %v\n", names, names)
}
