// adapterValueCollision_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The VALUE form of the collision-conditional adapter name (adapterNameCollisions.go, "THE VALUE
// FORM"). k8s.io/client-go's flowcontrol converts clock.RealClock{} by value to its own Clock and to
// the foreign clock.Clock, and both records composed `clock_RealClockᴠClock` (CS0102). The behavioral
// row ValueAdapterNameCollision compiles the shape; these arms hold the converter half's pieces,
// including the one that keeps every non-colliding emission byte-identical.

package main

import (
	"strings"
	"testing"
)

const (
	valueRowLocalRecord   = "[assembly: GoImplement<go.ValueAdapterNameCollision.clock_package.Real, Clock>]"
	valueRowForeignRecord = "[assembly: GoImplement<go.ValueAdapterNameCollision.clock_package.Real, go.ValueAdapterNameCollision.clock_package.Clock>]"
)

// TestValueRecordTypesReadsOnlyValueRecords: a value record has no argument list, or one naming
// neither Pointer nor ConstraintProxy.
func TestValueRecordTypesReadsOnlyValueRecords(t *testing.T) {
	for line, want := range map[string][2]string{
		valueRowLocalRecord: {"go.ValueAdapterNameCollision.clock_package.Real", "Clock"},
		"  [assembly: GoImplement<pkg_package.Box<int, string>, Lesser<Box<int, string>>>(Promoted = true)]": {"pkg_package.Box<int, string>", "Lesser<Box<int, string>>"},
		"[assembly: GoImplement<box<point>, valuer>(Closed = true)]":                                         {"box<point>", "valuer"},
	} {
		structRef, interfaceRef, ok := valueRecordTypes(line)

		if !ok || structRef != want[0] || interfaceRef != want[1] {
			t.Errorf("valueRecordTypes(%q) = (%q, %q, %v), want (%q, %q, true)", line, structRef, interfaceRef, ok, want[0], want[1])
		}
	}

	for _, line := range []string{
		"[assembly: GoImplement<Real, Clock>(Pointer = true)]",
		"[assembly: GoImplement<Real, Clock>(Pointer = true, Production = true)]",
		"[assembly: GoImplement<P224Point, nistPoint<P224Point>>(ConstraintProxy = true)]",
		"// [assembly: GoImplement<Real, Clock>]",
		"[assembly: GoTypeAlias(\"x\", \"y\")]",
	} {
		if _, _, ok := valueRecordTypes(line); ok {
			t.Errorf("valueRecordTypes(%q) read a value record", line)
		}
	}
}

// TestValueAdapterCollisionQualifiesTheForeignInterface is the defect: the row's two records group
// together, the FOREIGN interface takes its package prefix and the LOCAL one keeps the bare name.
func TestValueAdapterCollisionQualifiesTheForeignInterface(t *testing.T) {
	pairs := [][2]string{}

	for _, line := range []string{valueRowLocalRecord, valueRowForeignRecord} {
		structRef, interfaceRef, ok := valueRecordTypes(line)

		if !ok {
			t.Fatalf("valueRecordTypes(%q) failed", line)
		}

		pairs = append(pairs, [2]string{structRef, interfaceRef})
	}

	colliding := valueAdapterNameCollisionSet(pairs)

	if !colliding["clock_RealᴠClock"] || len(colliding) != 1 {
		t.Fatalf("collision set %v, want exactly clock_RealᴠClock", colliding)
	}

	// The cast sites hand the marker their own spellings: the composed name, the struct part and the
	// interface reference.
	if got := valueAdapterResolvedName("clock_RealᴠClock", "clock_Real", "Clock", colliding); got != "clock_RealᴠClock" {
		t.Errorf("local interface resolved %q, want the bare clock_RealᴠClock", got)
	}

	if got := valueAdapterResolvedName("clock_RealᴠClock", "clock_Real", "go.ValueAdapterNameCollision.clock_package.Clock", colliding); got != "clock_Realᴠclock_Clock" {
		t.Errorf("foreign interface resolved %q, want clock_Realᴠclock_Clock", got)
	}
}

