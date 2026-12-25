package main

import (
	. "example.test/xownfunctype/def"
	"example.test/xownfunctype/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(F, MF) F) bool { return fn(nil, nil) == nil }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
