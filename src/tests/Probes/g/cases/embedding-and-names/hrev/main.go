package main

import (
	"fmt"
	"hrev/lib"
)

type Y lib.Outer

func (y Y) Hits() int { return y.Own * 100 }

type Z lib.Amb

func (z Z) N() int { return 7 }

func main() {
	y := Y{Counter: &lib.Counter{Hits: 4}, Own: 2}
	fmt.Println("foreign shadow", y.Hits(), y.Counter.Hits)
	p := &y.Counter.Hits
	*p = 9
	fmt.Println("box", y.Counter.Hits, &y.Counter.Hits == p)
	z := Z{K: 1}
	z.A.N = 3
	fmt.Println("ambiguous promoted, method wins", z.N(), z.A.N, z.B.N)
}
