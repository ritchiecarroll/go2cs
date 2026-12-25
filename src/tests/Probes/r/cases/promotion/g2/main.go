package main

import (
	"fmt"

	"g2/lib"
)

type in struct{ lib.Box }
type inV struct{ lib.Val }
type inG[T any] struct {
	lib.Box
	v T
}

type N1 struct {
	lib.Box
	in
}
type G1[T any] struct {
	lib.Box
	in
	v T
}
type G2[T any] struct {
	lib.Val
	inV
	v T
}
type G3[T any] struct {
	in
	lib.Box
	v T
}
type G4[T any] struct {
	lib.Box
	inG[int]
	v T
}
type N4 struct {
	lib.Box
	inG[int]
}

func main() {
	n1, g1, g2, g3, g4, n4 := N1{}, G1[int]{}, G2[int]{}, G3[int]{}, G4[string]{}, N4{}
	n1.Box.S, g1.Box.S, g2.Val.S, g3.Box.S, g4.Box.S, n4.Box.S = "1", "2", "3", "4", "5", "6"
	fmt.Println(n1.Decode(), g1.Decode(), g2.Decode(), g3.Decode(), g4.Decode(), n4.Decode())
	fmt.Println(lib.Is(n1), lib.Is(&n1), lib.Is(g1), lib.Is(&g1), lib.Is(g2), lib.Is(&g2), lib.Is(&g3), lib.Is(&g4), lib.Is(&n4))
	fmt.Println(any(&g1).(lib.Decoder).Decode(), any(&g3).(lib.Decoder).Decode())
}
