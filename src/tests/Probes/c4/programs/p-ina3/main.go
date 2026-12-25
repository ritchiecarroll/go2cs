package main

import (
	"fmt"
	"ina3/lib"
)

type P struct {
	ID   lib.GUID
	name string
}

func main() {
	var p P
	p.ID.Data4[1] = 7
	d := p.ID.Data4
	s := d[:2]
	fmt.Println(s)
	func() { d := p.ID.Data4; d[0] = 9; fmt.Println(d[:2], p.ID.Data4[0]) }()
}
