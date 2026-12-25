package main

import (
	. "example.test/xownres/def"
	"example.test/xownres/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M() func(k Key) (l Loc, err error) {
	return func(k Key) (Loc, error) { return Loc{len(k)}, nil }
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
