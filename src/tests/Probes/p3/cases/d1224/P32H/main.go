package main

import (
	"fmt"

	"P32H/lib"
)

type gen1[T any] struct {
	lib.G1
	v T
}

type gen2[T any] struct {
	lib.G2
	v T
}

type gen3[T any] struct {
	lib.G3
	v T
}

type ptr struct{ *lib.Holds }

func main() {
	d := lib.Door{N: "d"}
	g1 := gen1[int]{d, 1}
	fmt.Println(1, lib.Use1(g1), "|", lib.Use1(&g1))
	g2 := gen2[int]{d, 1}
	fmt.Println(2, lib.Use2(g2), "|", lib.Use2(&g2))
	g3 := gen3[int]{d, 1}
	fmt.Println(3, lib.Use3(g3), "|", lib.Use3(&g3))
	p := ptr{&lib.Holds{G1: d}}
	fmt.Println(4, lib.Use1(p), "|", lib.Use1(&p))
}
