package main

import (
	. "example.test/xshadowmethod/def"
	"example.test/xshadowmethod/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(Name) Data, m map[Data]Name) int { return fn(Name{Data{3}}).M() + m[Data{1}].N }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
