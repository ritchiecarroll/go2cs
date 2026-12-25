package main

import (
	"fmt"

	"nla/a"
	"nla/b"
)

type RtAttr struct {
	a.RtAttr
	Data []byte
}

func main() {
	x := &a.RtAttr{Len: 1, Type: 2}
	m := b.Msg{Attr: b.RtAttr(*x)}
	r := RtAttr{RtAttr: a.RtAttr(m.Attr)}
	fmt.Println(m, r)
}
