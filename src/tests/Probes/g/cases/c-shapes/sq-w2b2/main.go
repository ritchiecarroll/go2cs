package main

import (
	"fmt"
	"unsafe"

	"repro/w2b2/dep"
)

// sqlite-cs W2 (S15, one file, foreign lift): modernc.org/sqlite/lib's `type LC_ID = TLC_ID` declared BEFORE
// `type TLC_ID = struct{...}` in the same file, where that anonymous struct is identical to one another package
// (libc/sys/types' tagLC_ID) lifts, so TLC_ID's lift is that package's.
type LC_ID = TLC_ID

type TLC_ID = struct {
	FwLanguage uint16
	FwCountry  uint16
}

func main() {
	var t TLC_ID = dep.Make()
	l := LC_ID{FwLanguage: 9, FwCountry: 3}
	fmt.Println(t.FwLanguage, l.FwLanguage, l.FwCountry, unsafe.Sizeof(l))
}
