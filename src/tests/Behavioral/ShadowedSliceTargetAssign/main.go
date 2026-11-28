// ShadowedSliceTargetAssign guards a shadow-renamed variable at the root of an assignment TARGET whose chain passes
// through a SLICE expression -- `s[:4][3].n = 7`, a re-used buffer written past its length (the cgo p3 program's
// slicecolscap). The inner `s` is renamed `sΔ1` because it shadows an outer `s`, and the `=` case's descent of the
// target chain had no slice arm, so the target kept the raw `s` and wrote the OUTER slice: a silent wrong bind,
// since the outer `s` is in scope and has the capacity. The descent now visits a slice in the LHS chain. The
// output is the proof: the writes land in the inner slices and the outer ones stay zero. A shadowed bound, `s[:k]`,
// takes the inner k. Verified vs Go.
package main

import "fmt"

type rec struct{ n int }

func main() {
	s := make([]rec, 2, 4)
	a := [3]rec{}
	k := 0
	{
		s := make([]rec, 3, 4)
		k := 2
		s[:4][3].n = 7      // past the length, inside the capacity
		s[1].n = 5          // the control: no slice in the chain
		s[1:][0].n++        // ++ through a slice
		s[0:4:4][2].n += 40 // a full slice expression
		s[:k][0].n = 1      // a shadowed bound: the inner k
		fmt.Println("inner s:", s[:4][3].n, s[1].n, s[2].n, s[0].n, k)

		a := [3]rec{}
		a[:][1].n = 9 // an array sliced in the chain
		fmt.Println("inner a:", a[1].n)
	}
	fmt.Println("outer s:", s[:4][3].n, s[1].n, s[:4][2].n, s[0].n, k)
	fmt.Println("outer a:", a[1].n)
}
