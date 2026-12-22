// parenTargets_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards normalizeParenTargetsInLoad: a program whose assignment targets stand in parentheses emits what the same
// program without them emits. Each «target» below converts once as `(target)` and once as `target`. The behavioral row
// ParenthesizedTargets compares the values with Go.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAParenthesizedTargetEmitsAsThePlainOne(t *testing.T) {
	const source = `package main

type node struct {
	val  int
	next *node
	arr  [3]int
}

func swap(a, b *int) { «*a», «*b» = *b, *a }

func pair() (int, int) { return 7, 8 }

func parallel(p *int, s []int, m map[string]int, n *node, y int) {
	«*p», y = y, *p
	«y», «*p» = *p, y
	«s[0]», «s[1]» = s[1], s[0]
	«s»[0], «m»["b"] = s[1], s[0]
	«m["a"]», y = y, m["a"]
	«n.val», «n.next.val» = n.next.val, n.val
	«n.next».val, «n.arr[1]» = n.arr[1], n.val
	«y», «_», «*p» = *p, 1, y
	«y», «n.val» = pair()
	«*p», y = 5, s[9]
}

func single(p *int, s []int, m map[string]int, n *node, y int, e any, ch chan int) (ok bool) {
	«*p» = 2
	«y» += 3
	«y»++
	«m["a"]»--
	«n.arr[2]» <<= 1
	«s» = append(s, y)
	«y», «ok» = m["a"]
	«*p», «ok» = e.(int)
	for «y», «n.val» = range s {
	}
	for «*p» = range func(yield func(int) bool) { yield(1) } {
	}
	select {
	case «y» = <-ch:
	case «s[0]», «ok» = <-ch:
	}
	return ok
}

func main() {
	x, y := 1, 2
	swap(&x, &y)
	parallel(&x, nil, nil, nil, y)
	println(single(&x, nil, nil, nil, y, nil, nil))
}
`

	emission := func(name, open, close string) string {
		text := strings.NewReplacer("«", open, "»", close).Replace(source)

		return readGenerated(t, filepath.Join(convertKnownIssueModule(t, name, map[string]string{"main.go": text}), "main.cs"))
	}

	plain := emission("targets", "", "")

	if !strings.Contains(plain, "(a, b) = (b, a);") {
		t.Fatalf("the plain program does not swap in one statement:\n%s", plain)
	}

	for _, form := range [][2]string{{"(", ")"}, {"((", "))"}} {
		if parenthesized := emission("targets", form[0], form[1]); parenthesized != plain {
			t.Errorf("targets in %s%s emit\n%s\nwant, as without them,\n%s", form[0], form[1], parenthesized, plain)
		}
	}
}
