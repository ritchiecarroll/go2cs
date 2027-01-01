// group_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import "testing"

func TestJudge(t *testing.T) {
	const over, under = 800 << 20, 400 << 20
	look := func(g *group, times int, memory int64, threads int, alone bool) (end bool) {
		for range times {
			end = g.judge(memory, threads, alone)
		}
		return end
	}
	compilers := &group{memory: 768 << 20, tasks: 512}
	// go2cs starts another program, again and again: each time its memory shows twice for a moment.
	for range 5 {
		if look(compilers, 3, over, 10, false) || look(compilers, 1, under, 10, false) || compilers.overLimit() != "" {
			t.Fatal("the compilers ended for memory that was only seen twice")
		}
	}
	if !look(compilers, looksOver, over, 10, false) || compilers.overLimit() != "more than 768 MB of memory" {
		t.Error("the compilers went on, over their memory")
	}
	if g := (&group{memory: 768 << 20, tasks: 512}); !look(g, 1, under, 513, false) || g.overLimit() != "more than 512 threads" {
		t.Error("the compilers went on with too many threads")
	}
	if g := (&group{memory: 768 << 20, tasks: 512}); !look(g, 1, over, 10, true) || g.overLimit() == "" {
		t.Error("a visitor's program went on, over its memory")
	}
}
