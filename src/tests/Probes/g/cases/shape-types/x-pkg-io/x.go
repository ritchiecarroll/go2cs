package main

import (
	"example.test/xpkgio/deep/io"
	. "example.test/xpkgio/def"
	"example.test/xpkgio/hold"
	"fmt"
	sio "io"
	"strings"
)

type impl struct{ calls int }

func (*impl) M(fn func(io.T, sio.Reader) io.K, m map[io.K]sio.Reader) string {
	return string(fn(io.T{N: 1}, strings.NewReader("ab"))) + fmt.Sprint(m["k"] == nil)
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
