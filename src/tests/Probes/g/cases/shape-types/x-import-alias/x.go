package main

import (
	. "example.test/ximportalias/def"
	"example.test/ximportalias/hold"
	"fmt"
	str "strings"
	tm "time"
)

type impl struct{ calls int }

func (*impl) M(fn func(*str.Builder) tm.Duration, m map[tm.Duration]*str.Reader) string {
	var b str.Builder
	d := fn(&b)
	return fmt.Sprint(b.String(), d, m[d].Len())
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
