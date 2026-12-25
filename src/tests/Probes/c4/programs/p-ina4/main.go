package main

import (
	"fmt"
	"ina4/lib"
)

type P struct {
	ID   lib.GUID
	name string
}

func main() {
	var p P
	p.ID.Data4[1] = 7
	var d [8]byte
	copy(d[:], p.ID.Data4[:])
	s := d[:2]
	fmt.Println(s)
}
