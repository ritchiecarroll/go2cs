package main

import (
	"fmt"

	"ForeignUnnamedStructInterface/lib"
)

// hidden takes the address of a field of another package's unnamed struct where a variable is named as the first part of the
// module path. `p := &lib.One.Box` is written so in a module whose path starts with p, and `example := &c.Box` in one of
// example.com. The C# name of the struct's type starts with that part, and the variable hides it.
func hidden() {
	c := lib.Cases[0]
	ForeignUnnamedStructInterface := &c.Box
	ForeignUnnamedStructInterface.Add(1)
	inc(&c.Box)
	second, all := &c.Arr[1], &c.Arr
	*second = 7
	all[0] = 8
	fmt.Println("hidden by its own variable", ForeignUnnamedStructInterface.N, c.Box.N, c.Arr, lib.Cases[0].Arr)

	h := lib.NewHeld()
	hiddenByParameter(3, h)
	for ForeignUnnamedStructInterface := range 2 {
		h.Part.In.Add(ForeignUnnamedStructInterface)
		inc(&h.Ptr.In)
	}
	add := func(ForeignUnnamedStructInterface int) { h.Ptr.In.Add(ForeignUnnamedStructInterface) }
	add(4)
	fmt.Println("hidden by a loop's and a func literal's", h.Part.In.N, h.Ptr.In.N)
}

func hiddenByParameter(ForeignUnnamedStructInterface int, h *lib.Held) {
	part := h.Part
	p := &part.In
	p.Add(ForeignUnnamedStructInterface)
	get := h.Part.In.Get
	defer h.Part.In.Add(ForeignUnnamedStructInterface)
	fmt.Println("hidden by a parameter", part.In.N, get())
}
