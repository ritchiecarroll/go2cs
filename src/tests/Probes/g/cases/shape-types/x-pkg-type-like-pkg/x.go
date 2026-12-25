package main

import (
	. "example.test/xpkgtypelikepkg/def"
	"example.test/xpkgtypelikepkg/hold"
	"example.test/xpkgtypelikepkg/store"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(store.Store) map[Store]store.Store) int {
	return fn(store.Store{N: 3})[Store{1}].N
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
