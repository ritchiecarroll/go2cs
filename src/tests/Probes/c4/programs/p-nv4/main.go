package main

import "fmt"

type list[T any] []T
type rec struct{ nil int }

func f() {
	var nil *int
	fmt.Println(nil == nil)
	fmt.Println(list[rec]{0: {nil: 1}}[0].nil)
	fmt.Println(list[rec]{rec{nil: 1}}[0].nil)
}
func main() { f() }
