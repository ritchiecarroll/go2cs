package main

import (
	"fmt"

	"ForeignAliasFieldAccess/apilib"
	"ForeignAliasFieldAccess/other/aliaslib"
)

func main() {
	// Fields read and written through pointers to another package's aliases of structs, reached
	// through a package this one imports: the field-access records name the structs, never the
	// aliases, whose package this one does not import.
	r := apilib.New(0x41, 0x5a)
	r.Hi += 2
	r.Stride *= 3
	fmt.Println(r.Lo, r.Hi, r.Stride)
	fmt.Println(*r)

	s := apilib.NewSelf(5)
	s.N *= 3
	fmt.Println(s.N)

	// The same-named package main DOES import publishes its own R16: that alias names Mark, and must
	// not stand in for the unicode.Range16 above.
	m := &aliaslib.R16{Label: "mark"}
	m.Label += "ed"
	fmt.Println(m.Label)
}
