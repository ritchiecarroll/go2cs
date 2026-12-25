package main

import "fmt"

type structPtr[T any] interface{ *T }

type ListOptions struct {
	Page    int
	PerPage int
}

func addOptions[P structPtr[T], T any](s string, opts P) string {
	if opts == nil {
		return s + " none"
	}
	return fmt.Sprintf("%s %T %+v", s, opts, *opts)
}

func set[P structPtr[T], T any](p P, v T) { *p = v }

func main() {
	fmt.Println(addOptions("a", &ListOptions{Page: 2, PerPage: 30}))
	fmt.Println(addOptions("b", &struct {
		Name string
		N    int
	}{Name: "x", N: 3}))
	var none *ListOptions
	fmt.Println(addOptions("c", none))
	o := struct{ Q string }{"q"}
	fmt.Println(addOptions("d", &o))
	set(&o, struct{ Q string }{"z"})
	n := 4
	set(&n, 9)
	fmt.Println(o.Q, n)
}
