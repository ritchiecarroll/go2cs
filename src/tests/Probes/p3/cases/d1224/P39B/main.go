package main

import (
	"fmt"

	"P39B/lib"
)

func main() {
	lib.Set(4)
	fmt.Println(1, lib.Get(), lib.Hold("h").Q, lib.Keep(2.5).P, lib.Hold(3).Q+1)
}
