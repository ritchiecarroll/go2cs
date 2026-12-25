package main

import (
	"fmt"
	"unsafe"
)

// sqlite-cs W2 (S15, one file): modernc.org/sqlite/lib's `type LC_ID = TLC_ID` declared BEFORE `type TLC_ID = struct{...}`
// in the same file; an alias of an anonymous-struct alias declared ahead of its target.
type LC_ID = TLC_ID

type TLC_ID = struct {
	FwLanguage uint16
	FwCountry  uint16
}

func main() {
	l := LC_ID{FwLanguage: 9, FwCountry: 3}
	fmt.Println(l.FwLanguage, l.FwCountry, unsafe.Sizeof(l))
}
