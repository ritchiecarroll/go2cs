// cgoKeptPointerDecode_test.go - Gbtc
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

// cgoKeptPointerReads is Go code written beside the checked-in Phase 2 cmd/cgo output: a whole-element read through a
// kept pointer to an element of a marked C struct. go2cs_probe_node holds a pointer field and no array, and nothing in
// the package casts an unsafe.Pointer to go2cs_probe_rec, so neither type is in the inline-array admission's blocked
// set. div_t's struct___0 (two ints) is the unmarked control.
const cgoKeptPointerReads = `

func keptPointerReads(nodes []_Ctype_struct_go2cs_probe_node, recs []_Ctype_struct_go2cs_probe_rec, divs []_Ctype_struct___0) int {
	p := &nodes[0]
	v := *p
	pp := &recs[0]
	q := *pp
	pd := &divs[0]
	d := *pd
	return int(v.value) + int(q.vals[0]) + int(d.quot)
}
`

// A whole-element read through a kept pointer to a marked C struct is the box's fresh decode, as a read of the element
// by index is (door B), whether or not the struct holds an array and whether or not the package casts to it (P3
// 185725Z, SHOULD-FIX 1). The box's Value over C memory refuses or reads a stale managed copy; GoValue decodes the C
// bytes. An unmarked struct keeps its ordinary emission.
func TestCgoKeptPointerReadOfAMarkedStructDecodes(t *testing.T) {
	files := cgoPhase2Admitted(t)
	files["fixture.cgo1.go"] += cgoKeptPointerReads
	files["cgo_gotypes.go"] += cgoDoorBRecord

	stderr, output, err := convertCgoOffline(t, files)

	if err != nil {
		t.Fatalf("the conversion failed: %v\n%s", err, stderr)
	}

	var body string

	for _, file := range emittedProjectFiles(t, output) {
		if text := readConverted(t, output, file); strings.Contains(text, "keptPointerReads(") {
			body = text[strings.Index(text, "keptPointerReads("):]
		}
	}

	if body == "" {
		t.Fatal("no emitted file holds keptPointerReads")
	}

	t.Logf("%s", body[:min(len(body), 1600)])

	for _, want := range []string{
		"var v = (p).GoValue();",           // an array-free marked struct: the box's decode
		"var q = (pp).GoValue().ΔClone();", // a marked struct with an array member and no cast: decoded, then cloned
		"var d = pd.Value;",                // the unmarked control keeps the box's Value
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the emission does not hold %q", want)
		}
	}

	for _, unwanted := range []string{"var v = p.Value", "var q = pp.Value", "pd.GoValue()"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("the emission holds %q", unwanted)
		}
	}
}
