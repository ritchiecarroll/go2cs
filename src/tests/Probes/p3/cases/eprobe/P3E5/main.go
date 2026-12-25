package main

import (
	"fmt"

	. "P3E5/impl"
)

type Getter interface{ Get() int }
type Setter interface{ Set(int) }
type Valer interface{ Val() int }

type DP struct{ *Plain } // a dot-imported struct, pointer
type DV struct{ Plain }  // a dot-imported struct, value

func main() {
	dp := DP{&Plain{N: 1}}
	var s Setter = dp
	var g Getter = dp
	var v Valer = dp
	s.Set(31)
	fmt.Println("DP", g.Get(), v.Val(), dp.N)

	dv := &DV{}
	var s2 Setter = dv
	var v2 Valer = *dv
	s2.Set(32)
	var v2p Valer = dv
	fmt.Println("DV", v2.Val(), v2p.Val(), dv.Get())
}
