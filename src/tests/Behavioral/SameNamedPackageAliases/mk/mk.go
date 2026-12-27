// Package mk hands out a Kind of the second util package to a file that does not import that package.
package mk

import "SameNamedPackageAliases/b/util"

// NewKind answers a Kind of the second util package.
func NewKind() util.Kind { return 12 }
