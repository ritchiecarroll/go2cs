// Review probe: an elided struct literal inside a literal of a generic type, keyed by a field named nil.
package main

import "fmt"

type rec struct{ nil int }

type list[T any] []T

type dict[K comparable, V any] map[K]V

func generic() string {
	nil := 3
	a := list[rec]{rec{nil: nil}}
	b := dict[string, rec]{"k": rec{nil: nil}}
	c := list[*rec]{&rec{nil: nil}}
	return fmt.Sprint(a[0].nil, b["k"].nil, c[0].nil)
}

func main() {
	fmt.Println("01", generic())
}
