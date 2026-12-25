package main

import (
	. "example.test/xownalias/def"
	"example.test/xownalias/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn FA, m MA) int { return fn(A{2})["z"].N + len(m) }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
