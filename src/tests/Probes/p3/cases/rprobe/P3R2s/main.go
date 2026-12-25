package main

import (
	"fmt"

	"go2cs/P3R2s/lib"
)

type ASt[T any] struct{ V T }
type BSt[T any] struct{ V T }

func show(label string, v any) { fmt.Printf("%s %T %v\n", label, v, v) }

func main() {
	show("r1", ASt[int](BSt[int]{V: 5}))
	show("r2", lib.St[int](ASt[int]{V: 6}))
	show("r3", ASt[int](lib.St[int]{V: 7}))
}
