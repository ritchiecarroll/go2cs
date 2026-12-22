// cgoStructIndexSites_test.go - Gbtc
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

// cgoDoorBSites is Go code written beside the checked-in Phase 2 cmd/cgo output: every use of an index of a marked C
// struct (go2cs_probe_node holds a pointer field) that door B's converter half routes through the element's box
// (cgoStructIndexSites.go), beside an unmarked one (div_t's struct___0, two ints) that keeps the ordinary emission.
const cgoDoorBSites = `

func doorBSites(nodes []_Ctype_struct_go2cs_probe_node, arr *[2]_Ctype_struct_go2cs_probe_node, vals [2]_Ctype_struct_go2cs_probe_node, recs []_Ctype_struct_go2cs_probe_rec) int {
	nodes[0].value = 1
	nodes[0].value++
	v := nodes[1]
	nodes[1] = v
	(nodes[1]) = v
	p := &nodes[0]
	_ = p
	w := vals[1]
	_ = w
	recs[0].ptr = nil
	recs[0].pair.quot = 1
	recs[0].vals[1] = recs[0].vals[2]
	recs[0].vals[0]++
	q := &recs[0].vals[0]
	_ = q
	r := &nodes[0].value
	_ = r
	u := &recs[0].pair
	_ = u
	for range recs[0].vals {
	}
	return int(nodes[0].value) + int(arr[1].value) + int(unsafe.Sizeof(nodes[0]))
}

func doorBFieldRead(tags []_Ctype_struct_go2cs_probe_tag) int {
	return int(tags[0].n)
}

func doorBStores(recs []_Ctype_struct_go2cs_probe_rec, other []_Ctype_struct_go2cs_probe_rec, src []_Ctype_int, divs []_Ctype_struct___0) int {
	copy(recs[0].vals[:], src)
	sl := recs[1].vals[1:]
	sl[0] = 9
	clear(recs[0].vals[:2])
	for _, recs[0] = range other {
	}
	for _, divs[0] = range divs {
	}
	x := recs[1]
	x.vals[0] = 5
	return int(x.vals[0])
}

func doorBControl(divs []_Ctype_struct___0) _Ctype_struct___0 {
	divs[0].quot = 1
	return divs[1]
}
`

// cgoDoorBRecord is cmd/cgo's declaration of a C struct with a pointer word, an array member and a nested struct of
// scalars (div_t's struct___0), written into the checked-in cmd/cgo output as cmd/cgo writes one.
const cgoDoorBRecord = `
type _Ctype_struct_go2cs_probe_rec struct {
	ptr	unsafe.Pointer
	vals	[3]_Ctype_int
	pair	_Ctype_struct___0
}

type _Ctype_struct_go2cs_probe_tag struct {
	ptr	unsafe.Pointer
	n	_Ctype_int
}
`

// Door B (docs/phase4/DESIGN-array-pointer-doors.md 23.8, amended rule 4): on the -cgo route, a field selection on an
// index of a marked C struct goes through the element's box, a read by value is the box's fresh decode, and a store is
// the box's Value; the address of an element is the box already, an index inside a constant reads nothing, and an
// unmarked struct's index keeps its ordinary emission. The off-route half is the four-target corpus footprint (zero:
// nothing is marked there) and check-no-regression.
func TestCgoStructIndexSitesGoThroughTheElementBox(t *testing.T) {
	files := cgoPhase2Admitted(t)
	files["fixture.cgo1.go"] += cgoDoorBSites
	files["cgo_gotypes.go"] += cgoDoorBRecord

	stderr, output, err := convertCgoOffline(t, files)

	if err != nil {
		t.Fatalf("the conversion failed: %v\n%s", err, stderr)
	}

	var body string

	for _, file := range emittedProjectFiles(t, output) {
		if text := readConverted(t, output, file); strings.Contains(text, "doorBSites(") {
			body = text[strings.Index(text, "doorBSites("):]
		}
	}

	if body == "" {
		t.Fatal("no emitted file holds doorBSites")
	}

	t.Logf("%s", body[:min(len(body), 2400)])

	for _, want := range []string{
		"Ꮡ(nodes, 0).value = 1;",                                    // a field store through the box
		"Ꮡ(nodes, 0).value++;",                                      // ++ on a field through the box
		"var v = Ꮡ(nodes, 1).GoValue();",                            // a read by value: the box's decode
		"Ꮡ(nodes, 1).Value = v;",                                    // a store of the whole element: the box's Value
		"var w = Ꮡ(vals, 1).GoValue();",                             // an array value's element read by value
		"(nint)Ꮡ(nodes, 0).value",                                   // a field read through the box
		".at<C.struct_go2cs_probe_node>(1).value",                   // a pointer to an array: its at<E>(i) box
		"Ꮡ(recs, 0).ptr = default;",                                 // a pointer word stored through the box
		"Ꮡ(recs, 0).pair.quot = 1;",                                 // a nested struct of scalars: a ref at its Go offset
		"Ꮡ(recs, 0).vals[1] = Ꮡ(recs, 0).GoValue().vals[2];",        // an array member: read out of a decode, stored by field
		"Ꮡ(recs, 0).vals[0]++;",                                     // ++ on an array member's element keeps the field route
		"var q = Ꮡ(recs, 0).at(C.struct_go2cs_probe_rec.Ꮡvals, 0);", // & of one: the element box's field, indexed
		"var r = Ꮡ(nodes, 0).Ꮡvalue;",                               // & of a field of an element: the box's field
		"var u = Ꮡ(recs, 0).Ꮡpair;",
		// A slice of an array member is cut from the member's box, a native window over C memory, so Go's write lands
		// there (P3 CHANGES 172554Z, finding 1).
		"copy(Ꮡ(recs, 0).of(C.struct_go2cs_probe_rec.Ꮡvals).slice(), src);",
		"var sl = Ꮡ(recs, 1).of(C.struct_go2cs_probe_rec.Ꮡvals).slice(1);",
		"clear(Ꮡ(recs, 0).of(C.struct_go2cs_probe_rec.Ꮡvals).slice(0, 2));",
		"Ꮡ(recs, 0).Value.AssignFrom(vᴛ1);", // a range target is a store (finding 2)
		"var x = Ꮡ(recs, 1).GoValue().ΔClone();",
		"divs[0].quot = 1;", // the unmarked control keeps the index
		"return divs[1];",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the emission does not hold %q", want)
		}
	}

	// `(nodes[1]) = v` is the same store: a target's parentheses are grouping alone (parenTargets.go).
	if got := strings.Count(body, "Ꮡ(nodes, 1).Value = v;"); got != 2 {
		t.Errorf("want the store of the whole element twice, plain and through parentheses, got %d", got)
	}

	// A field read off the box is a generated field property, so the element type is recorded for go2cs-gen.
	if info := readConverted(t, output, "package_info.cs"); !strings.Contains(info, "[assembly: GoFieldAccess(typeof(C.struct_go2cs_probe_tag))]") {
		t.Errorf("package_info.cs records no GoFieldAccess for struct_go2cs_probe_tag, whose one field read is a door B site")
	}

	// &nodes[0] is already the element's box, and unsafe.Sizeof(nodes[0]) is a constant: neither is a site.
	// A store into a decode is a lost write: no slice of a member and no range target is cut from one.
	for _, unwanted := range []string{"Ꮡ(nodes, 0).GoValue()", "Ꮡ(Ꮡ(nodes, 0)", "GoValue().vals[..", "GoValue().vals[1..", "GoValue().AssignFrom("} {
		if strings.Contains(body, unwanted) {
			t.Errorf("the emission holds %q", unwanted)
		}
	}
}
