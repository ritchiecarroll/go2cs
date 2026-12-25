package main

import (
	"example.test/xpkgversion/api/v2"
	. "example.test/xpkgversion/def"
	"example.test/xpkgversion/hold"
	meta "example.test/xpkgversion/meta/v1"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(api.T, *meta.T) map[api.K]meta.K) string {
	return string(fn(api.T{}, &meta.T{N: 2})["x"])
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
