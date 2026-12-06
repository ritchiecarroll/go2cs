package main

import (
	"fmt"

	"TransitiveAliasCapture/lib"
)

func main() {
	name, home, unset := lib.Probe()
	fmt.Println(name, home, unset)
}
