package main

import (
	. "example.test/xiter/def"
	"example.test/xiter/hold"
	"fmt"
	"iter"
	"maps"
)

type impl struct{ calls int }

func (*impl) M(m map[Key]Loc) iter.Seq2[Key, Loc] { return maps.All(m) }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
