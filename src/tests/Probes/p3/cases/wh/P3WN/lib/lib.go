// Package lib declares a constraint and a carrier, and names the carrier with a value type of package base.
package lib

import (
	"fmt"

	"P3WN/base"
)

type Getter[T any] interface{ Get() T }

type Hold[T Getter[U], U any] struct{ V T }

func (h Hold[T, U]) First() U { return h.V.Get() }

func Make() Hold[base.Box, int] { return Hold[base.Box, int]{base.Box{N: 3}} }

func Show(h Hold[base.Box, int]) string { return fmt.Sprint("show ", h.First()) }
