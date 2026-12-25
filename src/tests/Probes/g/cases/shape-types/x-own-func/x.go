package main

import (
	. "example.test/xownfunc/def"
	"example.test/xownfunc/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(Loc) error) error { return fn(Loc{3}) }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
