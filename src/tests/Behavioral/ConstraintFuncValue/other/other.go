package other

import "ConstraintFuncValue/lib"

type Item struct{ N string }

func (i *Item) Name() string { return i.N }

// Taken is lib.One[*Item] taken as a value in THIS package; Go's is the same function as main's.
func Taken() func(*Item) string { return lib.One[*Item] }
