package dots

import . "SameNamedPackageAliases/b/util"

// Second takes a Kind of the second util package.
type Second struct{}

// Take negates k.
func (Second) Take(k Kind) Kind { return k.Negate() }
