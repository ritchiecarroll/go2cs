// A struct over another package's struct, which embeds an unnamed interface through an alias.
package main

import (
	"fmt"

	"al3/lib"
)

type Y struct{ lib.X }

func main() {
	y := Y{lib.New(5)}
	fmt.Println(y.N(), lib.Call(y))
}
