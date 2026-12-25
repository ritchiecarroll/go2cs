package main

import (
	"fmt"

	"q2/lib"
)

func main() {
	t := lib.T{}
	var d lib.Decoder = &t
	fmt.Println(d.Decode(), t.Decode())
	_, ok := any(t).(lib.Decoder)
	fmt.Println(ok)
}
