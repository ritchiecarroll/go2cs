// Package os is named like the standard library os, whose FileMode alias it holds.
package os

import "os"

type Modes map[string]os.FileMode

func (m Modes) Dirs() int {
	n := 0
	for _, v := range m {
		if v.IsDir() {
			n++
		}
	}
	return n
}
