package main

import (
	"fmt"

	"pm4/lib"
)

type top struct{ lib.Outer }

func main() {
	t := top{lib.NewOuter()}
	fmt.Println(t.Get())
}
