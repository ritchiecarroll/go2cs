package indirect

import "SameNamedPackageAliases/mk"

type second int32

// Second converts a Kind of the second util package.
func Second() int { return int(second(mk.NewKind())) }
