package main

import (
	. "example.test/xowngenalias/def"
	"example.test/xowngenalias/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(GA[Loc]) int) int { return fn(GA[Loc]{"k": {7}}) }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
