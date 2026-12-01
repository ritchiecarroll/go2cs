package main

import "fmt"

type Mode struct{ s string }

func r[T any, P interface{ *T }](n int, p P) string {
	if n == 0 {
		return fmt.Sprint(*p)
	}
	f := func() string { return r[T, P](n-1, p) }
	g := func() string { return r(n-1, p) }
	return f() + g()
}

func main() {
	m := Mode{"m"}
	fmt.Println(r(1, &m))
}
