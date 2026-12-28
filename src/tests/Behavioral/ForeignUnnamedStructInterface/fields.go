package main

import (
	"fmt"

	"ForeignUnnamedStructInterface/lib"
)

func bump(p *int) { *p += 10 }

func inc(b *lib.Box) { b.N++ }

// fields takes the address of a field of another package's unnamed struct, written with & and by a pointer method: of a range
// variable, as every table of cases is read, a copy, a pointer, an element, a package variable and a field.
func fields() {
	for _, tc := range lib.Cases {
		tc.Box.Add(1)
		inc(&tc.Box)
		bump(&tc.Box.N)
		bump(&tc.Arr[1])
		get := tc.Box.Get
		tc.Box.Add(1)
		fmt.Println("range", tc.Box.Get(), tc.Text, tc.Arr, get())
	}
	fmt.Println("the cases stay", lib.Cases[0].Box.Get())

	c := lib.Cases[1]
	c.Box.Add(5)
	p := &c
	p.Box.Add(1)
	inc(&p.Box)
	lib.Cases[1].Box.Add(3)
	inc(&lib.Cases[1].Box)
	fmt.Println("copy and element", c.Box.N, lib.Cases[1].Box.N)

	lib.One.Box.Add(2)
	one := lib.One
	one.Box.Add(1)
	fmt.Println("package variable", lib.One.Box.N, one.Box.N)

	h := lib.NewHeld()
	part := h.Part
	part.In.Add(1)
	inc(&part.In)
	h.Part.In.Add(10)
	inc(&h.Part.In)
	h.Ptr.In.Add(1)
	inc(&h.Ptr.In)
	q := h.Ptr
	q.In.Add(1)
	func() { part.In.Add(100) }()
	fmt.Println("fields", part.In.N, h.Part.In.N, h.Ptr.In.N, q.In.N)
}
