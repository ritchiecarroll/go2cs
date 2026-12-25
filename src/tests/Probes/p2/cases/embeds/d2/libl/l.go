package libl

import "example.com/probe/lib"

type pairs = lib.Pair

// Lower's field is unexported, its type is not.
type Lower struct{ pairs }

func NewLower() Lower { return Lower{lib.Impl{"lower"}} }
