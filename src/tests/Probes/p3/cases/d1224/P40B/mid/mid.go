package mid

import "P40B/third/ersatz"

type Hold struct {
	R  ersatz.Return
	Rs ersatz.Rows
}

func New(v int) Hold { return Hold{ersatz.Of(v), ersatz.Rows{v, "m"}} }

func As(x any) (ersatz.Return, bool) { r, ok := x.(ersatz.Return); return r, ok }
