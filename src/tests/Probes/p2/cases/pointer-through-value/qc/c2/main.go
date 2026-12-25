package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func count[T namer](v T, x any) string {
	if xs, ok := x.([]T); ok {
		return fmt.Sprint(v.Name(), " ", len(xs))
	}
	return "none"
}

func main() { fmt.Println(count(&plain{"a"}, []*plain{{"b"}, {"c"}})) }
