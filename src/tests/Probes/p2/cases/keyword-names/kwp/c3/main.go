package main

import (
	"fmt"

	"example.com/probe/api"
	"example.com/probe/dom"
)

type definition struct{ *dom.Memory }
type byValue struct{ dom.Memory }
type third struct{ definition }
type thirdPointer struct{ *definition }
type other struct{ X int }
type two struct {
	*dom.Memory
	other
}
type gen[T any] struct {
	*dom.Memory
	v T
}

func main() {
	d := &dom.Memory{Data: []byte("x"), Memory: api.Mem{N: 7}}
	def := definition{d}
	for i, m := range []api.Memory{def, &def, byValue{*d}, &byValue{*d}, third{def}, &third{def}, thirdPointer{&def}, two{d, other{1}}, d, *d, gen[int]{d, 1}, &gen[string]{d, ""}} {
		_, ok := any(m).(api.Memory)
		fmt.Println(i, m.Size(), api.Only(m), ok)
	}
}
