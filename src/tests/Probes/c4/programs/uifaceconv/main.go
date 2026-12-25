package main

import (
	"example.com/uifaceconv/base"
	"fmt"
)

type S struct{ base.B }
type P struct {
	*base.B
	k int
}
type T struct{ *P }

func main() {
	b := base.Make()
	s, p := S{b}, P{&b, 1}
	t := T{&p}
	var e, f, g base.I = s, p, t
	fmt.Println(e.Err(), f.Err(), g.Err())
}
