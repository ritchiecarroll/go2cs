package main

import (
	. "example.test/xarrays/def"
	"example.test/xarrays/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func([2]Loc) [3][]Loc, m map[[2]int]Loc) int {
	return fn([2]Loc{{1}, {2}})[1][0].N + m[[2]int{1, 2}].N
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
