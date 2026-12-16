package flags

import (
	"SameNamedPackageAliases/a/util"
	cutil "SameNamedPackageAliases/c/util"
)

// Third imports the first util package as util and a third package named util as cutil, so its records spell util
// through the first package's namespace, never through the aliased one's.
func (b Bools) Third(k util.Kind, m cutil.Mode) (util.Kind, cutil.Mode) {
	return k.Twice() - util.Kind(b), m.Flip() + cutil.Mode(b)
}
