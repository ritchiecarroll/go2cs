package main

import "fmt"

type rec struct{ nil int }
type list[T any] []T

func main() {
	nil := 3
	fmt.Println(list[rec]{rec{nil: nil}}, list[*rec]{&rec{nil: nil}}[0].nil)
}
