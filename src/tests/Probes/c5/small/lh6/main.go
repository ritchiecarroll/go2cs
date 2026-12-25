package main

import "fmt"

type Name string
type Names []Name
type Ints []int64
type Flags []bool
type Fns []func() int

func add(n Names) Names { return append(n, "z") }

func main() {
	fmt.Println(add(nil))
	const c = "k"
	n := make(Names, 0, 4)
	n = append(n, c)
	fmt.Println(n)
}
