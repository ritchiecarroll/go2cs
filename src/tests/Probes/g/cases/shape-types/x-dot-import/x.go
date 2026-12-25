package main

import (
	. "example.test/xdotimport/def"
	"example.test/xdotimport/hold"
	"fmt"
	. "time"
)

type impl struct{ calls int }

func (*impl) M(fn func(Duration) Month, m map[Month]Duration) string {
	return fmt.Sprint(fn(Second), m[May])
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
