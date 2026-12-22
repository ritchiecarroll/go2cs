// adapterInterfaceStrip_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "testing"

// The interface-side twin of the struct-side collision-key rule: a CLOSED generic argument list is
// dropped BEFORE any last-dot scan, at the sites that compose a NAME and in the collision KEYS.
//
// Four of these arms are the stopped i7 sub-agent's, adopted rather than re-derived (COORD
// 938bb886f relays the shapes; its file was deleted). The fifth is this lane's own: the PAIRING
// lookup, which is what actually gates the anchored branch and which no arm covered.

const (
	stripStructRef   = "probe_package.digest"
	stripIfaceLocal  = "keyedLike<named>"
	stripIfaceQual   = "keyedLike<other_package.named>"
	stripIfaceNested = "outer<inner<x>>"
)

// TestAdapterInterfaceStripAtTheResolvers is the sub-agent's arm (1): both name-composing resolvers
// render the interface's BARE name for a record naming a closed generic instantiation.
//
// adapterResolvedName reaches it through the deferred marker, which adapterTypeRef already strips;
// anchoredAdapterMemberName does NOT, because its name comes from the emitted GoImplement record —
// which is the one site the marker's strip cannot reach and the reason this file exists.
func TestAdapterInterfaceStripAtTheResolvers(t *testing.T) {
	colliding := map[string]bool{}

	if got := adapterResolvedName("digest", stripIfaceLocal, colliding, false); got != "digest"+PointerPrefix+"keyedLike" {
		t.Errorf("adapterResolvedName = %s, want digest%skeyedLike — the argument list must not reach the identifier", got, PointerPrefix)
	}

	pair := [2]string{"probe_package.digest", stripIfaceLocal}

	if got := anchoredAdapterMemberName(pair, colliding, false); got != "probe_digest"+PointerPrefix+"keyedLike" {
		t.Errorf("anchoredAdapterMemberName = %s, want probe_digest%skeyedLike — unstripped it names the ARGUMENT", got, PointerPrefix)
	}
}

// TestAdapterInterfaceStripNested is the sub-agent's arm (2): a NESTED generic reduces to the outer
// name, not to the innermost argument's tail. Unstripped, the last-dot scan leaves `x>>`.
func TestAdapterInterfaceStripNested(t *testing.T) {
	if got := stripAdapterInterfaceTypeArgs(stripIfaceNested); got != "outer" {
		t.Errorf("stripAdapterInterfaceTypeArgs(%s) = %s, want outer", stripIfaceNested, got)
	}

	if got := adapterResolvedName("digest", stripIfaceNested, map[string]bool{}, false); got != "digest"+PointerPrefix+"outer" {
		t.Errorf("adapterResolvedName over a nested generic = %s, want digest%souter", got, PointerPrefix)
	}
}

// TestAdapterInterfaceStripQualifierComesFromTheInterface is the sub-agent's arm (3), and it is a
// SECOND defect rather than a tidiness: the collision qualifier must be derived from the INTERFACE,
// which is what the generator does. Unstripped, adapterInterfacePackagePrefix reads its prefix out
// of the ARGUMENT's package — `keyedLike<other_package.named>` yielding `other_`.
func TestAdapterInterfaceStripQualifierComesFromTheInterface(t *testing.T) {
	pair := [2]string{stripStructRef, stripIfaceQual}
	colliding := map[string]bool{adapterGroupKey(pair[0], pair[1]): true}

	got := anchoredAdapterMemberName(pair, colliding, false)

	if got != "probe_digest"+PointerPrefix+"keyedLike" {
		t.Errorf("anchoredAdapterMemberName under collision = %s, want probe_digest%skeyedLike — the qualifier may not come from the ARGUMENT's package", got, PointerPrefix)
	}
}

// TestAdapterInterfaceKeysDropTheArgumentList checks the collision KEYS against the generator's
// PointerAdapterGroupKey, which reads the interface symbol's name. Reduced by the last dot alone, two
// interfaces of one struct at one argument (`Handler<…pod>`, `Lister<…pod>`) both keyed as `pod>`, so
// each took a prefix no cast site asked for.
func TestAdapterInterfaceKeysDropTheArgumentList(t *testing.T) {
	want := "probe_digest" + PointerPrefix + "keyedLike"

	for _, interfaceRef := range []string{stripIfaceLocal, stripIfaceQual, "lib_package." + stripIfaceQual} {
		if got := adapterGroupKey(stripStructRef, interfaceRef); got != want {
			t.Errorf("adapterGroupKey(%s) = %s, want %s", interfaceRef, got, want)
		}
	}

	pair := func(interfaceRef string) [2]string { return [2]string{stripStructRef, interfaceRef} }

	for _, arm := range []struct {
		name  string
		pairs [][2]string
		want  int
	}{
		{"two interfaces at one argument", [][2]string{pair("lib_package.Handler<other_package.pod>"), pair("lib_package.Lister<other_package.pod>")}, 0},
		{"one interface at two arguments", [][2]string{pair("lib_package.Handler<nint>"), pair("lib_package.Handler<other_package.pod>")}, 0},
		{"one simple name in two packages", [][2]string{pair("lib_package.Handler<nint>"), pair("Handler<other_package.pod>")}, 1},
	} {
		if got := adapterNameCollisionSet(arm.pairs); len(got) != arm.want {
			t.Errorf("%s: colliding groups = %v, want %d", arm.name, got, arm.want)
		}
	}

	// The cast site's marker arrives stripped and still meets the group its closed records made.
	colliding := adapterNameCollisionSet([][2]string{pair("lib_package.Handler<nint>"), pair("Handler<other_package.pod>")})

	if got := adapterResolvedName("probe_digest", "lib_package.Handler", colliding, false); got != "probe_digest"+PointerPrefix+"lib_Handler" {
		t.Errorf("adapterResolvedName under collision = %s, want probe_digest%slib_Handler", got, PointerPrefix)
	}
}

// TestEmittedAdapterPairMatchesAcrossTheTwoSpellings is THIS LANE's arm, and it is the one that
// gates everything above it: the anchored branch runs only when emittedAdapterPair finds the record.
//
// ⚠ The two sides arrive in DIFFERENT spellings — the marker's name is already stripped by
// adapterTypeRef, the record's is the closed instantiation — so a strip on one side alone makes the
// lookup MISS. The branch is then skipped silently, the cast site takes the bare resolved name, and
// it loses the anchor class it needed: the right identifier, unqualified, CS0246 under the white-box
// model. That is a failure no NAME arm above can see.
func TestEmittedAdapterPairMatchesAcrossTheTwoSpellings(t *testing.T) {
	pairs := [][2]string{{stripStructRef, stripIfaceLocal}}

	// The marker's side: what adapterTypeRef wrote, already stripped.
	if _, ok := emittedAdapterPair(pairs, stripStructRef, "keyedLike"); !ok {
		t.Fatal("a STRIPPED marker name did not match the record's CLOSED one — the anchored branch is skipped and the cast site loses its anchor class")
	}

	// And the unstripped form still matches, so nothing that already worked stops working.
	if _, ok := emittedAdapterPair(pairs, stripStructRef, stripIfaceLocal); !ok {
		t.Error("the closed form no longer matches itself")
	}

	// A DIFFERENT interface must still miss — otherwise the arm above passes for the wrong reason.
	if _, ok := emittedAdapterPair(pairs, stripStructRef, "somethingElse"); ok {
		t.Error("an unrelated interface matched; the comparison has stopped discriminating")
	}
}
