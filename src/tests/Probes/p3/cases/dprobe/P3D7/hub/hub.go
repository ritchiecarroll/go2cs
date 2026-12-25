// Package hub reaches lib's variables by their qualified names.
package hub

import "go2cs/P3D7/lib"

func CountAddr() *int    { return &lib.Count }
func WhereAddr() *lib.Pt { return &lib.Where }
func Bump()              { lib.Count++ }
