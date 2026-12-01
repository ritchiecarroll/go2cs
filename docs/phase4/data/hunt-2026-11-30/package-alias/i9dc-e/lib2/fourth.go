package lib2

import u "go2cs/probe/b/util"

func (b Flags) U2(k u.Kind) u.Kind { return k + u.Kind(b) }
