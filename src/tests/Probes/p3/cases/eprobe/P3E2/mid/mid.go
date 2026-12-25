// Package mid exports aliases of impl's structs and structs that embed through them.
package mid

import "P3E2/impl"

type IP = impl.Plain

type IB = impl.Box[int]

// Outer embeds impl.Plain by pointer through the alias; OuterV by value.
type Outer struct{ *IP }

type OuterV struct{ IP }

func NewOuter(n int) Outer { return Outer{&IP{N: n}} }
