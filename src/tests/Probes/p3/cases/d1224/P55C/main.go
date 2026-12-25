// The interface with the hidden method lies in a third package, below a field main cannot name.
package main

import (
	"fmt"

	"P55C/far"
	"P55C/lib"
)

type c1 struct {
	far.Outer
	lib.HoldsTitler
}

type c2 struct {
	far.Open
	lib.HoldsTitler
}

type c3 struct {
	*far.Outer
	lib.Titler
}

type c4 struct{ far.Both }

type c5 struct{ *far.Both }

func main() {
	d, o := lib.Door{N: "d"}, lib.Door{N: "o"}
	ht := lib.HoldsTitler{Titler: d}
	out := far.NewOuter(o)
	v1, v2, v3 := c1{out, ht}, c2{far.Open{Locker: o}, ht}, c3{&out, d}
	b := far.NewBoth(o)
	v4, v5 := c4{b}, c5{&b}
	fmt.Println(1, lib.Use(v1), "|", lib.Use(&v1), "|", lib.UseLocker(v1), "|", lib.UseLocker(out))
	fmt.Println(2, lib.Use(v2), "|", lib.Use(&v2), "|", lib.UseLocker(v2))
	fmt.Println(3, lib.Use(v3), "|", lib.Use(&v3), "|", lib.UseLocker(&v3))
	fmt.Println(4, lib.Use(v4), "|", lib.Use(&v4), "|", lib.Use(b), "|", lib.Use(&b))
	fmt.Println(5, lib.Use(v5), "|", lib.Use(&v5), "|", lib.UseLocker(v5))
	for i, v := range []any{v1, &v1, v2, &v2, v3, &v3, v4, &v4, v5, &v5, out, &out, b, &b} {
		g, ok := v.(lib.Gate)
		l, isLocker := v.(lib.Locker)
		fmt.Print(i, " ", ok, isLocker)
		if ok {
			fmt.Print(" ", lib.Use(g))
		}
		if isLocker {
			fmt.Print(" ", lib.UseLocker(l))
		}
		fmt.Println()
	}
}
