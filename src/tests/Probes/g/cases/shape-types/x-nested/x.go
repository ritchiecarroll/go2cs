package main

import (
	. "example.test/xnested/def"
	"example.test/xnested/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(func(map[Key]func(Loc) Key) Loc) map[Key]map[Key]Loc) int {
	return fn(func(m map[Key]func(Loc) Key) Loc { return Loc{len(m["a"](Loc{2}))} })["x"]["y"].N
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
