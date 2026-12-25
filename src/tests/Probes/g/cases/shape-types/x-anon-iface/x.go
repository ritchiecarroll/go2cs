package main

import (
	. "example.test/xanoniface/def"
	"example.test/xanoniface/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(interface{ Show(Key) string }) string) string { return fn(Loc{3}) }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
