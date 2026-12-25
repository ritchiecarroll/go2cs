package main

import "fmt"

type Name string
type Names []Name
type Ints []int64
type Flags []bool
type Fns []func() int

func main() {
	i := Ints{}
	i = append(i, 1+2)
	fmt.Println(i)
	n := append(Ints(nil), 5)
	fmt.Printf("%T\n", n)
}
