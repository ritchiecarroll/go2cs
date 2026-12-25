// Package bond is in a directory of digits alone.
package bond

type Agent int

func (a Agent) Sign(msg string) string { return msg + " 00" + string(rune('0'+int(a))) }

var Count = 7
