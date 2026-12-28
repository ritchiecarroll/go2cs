package dotted

import "SameNamedPackageAliases/a/util"

// Picker takes a Kind of the first util package.
type Picker struct{}

// Pick doubles k.
func (Picker) Pick(k util.Kind) util.Kind { return k.Twice() }
