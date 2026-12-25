package main

import (
	. "example.test/xpkgdash/def"
	"example.test/xpkgdash/hold"
	"example.test/xpkgdash/my-lib.go"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(...*lib.T) map[lib.K]lib.E) int { return len(fn(&lib.T{}, nil)) }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
