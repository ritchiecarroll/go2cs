package apilib

import "ForeignAliasFieldAccess/aliaslib"

// New and NewSelf return the aliases' pointers, so a caller that never imports aliaslib reaches the
// structs' fields through them.
func New(lo, hi uint16) *aliaslib.R16 {
	return &aliaslib.R16{Lo: lo, Hi: hi, Stride: 1}
}

func NewSelf(n int) *aliaslib.Self {
	return &aliaslib.Self{N: n}
}
