package tags

import butil "SameNamedPackageAliases/b/util"

// Third imports the second util package under another name.
func Third() butil.Kind { return butil.Kind(3).Negate() }
