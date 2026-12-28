// Package api declares constraints, which package over takes and the types of main meet.
package api

import "fmt"

type Marker[U fmt.Stringer] interface{ Name() string }
type Free[U any] interface{ Name() string }
type Num[U ~int | ~string] interface{ Name() string }
type Hid[U any] interface{ name() string }
type Has struct{}

func (Has) name() string { return "has" }
