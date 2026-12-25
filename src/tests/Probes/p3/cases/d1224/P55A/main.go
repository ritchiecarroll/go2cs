// Structs whose hidden method of another package is empty on purpose, beside ones that hold an interface with it.
package main

import (
	"fmt"

	"P55A/lib"
)

type inner struct{ lib.HoldsSealer }

type wrapQ struct {
	lib.Quiet
	n int
}

type (
	q1 struct{ lib.Quiet }
	q2 struct {
		lib.Quiet
		inner
	}
	q3 struct {
		lib.Quiet
		*lib.Deep
	}
	q4 struct{ *lib.QuietP }
	q5 struct{ wrapQ }
	q6 struct {
		wrapQ
		inner
	}
	q7 struct {
		*lib.QuietP
		inner
	}
	l1 struct{ lib.HoldsSealer }
	l2 struct{ inner }
	l3 struct{ *lib.Deep }
	l4 struct {
		lib.Sealer
		n int
	}
)

func main() {
	d := lib.Loud{N: "d"}
	hs := lib.HoldsSealer{Sealer: d}
	in := inner{hs}
	dp := &lib.Deep{HoldsSealer: hs}
	v1, v2, v3, v4 := q1{}, q2{lib.Quiet{}, in}, q3{lib.Quiet{}, dp}, q4{&lib.QuietP{}}
	v5, v6, v7 := q5{}, q6{wrapQ{}, in}, q7{&lib.QuietP{}, in}
	fmt.Println(1, lib.Seal(v1), lib.Seal(&v1), lib.SealBoth(v1), lib.SealBoth(&v1))
	fmt.Println(2, lib.Seal(v2), lib.Seal(&v2), lib.SealBoth(v2), lib.SealBoth(&v2))
	fmt.Println(3, lib.Seal(v3), lib.Seal(&v3), lib.SealBoth(v3), lib.SealBoth(&v3))
	fmt.Println(4, lib.Seal(v4), lib.Seal(&v4))
	fmt.Println(5, lib.Seal(v5), lib.Seal(&v5), lib.SealBoth(v5), lib.SealBoth(&v5))
	fmt.Println(6, lib.Seal(v6), lib.Seal(&v6), lib.SealBoth(v6), lib.SealBoth(&v6))
	fmt.Println(7, lib.Seal(v7), lib.Seal(&v7))
	w1, w2, w3, w4 := l1{hs}, l2{in}, l3{dp}, l4{d, 1}
	fmt.Println(8, lib.Seal(w1), lib.Seal(&w1))
	fmt.Println(9, lib.Seal(w2), lib.Seal(&w2))
	fmt.Println(10, lib.Seal(w3), lib.Seal(&w3))
	fmt.Println(11, lib.Seal(w4), lib.Seal(&w4))
	for i, v := range []any{v1, &v1, v2, &v2, v3, &v3, v4, &v4, v5, &v5, v6, &v6, v7, &v7, w1, &w1, w2, &w2, w3, &w3, w4, &w4} {
		s, ok := v.(lib.Sealer)
		_, both := v.(lib.Both)
		fmt.Print(i, " ", ok, both, " ")
		if ok {
			fmt.Print(lib.Seal(s))
		}
		fmt.Println()
	}
}
