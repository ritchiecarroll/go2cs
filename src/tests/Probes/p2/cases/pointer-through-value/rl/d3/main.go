package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func pair[T any, E error](v T, e E) (T, error) { fmt.Println(e.Error()); return v, e }

func main() {
	v, e := pair(1, &plain{"a"})
	fmt.Println(v, e, e.(*plain).s)
}
