// A library asserts its own unexported methods of values whose types embed the library's structs. Only Go's rule for promoted methods says
// which value has one: go2cs writes no forwarder for such a method, and golib looks for it when the program runs.
package main

import (
	"fmt"

	"ForeignPromotionAtRunTime/forms"
	"ForeignPromotionAtRunTime/tail"
	"ForeignPromotionAtRunTime/trees"
	"ForeignPromotionAtRunTime/whose"
)

func main() {
	fmt.Println("forms")
	forms.Run()
	fmt.Println("trees")
	trees.Run()
	fmt.Println("whose")
	whose.Run()
	fmt.Println("tail")
	tail.Run()
}
