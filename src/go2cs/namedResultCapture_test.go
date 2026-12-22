// namedResultCapture_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const namedResultCaptureFixture = `package nrc

type tok struct{ k, v int }

func use(...any) {}

func pair() (tok, []int) { return tok{}, nil }

func value() (a tok) {
	defer func() { use(a.k) }()
	return tok{1, 2}
}

func call() (b tok, c []int) {
	defer func() { use(b.k, c) }()
	return pair()
}

func swap() (d, e tok) {
	defer func() { use(d.k, e.k) }()
	return e, d
}

func inLiteral() {
	run := func() (f tok) {
		defer func() { use(f.k) }()
		return tok{3, 4}
	}
	use(run())
}

func same() (g tok, n int) {
	defer func() { use(g.k) }()
	return (g), 5
}

func bare() (h tok) {
	defer func() { use(h.k) }()
	return
}

func otherFunction() (i tok) {
	defer func() { use(i.k) }()
	use(func() (j tok) { return tok{5, 6} })
	return
}

func second() (m, o tok) {
	defer func() { use(m.k, o.k) }()
	return m, tok{7, 8}
}

func first() (p, q tok) {
	defer func() { use(p.k, q.k) }()
	return tok{9, 10}, q
}
`

// TestNamedResultCaptureForms holds which named results a literal shares and which it may copy. `return x` gives a named
// result a value after the defer statement, so a deferred literal shares the variable; where no return changes the
// result, the copy stays.
func TestNamedResultCaptureForms(t *testing.T) {
	emitted := readGenerated(t, filepath.Join(convertKnownIssueModule(t, "nrc", map[string]string{"nrc.go": namedResultCaptureFixture}), "nrc.cs"))

	for _, name := range []string{"a", "b", "c", "d", "e", "f", "o", "p"} {
		if strings.Contains(emitted, "var "+name+"ʗ") {
			t.Errorf("the result %s is copied before its return sets it", name)
		}
	}

	for _, name := range []string{"g", "h", "i", "m", "q"} {
		if !strings.Contains(emitted, "var "+name+"ʗ1 = "+name+";") {
			t.Errorf("the result %s, which no return changes, lost its copy", name)
		}
	}

	if t.Failed() {
		t.Log(emitted)
	}
}
