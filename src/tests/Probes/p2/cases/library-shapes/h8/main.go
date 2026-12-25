package main

import (
	"fmt"

	"example.com/probe/ref"
)

type Adapter = ref.TypeAdapter

type plain struct{}

func (plain) NativeToValue(v any) string { return fmt.Sprint("v", v) }

type baseList struct {
	Adapter
	size int
}

type mutableList struct {
	*baseList
	values []int
}

func use(a ref.TypeAdapter) string { return a.NativeToValue(3) }

func main() {
	m := &mutableList{baseList: &baseList{Adapter: plain{}, size: 1}}
	fmt.Println(use(m), use(*m), m.NativeToValue(4))
}
