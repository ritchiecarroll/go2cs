// Package dots imports each util package by a dot, in a file of its own, so no file gives either a name (issue 135).
package dots

import . "SameNamedPackageAliases/a/util"

// First takes a Kind of the first util package.
type First struct{}

// Take doubles k.
func (First) Take(k Kind) Kind { return k.Twice() }
