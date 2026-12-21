package main

import (
	"fmt"

	"ForeignGenericPointerEmbed/impl"
)

// Selfer is satisfied through the promoted pointer method of a foreign generic struct.
type Selfer interface {
	Self() *impl.Box[int]
}

// W embeds a foreign generic struct by pointer.
type W struct {
	*impl.Box[int]
}

func main() {
	w := W{&impl.Box[int]{V: 7}}
	var s Selfer = w
	fmt.Println(s.Self().V, s.Self() == w.Box, w.Get())

	n := 5
	h := impl.NewHolder(&n)
	*h.Get() = 6
	fmt.Println(n, h.Self().V == &n)
}
