package lib

import st2 "P3GO/two/stats"

// This file imports two/stats under another name.
func C() int { return st2.Fixed(3).Count() }
