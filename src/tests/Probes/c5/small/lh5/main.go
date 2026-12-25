package main

import "fmt"

type Name string
type Names []Name
type Ints []int64
type Flags []bool
type Fns []func() int

func main() {
	var fns Fns
	fns = append(fns, func() int { return 1 })
	fmt.Println(fns[0]())
}
