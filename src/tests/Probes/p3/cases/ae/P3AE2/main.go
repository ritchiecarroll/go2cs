package main

import "fmt"

type Ints []int
type Names []string

func show(v any) { fmt.Printf("%T %v\n", v, v) }

func main() {
	var ints Ints
	fmt.Println(len(append(ints, 1+2)), append(ints, 1<<4))
	show(append(ints, 1+2))
	var names Names
	show(append(names, "c"))
	fmt.Println(len(append(names, "c")), append(names, "d")[0])
	for _, v := range append(ints, 5+6) {
		fmt.Println(v)
	}
}
