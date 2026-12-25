package main

import (
	"fmt"
	"reflect"
)

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func reg[T namer](v T, m map[string]any) {
	m[v.Name()] = v
	fmt.Println(reflect.TypeOf(&v).Elem(), reflect.TypeOf(v), reflect.TypeOf([]T{v}))
}

func main() { m := map[string]any{}; reg(&plain{"a"}, m); fmt.Println(m["a"].(*plain).s) }
