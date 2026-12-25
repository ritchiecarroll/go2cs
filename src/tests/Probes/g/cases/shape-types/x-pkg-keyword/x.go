package main

import (
	"example.test/xpkgkeyword/base"
	. "example.test/xpkgkeyword/def"
	"example.test/xpkgkeyword/hold"
	"example.test/xpkgkeyword/internal/event"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(base.T, event.T) map[event.K]base.AL) int {
	return fn(base.T{N: 4}, event.T{N: 5})["e"].N
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
