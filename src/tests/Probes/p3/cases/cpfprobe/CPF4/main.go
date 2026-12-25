package main

import "fmt"

type Arr *[3]int

func l[P ~*[3]int](p P) int           { return len(p) }
func c[P ~*[3]int](p P) int           { return cap(p) }
func lc[P ~*[3]int](f func() P) int   { return len(f()) }
func cc[P ~*[3]int](f func() P) int   { return cap(f()) }
func le[P *[3]int](p P) int           { return len(p) + cap(p) }
func lce[P *[3]int](f func() P) int   { return len(f()) + cap(f()) }
func ld[P ~*[3]int](p P) int          { return len(*p) }

func main() {
	a := &[3]int{1, 2, 3}
	calls := 0
	mk := func() Arr { calls++; return Arr(a) }
	mkNil := func() Arr { calls++; return nil }
	mkE := func() *[3]int { calls++; return nil }
	fmt.Println(l(Arr(a)), c(a), l(Arr(nil)), lc(mk), cc(mk), le(a), ld(a), calls)
	fmt.Println(lc(mkNil), cc(mkNil), lce(mkE), calls)
}
