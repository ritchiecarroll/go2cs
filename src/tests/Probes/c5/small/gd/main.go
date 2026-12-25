package main

import "fmt"

type C chan int
type C3 C

func main() { c := make(C3, 2); fmt.Println(cap(c)) }
