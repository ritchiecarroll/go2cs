package far

import "P55C/lib"

type inner struct{ lib.Locker }

// the interface is below a field another package cannot name
type Outer struct{ inner }

func NewOuter(l lib.Locker) Outer { return Outer{inner{l}} }

type Open struct{ lib.Locker }

type Both struct {
	inner
	lib.Titler
}

func NewBoth(g lib.Gate) Both { return Both{inner{g}, g} }
