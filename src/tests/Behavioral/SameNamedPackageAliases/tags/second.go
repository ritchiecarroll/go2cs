package tags

import "SameNamedPackageAliases/mk"

// local is converted from the second util package's Kind, which this file does not import.
type local int32

// Count converts a Kind of the second util package to local.
func Count() int { return int(local(mk.NewKind())) }
