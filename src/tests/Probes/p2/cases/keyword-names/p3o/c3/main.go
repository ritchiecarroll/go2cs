package main

import (
	"fmt"

	"example.com/probe/lib"
)

type x struct {
	lib.Locker
	lib.Titler
}

func main() {
	d := lib.Door{"d"}
	v := x{d, d}
	fmt.Println(lib.Use(v), "|", lib.Use(&v))
}
