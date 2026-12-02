//go:build go1.22

package main

// This file is go1.22 by its build line, so its loops keep one variable per iteration.
func perIteration() {
	var fs []func() int
	for _, t := range []T{{1}, {2}} {
		fs = append(fs, func() int { return t.n })
	}
	for _, p := range []*T{{1}, {2}} {
		fs = append(fs, func() int { return p.n })
	}
	show("go1.22 file", fs)
}
