package lib2

import (
	autil "go2cs/probe/a/util"
	"go2cs/probe/b/util"
)

func (b Flags) Both(k autil.Kind, j util.Kind) (autil.Kind, util.Kind) {
	return k + autil.Kind(b), j + util.Kind(b)
}
