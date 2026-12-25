package main

import "fmt"

type Name string
type Names []Name

func (n Names) String() string { return fmt.Sprint(len(n), " names") }

func main() {
	fmt.Println(append(Names{"q"}, "c"))
	var v any = append(Names{"q"}, "c")
	_, ok := v.(Names)
	fmt.Println(ok)
}
