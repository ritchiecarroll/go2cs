package main

import (
	"fmt"
	"ina6/lib"
)

type P struct {
	ID   lib.GUID
	name string
}

func main() {
	var p P
	func() { defer func() { fmt.Println(recover()) }(); fmt.Println(p.ID.Data4[:2]) }()
}
