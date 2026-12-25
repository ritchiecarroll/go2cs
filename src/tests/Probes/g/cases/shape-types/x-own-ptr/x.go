package main

import (
	. "example.test/xownptr/def"
	"example.test/xownptr/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(*Loc) **Loc) int { l := &Loc{5}; return (*fn(l)).N }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
