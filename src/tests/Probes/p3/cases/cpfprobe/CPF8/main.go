package main

import "fmt"

func le[P *[3]int](p P) int         { return len(p) + cap(p) }
func lce[P *[3]int](f func() P) int { return len(f()) + cap(f()) }

func main() {
	a := &[3]int{1, 2, 3}
	calls := 0
	mk := func() *[3]int { calls++; return a }
	mkNil := func() *[3]int { calls++; return nil }
	fmt.Println(le(a), le(nil), lce(mk), calls)
	fmt.Println(lce(mkNil), calls)
}
