package main

import "fmt"

type Box[T any] struct{ v T }
type BS = Box[struct{ X int }]

func main() { fmt.Println(BS{struct{ X int }{1}}) }
