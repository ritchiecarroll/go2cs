package main

import "fmt"

type Name string
type Names []Name
type Ints []int64
type Flags []bool
type Fns []func() int

func main() {
	x := 3
	f := Flags{}
	f = append(f, x > 2)
	fmt.Println(f)
}
