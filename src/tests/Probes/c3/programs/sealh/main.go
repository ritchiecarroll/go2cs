package main

import (
	"fmt"

	"sealh/lib"
)

type G[E any] struct{ lib.T }

type H[E any] struct {
	lib.U
	V E
}

type PG[E any] struct{ *lib.Q }

type VG[E any] struct{ lib.Q }

type D[E any] struct{ G[E] }

type plain struct{ lib.T }

func main() {
	fmt.Println(lib.IsSealed(&G[int]{}), lib.IsSealed(G[int]{}))
	fmt.Println(lib.IsMarked(&H[int]{}), lib.IsMarked(H[int]{}))
	fmt.Println(lib.IsSealed(&PG[int]{&lib.Q{}}), lib.IsSealed(PG[int]{&lib.Q{}}))
	fmt.Println(lib.IsSealed(&VG[int]{}), lib.IsSealed(VG[int]{}))
	fmt.Println(lib.IsSealed(&D[string]{}), lib.IsSealed(D[string]{}))
	fmt.Println(lib.IsSealed(&plain{}), lib.IsSealed(plain{}), lib.IsSealed(new(int)))
}
