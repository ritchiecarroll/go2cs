package deep

import "P3PN1/cmd/tool/pub"

func Level() int { return 2 }

func Wrap(t pub.Tally) string { return "total=" + string(rune('0'+t.Total())) }
