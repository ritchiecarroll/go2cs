// droppedMethodValues_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

// TestDroppedMethodValues pins which interface method values take the nil check of their own: each line of a function that binds
// one says by its comment whether the value may be dropped before anything reads it.
func TestDroppedMethodValues(t *testing.T) {
	source := `package main

type S interface{ M() int }
type E struct{ S }

func use(func() int)  {}
func other() int      { return 0 }
func value[T S](t T)  { f := t.M; _ = f } // DROP

func bind(s S, e E, c bool, n int) (r func() int) {
	a := s.M // DROP
	_ = a
	b := s.M // KEEP
	b()
	d := s.M // DROP
	d = other
	d()
	f := s.M // KEEP
	if c {
		f = other
	}
	f()
	g := s.M // DROP
	if c {
		g = other
	} else {
		g = s.M // KEEP
	}
	g()
	h := e.M // DROP
	h2 := h
	_ = h2
	var i func() int = (s.M) // KEEP
	use(i)
	var j func() int
	switch n {
	case 1:
		j = s.M // KEEP
	case 2:
		j = s.M // DROP
		fallthrough
	default:
		j = other
	}
	use(j)
	if k := s.M; c { // KEEP
		k()
	}
	l := s.M // DROP
	if false {
		l()
	}
	m := s.M // KEEP
	func() { m() }()
	o := s.M // KEEP
	for n > 0 {
		o = other
		n--
	}
	use(o)
	p := []func() int{s.M, nil} // KEEP
	_ = p
	q := any(s.M) // DROP
	_ = q
	use(s.M) // KEEP
	x, y := s.M, 1 // KEEP
	use(x)
	_ = y
	for n < 9 {
		z := s.M // DROP
		_ = z == nil
		n++
	}
	r = s.M // KEEP
	return
}

func main() {}
`

	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{"go.mod": "module example/dropped\n\ngo 1.24\n", "main.go": source})
	pkg := loadProductionForDir(t, dir)

	got := map[int]bool{}

	for selector := range droppedMethodValues(pkg) {
		got[pkg.Fset.Position(selector.Pos()).Line] = true
	}

	for i, line := range strings.Split(source, "\n") {
		if want := strings.Contains(line, "// DROP"); want != got[i+1] {
			t.Errorf("line %d: dropped %v, want %v: %s", i+1, got[i+1], want, strings.TrimSpace(line))
		}
	}
}
