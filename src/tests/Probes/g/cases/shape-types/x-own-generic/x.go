package main

import (
	. "example.test/xowngeneric/def"
	"example.test/xowngeneric/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(Box[Loc]) Box[map[Key]int]) int { return fn(Box[Loc]{Loc{2}}).V["k"] }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
