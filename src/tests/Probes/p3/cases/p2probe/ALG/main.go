// P3 probe G: the class B shape called through a parenthesized selector.
package main

import (
	"fmt"
	"time"

	"PromotedPointerEmbedUnexportedTail/lib"
)

type ptrInHolder struct{ *lib.PtrIn }

func main() {
	pi := ptrInHolder{lib.NewPtrIn()}
	pi.Bump()
	d := (pi.Read)()
	fmt.Println(d)
	defer (pi.Show)()
	go (pi.Show)()
	time.Sleep(100 * time.Millisecond)
	pi.Bump()
}
