package main

import "fmt"

type Stringish interface{ ~int | ~string }

type ID int

func Twice[T Stringish](x T) T { return x + x }

func main() {
	fmt.Println(Twice(ID(2)), Twice("ab"), Twice(3))
}
