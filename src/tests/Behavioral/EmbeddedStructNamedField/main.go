package main

import (
	"fmt"

	"EmbeddedStructNamedField/fieldlib"
)

// A struct type named field, embedded by value and by pointer; its fields are read and written through the
// embedding struct (promoted), in this package and in fieldlib.

type field struct {
	name string
	idx  []int
}

type decodingField struct {
	field
	typInfo *int
}

type pointerField struct {
	*field
	tag string
}

func main() {
	d := decodingField{field: field{name: "a", idx: []int{2, 3}}}
	d.name += "b"
	d.idx[0] = 7
	fmt.Println(d.name, d.idx, d.typInfo == nil)

	p := pointerField{field: &field{name: "p"}, tag: "t"}
	p.name += "q"
	p.idx = append(p.idx, 9)
	fmt.Println(p.name, p.idx, p.tag, p.field.name)

	fmt.Println(fieldlib.NewEncoding("x").Describe())
	fmt.Println(fieldlib.NewDecoding("y").Name())
}
