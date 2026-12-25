package main

import "fmt"

type Name string
type Names []Name
type Ints []int64
type Flags []bool
type Fns []func() int

func main() {
	var v any = append(Names(nil), "c")
	fmt.Printf("%T\n", v)
	_, ok := v.(Names)
	fmt.Println(ok)
	n := append(Names(nil), "d")
	fmt.Printf("%T\n", n)
}
