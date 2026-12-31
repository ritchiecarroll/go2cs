// Package indirect imports neither util package, and converts a value of each, in two files (issue 135).
package indirect

import "SameNamedPackageAliases/mk"

type first uint64

// First converts a Kind of the first util package.
func First() int { return int(first(mk.NewFirst())) }
