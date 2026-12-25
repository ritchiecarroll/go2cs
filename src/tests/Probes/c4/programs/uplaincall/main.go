package main

import (
	"example.com/uplaincall/base"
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
	fmt.Println(s.Error(), p.Error(), t.Error())
}
