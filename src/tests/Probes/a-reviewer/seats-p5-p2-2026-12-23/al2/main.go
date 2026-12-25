// A struct over a POINTER to another package's struct, which embeds an interface through an alias of another name.
package main

import (
	"fmt"

	"al2/lib"
)

type Y struct{ *lib.X }

func main() {
	y := Y{lib.New(6)}
	fmt.Println(y.N(), lib.Call(y))
}
