// Package os is named like the standard library os, whose FileMode ALIAS it holds; an alias renders as its target
// (io/fs.FileMode), so this is the control the qualifier change must leave alone.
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

func Dir() os.FileMode { return os.ModeDir | 0o755 }
