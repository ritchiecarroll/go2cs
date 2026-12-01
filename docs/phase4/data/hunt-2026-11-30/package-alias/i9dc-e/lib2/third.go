package lib2

import u "go2cs/probe/a/util"

func (b Flags) U1(k u.Kind) u.Kind { return k + u.Kind(b) }
