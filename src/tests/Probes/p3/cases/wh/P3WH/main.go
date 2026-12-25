package main

import (
	"fmt"

	"P3WH/lib"
)

func main() {
	for _, s := range lib.Report() {
		fmt.Println(s)
	}
	fmt.Println(lib.MakeInt().Name(), lib.MakeWrap().N, lib.MakeStr())
}
