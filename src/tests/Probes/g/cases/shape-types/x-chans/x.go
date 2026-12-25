package main

import (
	. "example.test/xchans/def"
	"example.test/xchans/hold"
	"fmt"
)

type impl struct{ calls int }

func (*impl) M(fn func(<-chan Loc, chan<- Key) chan func(Loc) int) int {
	c := make(chan Loc, 1)
	k := make(chan Key, 1)
	c <- Loc{6}
	f := <-fn(c, k)
	return f(Loc{len(<-k)})
}

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
