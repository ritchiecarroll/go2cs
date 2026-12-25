package main

import (
	"fmt"

	"example.com/pb/lib"
)

type PX (lib.ID[int])

type PC (lib.Plain)

type PN (lib.Name)

type PL (int)

type PP (lib.Pair)

type PG[T any] (lib.ID[T])

type PS ([]int)

func main() {
	fmt.Println(PX(3), int(PX(3))+1, PC(4), PN("n"), len(PN("ab")), PL(5), PP{A: 6}.A, PG[string](7), len(PS{1, 2}))
}
