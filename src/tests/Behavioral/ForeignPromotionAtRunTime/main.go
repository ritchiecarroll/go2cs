// A library asserts its own unexported methods of values whose types embed the library's structs. Only Go's rule for promoted methods says
// which value has one: go2cs writes no forwarder for such a method, and golib looks for it when the program runs.
package main

import (
	"fmt"

	"ForeignPromotionAtRunTime/forms"
	"ForeignPromotionAtRunTime/trees"
)

func main() {
	fmt.Println("forms")
	forms.Run()
	fmt.Println("trees")
	trees.Run()
}
