package main

import "fmt"

type cat struct{}

func (cat) Name() string { return "cat" }

// The unnamed struct and interface below stand in this function first, and then as fields of the unnamed structs in tables.go.
func inLiterals() {
	fmt.Printf("%T\n", struct{ X int }{10})

	var n interface{ Name() string } = cat{}
	fmt.Println(n.Name())

	for _, e := range entries {
		fmt.Printf("%s %T %v\n", e.name, e.val, e.val)
	}

	v := entries[0].val.(struct{ A struct{ X int } })
	v.A = struct{ X int }{4}
	fmt.Println(v, v.A == struct{ X int }{4})
}
