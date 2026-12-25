package main

import "fmt"

type Flags []bool
type Ints []int64
type Fns []func() int

func main() {
	x := 3
	f := Flags{}
	f = append(f, x > 2)
	i := Ints{}
	i = append(i, 1+2)
	n := append(Ints(nil), 5)
	fmt.Printf("%v %v %T\n", f, i, n)
	var fns Fns
	fns = append(fns, func() int { return 1 })
	fmt.Println(fns[0]())
}
