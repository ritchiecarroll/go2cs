package aliased

import "SameNamedPackageAliases/mk"

type local uint64

// Count converts a Kind of the first util package, which no file of this package imports.
func Count() int { return int(local(mk.NewFirst())) }
