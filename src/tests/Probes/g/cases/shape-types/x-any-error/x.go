package main

import (
	. "example.test/xanyerror/def"
	"example.test/xanyerror/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(any, error) map[any]error, u func(uintptr, rune, byte, complex128) string) string {
	return fmt.Sprint(fn(1, nil)[1]) + u(1, 2, 3, 4i)
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
