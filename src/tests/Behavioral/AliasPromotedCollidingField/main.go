package main

import (
	"fmt"

	"go2cs/AliasPromotedCollidingField/lib"
)

// Buffer reaches lib.Buffer through an ALIAS. A promoted method through the colliding embedded
// field must spell the renamed field's accessor, as the declaring package does.
type Buffer = lib.Buffer

func main() {
	buf := &Buffer{}
	buf.WriteString("foo\n")
	buf.WriteString("bar\n")
	fmt.Println(buf.Lines(), buf.Len())
}
