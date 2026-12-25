package main

import "fmt"

type FN map[string]func(int) struct{ Y int }

func main() { f := FN{"a": func(i int) struct{ Y int } { return struct{ Y int }{i} }}; fmt.Println(f["a"](3)) }