// TestValueAdapterNoCollisionIsVerbatim is the byte-neutrality arm: a pair that does not collide
// resolves to the text the cast site composed, whatever that text is. The composed value here is
// deliberately not what the resolver would compose itself, so an arm that recomposed would fail.
func TestValueAdapterNoCollisionIsVerbatim(t *testing.T) {
	const composed = "composed-by-the-cast-site"

	if got := valueAdapterResolvedName(composed, "clock_Real", "go.x.clock_package.Clock", map[string]bool{}); got != composed {
		t.Errorf("a non-colliding pair resolved %q, want the composed text %q", got, composed)
	}
}

// TestValueAdapterCollisionScope: two records do NOT collide when their struct parts differ, nor
// when they name one generic interface at two instantiations (the closed records a generic delegate
// folds into one class, as go2cs-gen counts an interface by its open definition).
func TestValueAdapterCollisionScope(t *testing.T) {
	if got := valueAdapterNameCollisionSet([][2]string{
		{"bytes_package.Reader", "io_package.Reader"},
		{"strings_package.Reader", "Reader"},
	}); len(got) != 0 {
		t.Errorf("different struct parts collided: %v", got)
	}

	if got := valueAdapterNameCollisionSet([][2]string{
		{"anyFieldC<bool>", "fnlib_package.Getter<bool>"},
		{"anyFieldC<int>", "fnlib_package.Getter<int>"},
	}); len(got) != 0 {
		t.Errorf("one generic interface at two instantiations collided: %v", got)
	}
}

// TestValueAdapterNameMarkerRoundTrip: the payload carries all three parts, including a reference
// with a generic argument list.
func TestValueAdapterNameMarkerRoundTrip(t *testing.T) {
	marker := valueAdapterNameMarker("boxᴠvaluer", "box", "pkg_package.valuer<pkg_package.point>")
	payload := marker[len(valueAdapterNameMarkerPrefix) : len(marker)-len(valueAdapterNameMarkerSuffix)]

	composed, structSimple, interfaceRef, ok := valueAdapterNameMarkerParts(payload)

	if !ok || composed != "boxᴠvaluer" || structSimple != "box" || interfaceRef != "pkg_package.valuer<pkg_package.point>" {
		t.Errorf("round trip = (%q, %q, %q, %v)", composed, structSimple, interfaceRef, ok)
	}

	if _, _, _, ok := valueAdapterNameMarkerParts("not-hex"); ok {
		t.Error("an undecodable payload decoded")
	}
}

// TestRecordCaptureSeparatesValueAndPointerPairs: one parse fills both pair sets, and a value
// record never enters the pointer set the pointer pass groups.
func TestRecordCaptureSeparatesValueAndPointerPairs(t *testing.T) {
	savedPointer, savedFaceted, savedValue := emittedPointerAdapterPairs, productionFacetedAdapterPairs, emittedValueAdapterPairs

	defer func() {
		emittedPointerAdapterPairs, productionFacetedAdapterPairs, emittedValueAdapterPairs = savedPointer, savedFaceted, savedValue
	}()

	recordEmittedPointerAdapterPairs([]string{
		valueRowLocalRecord,
		"[assembly: GoImplement<src, io_package.Reader>(Pointer = true)]",
		valueRowForeignRecord,
	})

	if len(emittedPointerAdapterPairs) != 1 || emittedPointerAdapterPairs[0] != [2]string{"src", "io_package.Reader"} {
		t.Errorf("pointer pairs %v, want only the pointer record", emittedPointerAdapterPairs)
	}

	if len(emittedValueAdapterPairs) != 2 {
		t.Errorf("value pairs %v, want the two value records", emittedValueAdapterPairs)
	}
}

