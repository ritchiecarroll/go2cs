package main

import (
	. "example.test/xowniface/def"
	"example.test/xowniface/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(Shower) string, m map[Shower]int) string {
	return fn(Loc{1}) + fmt.Sprint(m[Loc{2}])
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
