package main

import (
	"fmt"

	"example.com/probe/lib"
)

type k struct{ *lib.HoldsAsks[int] }

func main() {
	ha := lib.HoldsAsks[int]{Asks: lib.Asker[int]{N: "a"}}
	vk := k{&ha}
	fmt.Println(lib.Ask[int](vk, 1), "|", lib.Ask[int](&vk, 1))
}
