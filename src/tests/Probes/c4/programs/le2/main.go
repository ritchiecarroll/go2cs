package main

import (
	"fmt"

	"example.com/le2/lib"
)

func main() {
	p, q := &lib.R.A[1], &lib.S[1].A[1]
	r := &lib.G[1].A[1]
	*p, *q, *r = 1, 2, 3
	fmt.Println(lib.R, lib.S, lib.G)
}
