package main

import "fmt"

type Mode struct{ s string }

func show[T any, P interface{ *T }](p P) string { return fmt.Sprint(*p) }

func z[T any, P interface{ *T }](v *T) (bool, string) {
	q := P(v)
	r := P(v)
	s := show(q)
	var x any = q
	back := x.(P)
	return q == r && back == q, s
}

func main() {
	m := Mode{"m"}
	fmt.Println(z(&m))
}
