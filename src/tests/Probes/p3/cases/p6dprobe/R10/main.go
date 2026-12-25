package main

import "fmt"

type GA[T any] [2]map[string]struct{ V T }

func main() {
	var a GA[int]
	a[0] = map[string]struct{ V int }{"k": {V: 3}}
	fmt.Println(a[0]["k"].V, len(a))
}
