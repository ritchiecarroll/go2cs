package main

import (
	. "example.test/xownmap/def"
	"example.test/xownmap/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(m map[Key]Loc) int { return m["a"].N }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
