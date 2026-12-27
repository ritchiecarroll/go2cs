// Package tags names the first util package in a method's signature in one file, converts a value of the second util
// package in a file that imports neither, and imports the second under another name in a third file. package_info.cs
// has one `util` for the three files, and it is the first package's.
package tags

import "SameNamedPackageAliases/a/util"

// Tagger holds a Kind of the first util package.
type Tagger struct{ k util.Kind }

// With names the first util package's Kind in its signature.
func (t Tagger) With(k util.Kind) (util.Kind, bool) { return k.Twice() + t.k, t.k == 0 }
