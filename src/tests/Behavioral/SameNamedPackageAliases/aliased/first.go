// Package aliased imports the second util package under another name, and the first one in no file (issue 135).
package aliased

import two "SameNamedPackageAliases/b/util"

// Second is a type of the second util package.
type Second = two.Kind
