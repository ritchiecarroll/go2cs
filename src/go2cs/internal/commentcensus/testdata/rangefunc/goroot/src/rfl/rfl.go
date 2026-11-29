// rfl.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package rfl

import "strings"

func names(text string) []string {
	var out []string
	lines := strings.SplitSeq(text, "\n")
	// keep each line without its spaces
	for l := range lines {
		out = append(out, strings.TrimSpace(l))
	}
	return out
}

func count(text string, skip map[string]bool) int {
	n := 0
	if text == "" {
		return n
	}

	for line := range strings.SplitSeq(text, "\n") {
		if skip[line] {
			continue
		}
		n++
	}
	return n
}

func first(env string) (opt string) {
	for o := range strings.SplitSeq(env, ",") {
		if o != "" {
			opt = o
			break
		}
	}
	return
}
