package main

import "fmt"

func a() any { return struct{ X int }{1} }
func b() any { return struct{ X int }{1} }
func main()  { fmt.Println(a() == b(), len(map[any]int{a(): 1, b(): 2})) }
