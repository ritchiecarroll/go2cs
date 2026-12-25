package main

import (
	"fmt"
	"ina1/lib"
)

func main() { var m lib.Mreq; arr := [4]byte{1, 2, 3, 4}; m.Addr = arr; fmt.Println(m.Addr[2]) }
