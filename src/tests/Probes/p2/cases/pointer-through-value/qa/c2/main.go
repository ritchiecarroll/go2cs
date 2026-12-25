package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func kind[T namer](v T, x any) string {
	switch y := x.(type) {
	case *T:
		return "pointer " + (*y).Name()
	case []T:
		return fmt.Sprint("slice ", len(y))
	case int:
		return "int"
	}
	return "other " + v.Name()
}

func main() {
	fmt.Println(kind(&plain{"a"}, 3))
	fmt.Println(kind(&plain{"a"}, "s"))
}
