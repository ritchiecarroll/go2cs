package main

import (
	"bbi/lib"
	"fmt"
)

type Sealer interface{ seal() string }
type BB interface {
	lib.A
	Sealer
}

func main() {
	var b BB
	fmt.Println(b == nil)
}
