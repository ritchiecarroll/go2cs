package main

import "fmt"

type Name string
type Names []Name

func main() {
	var v any = append(Names(nil), "c")
	fmt.Printf("%T\n", v)
	_, ok := v.(Names)
	fmt.Println(ok)
	var names Names
	names = append(names, "a", "b")
	fmt.Printf("%T %v\n", names, names)
}
