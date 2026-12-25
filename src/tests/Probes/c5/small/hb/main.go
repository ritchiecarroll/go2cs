package main

import "fmt"

type Name string
type Flag bool
type I32 int32

func all(v ...Name) int   { return len(v) }
func two[T any](a, b T) T { return b }

const prefix = "p"

func main() {
	n := 3
	fmt.Println(all("x", ""), all("x", "a"+"b"))
	fmt.Println(two(Name("a"), prefix), two(Flag(true), n > 2))
	fmt.Println(two(I32(1), 1+2))
}