// TestValueAdapterTypeRefKeepsALiftedSideInline: a DYNTYPE marker on EITHER side of the pair keeps the
// inline composition, so the dynamic-type barrier can still resolve it. Inside a value-adapter marker
// it is hex-encoded, invisible to that barrier, and came back unresolved on the source side
// (AnonIfaceEmbedCrossPackage's `«DYNTYPE:…:DYNTYPE»ᴠruns`).
func TestValueAdapterTypeRefKeepsALiftedSideInline(t *testing.T) {
	lifted := dynamicTypeMarker("interface{run() int}")

	for _, tc := range []struct{ name, source, iface string }{
		{"source side", lifted, "runs"},
		{"interface side", "clock_package.Real", lifted},
	} {
		got := valueAdapterTypeRef(tc.source, tc.iface)

		if strings.Contains(got, valueAdapterNameMarkerPrefix) || !strings.Contains(got, dynamicTypeMarkerPrefix) {
			t.Errorf("%s: valueAdapterTypeRef(%q, %q) = %q, want the inline composition", tc.name, tc.source, tc.iface, got)
		}
	}

	if got := valueAdapterTypeRef("clock_package.Real", "Clock"); !strings.HasPrefix(got, valueAdapterNameMarkerPrefix) {
		t.Errorf("a plain pair = %q, want a value-adapter marker", got)
	}
}

// TestValueAdapterCollisionKeysTheStrippedName rewrites P3's arity finding on the first cut for the
// stripped rule (VALUE-ADAPTER-CLOSED-GENERIC): a closed generic interface's argument list never
// reaches the adapter's name, so a closed generic interface and a plain one sharing a simple name
// compose ONE class (`lib_RealᴠI`) and must group, as go2cs-gen groups them, or both stay bare and
// collide (CS0102). The foreign one is qualified and the local one stays bare. Two instantiations of
// ONE interface count once and are not qualified: the ruled loud CS0102. The records are the probe
// modules' own (P4's r7 and r7b).
func TestValueAdapterCollisionKeysTheStrippedName(t *testing.T) {
	const realRef = "go.r7.lib_package.Real"

	// Each interface reference with the name its cast site composes and the name it resolves to.
	for _, arm := range []struct {
		name      string
		refs      [2]string
		composeds [2]string
		resolved  [2]string
	}{
		{"local generic I[T] + foreign plain ifc.I", [2]string{"I<nint>", "go.r7.ifc_package.I"}, [2]string{"lib_RealᴠI", "lib_RealᴠI"}, [2]string{"lib_RealᴠI", "lib_Realᴠifc_I"}},
		{"local plain G + foreign generic ifc.G[string]", [2]string{"G", "go.r7.ifc_package.G<@string>"}, [2]string{"lib_RealᴠG", "lib_RealᴠG"}, [2]string{"lib_RealᴠG", "lib_Realᴠifc_G"}},
		{"local generic I[int] + foreign generic lib.I[string]", [2]string{"I<nint>", "go.r7b.lib_package.I<@string>"}, [2]string{"lib_RealᴠI", "lib_RealᴠI"}, [2]string{"lib_RealᴠI", "lib_Realᴠlib_I"}},
	} {
		for i, ref := range arm.refs {
			if got := valueAdapterTypeRef("lib_Real", ref); !strings.HasPrefix(got, valueAdapterNameMarkerPrefix) {
				t.Errorf("%s: valueAdapterTypeRef(%q) = %q, want a value-adapter marker", arm.name, ref, got)
			} else if composed, _, _, ok := valueAdapterNameMarkerParts(got[len(valueAdapterNameMarkerPrefix) : len(got)-len(valueAdapterNameMarkerSuffix)]); !ok || composed != arm.composeds[i] {
				t.Errorf("%s: %s composed %q, want %q (no argument list in the name)", arm.name, ref, composed, arm.composeds[i])
			}
		}

		colliding := valueAdapterNameCollisionSet([][2]string{{realRef, arm.refs[0]}, {realRef, arm.refs[1]}})

		if len(colliding) != 1 {
			t.Errorf("%s: collision set %v, want exactly one group", arm.name, colliding)
		}

		for i, ref := range arm.refs {
			if got := valueAdapterResolvedName(arm.composeds[i], "lib_Real", ref, colliding); got != arm.resolved[i] {
				t.Errorf("%s: %s resolved %q, want %q", arm.name, ref, got, arm.resolved[i])
			}
		}
	}

	// Two instantiations of one interface: one interface in the group, so nothing is qualified.
	if colliding := valueAdapterNameCollisionSet([][2]string{{realRef, "I<nint>"}, {realRef, "I<@string>"}}); len(colliding) != 0 {
		t.Errorf("two instantiations of one interface: collision set %v, want none (one class name, loud CS0102)", colliding)
	}
}
