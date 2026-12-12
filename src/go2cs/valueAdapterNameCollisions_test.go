// valueAdapterNameCollisions_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The value-adapter collision rule (valueAdapterNameCollisions.go) over the record shape of client-go's
// util/flowcontrol: one foreign struct, a LOCAL `Clock` and the foreign `clock.Clock`. Only the colliding group's
// foreign interface takes a qualifier; the local member and every non-colliding group keep the name they had.
func TestValueAdapterNameCollisionQualifiesOnlyTheCollidingForeignInterface(t *testing.T) {
	isolateConverterPathGlobals(t)
	isolateAdapterPairGlobals(t)

	recordEmittedPointerAdapterPairs([]string{
		"[assembly: GoImplement<clock_package.RealClock, Clock>]",
		"[assembly: GoImplement<clock_package.RealClock, clock_package.Clock>]",
		"[assembly: GoImplement<clock_package.RealClock, clock_package.PassiveClock>]",
		// Not value-adapter records: a pointer record, a promoted record and a LOCAL struct's value record.
		"[assembly: GoImplement<clock_package.RealClock, Clock>(Pointer = true)]",
		"[assembly: GoImplement<other_package.Thing, Clock>(Promoted = true)]",
		"[assembly: GoImplement<Local, Clock>]",
	})

	if got := len(emittedForeignValueAdapterPairs); got != 3 {
		t.Fatalf("captured %d foreign value pairs, want the 3 plain foreign-struct records: %v", got, emittedForeignValueAdapterPairs)
	}

	if got := len(emittedPointerAdapterPairs); got != 1 {
		t.Fatalf("captured %d pointer pairs, want the pointer record unchanged: %v", got, emittedPointerAdapterPairs)
	}

	colliding := "clock_RealClock" + ValueAdapterInfix + "Clock"
	passive := "clock_RealClock" + ValueAdapterInfix + "PassiveClock"

	fileName := filepath.Join(t.TempDir(), "flowcontrol.cs")
	source := strings.Join([]string{
		"Clock local = new " + valueAdapterNameMarker(colliding, "") + "(c);",
		"clock.Clock foreign = new " + valueAdapterNameMarker(colliding, "clock_") + "(c);",
		"clock.PassiveClock passive = new " + valueAdapterNameMarker(passive, "clock_") + "(c);",
		"",
	}, "\n")

	if err := os.WriteFile(fileName, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	resolveAdapterNameMarkers([]string{fileName})

	content, err := os.ReadFile(fileName)

	if err != nil {
		t.Fatal(err)
	}

	want := strings.Join([]string{
		"Clock local = new clock_RealClock" + ValueAdapterInfix + "Clock(c);",
		"clock.Clock foreign = new clock_RealClock" + ValueAdapterInfix + "clock_Clock(c);",
		"clock.PassiveClock passive = new clock_RealClock" + ValueAdapterInfix + "PassiveClock(c);",
		"",
	}, "\n")

	// The rewrite owns the file's line endings; the NAMES are what is asserted.
	if strings.ReplaceAll(string(content), "\r\n", "\n") != want {
		t.Fatalf("resolved:\n%s\nwant:\n%s", content, want)
	}
}

// With one interface per group — every package the corpus holds today — a marker resolves to the composed name
// byte for byte, qualifier or not.
func TestValueAdapterNameWithoutCollisionIsUnchanged(t *testing.T) {
	isolateConverterPathGlobals(t)
	isolateAdapterPairGlobals(t)

	recordEmittedPointerAdapterPairs([]string{
		"[assembly: GoImplement<clock_package.RealClock, clock_package.Clock>]",
	})

	composed := "clock_RealClock" + ValueAdapterInfix + "Clock"
	fileName := filepath.Join(t.TempDir(), "single.cs")

	if err := os.WriteFile(fileName, []byte("x = new "+valueAdapterNameMarker(composed, "clock_")+"(c);\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	resolveAdapterNameMarkers([]string{fileName})

	content, err := os.ReadFile(fileName)

	if err != nil {
		t.Fatal(err)
	}

	if want := "x = new " + composed + "(c);\n"; strings.ReplaceAll(string(content), "\r\n", "\n") != want {
		t.Fatalf("resolved %q, want %q", content, want)
	}
}

// isolateAdapterPairGlobals restores the package-wide record captures these tests overwrite.
func isolateAdapterPairGlobals(t *testing.T) {
	t.Helper()

	savedPairs, savedFacets, savedValue := emittedPointerAdapterPairs, productionFacetedAdapterPairs, emittedForeignValueAdapterPairs
	t.Cleanup(func() {
		emittedPointerAdapterPairs, productionFacetedAdapterPairs, emittedForeignValueAdapterPairs = savedPairs, savedFacets, savedValue
	})
}

// An undecodable payload refuses, as the pointer marker's arm does (GO2CS2014), rather than leaving `new (x)`.
func TestResolveValueAdapterNameMarkersRefusesAnUndecodablePayload(t *testing.T) {
	isolateConverterPathGlobals(t)
	refusals := observeMarkerRefusals(t)
	fileName := filepath.Join(t.TempDir(), "value-adapter-name.cs")

	if err := os.WriteFile(fileName, []byte("var x = new "+valueAdapterNameMarkerPrefix+"not-hex"+valueAdapterNameMarkerSuffix+"(y);\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	resolveValueAdapterNameMarkers([]string{fileName})

	if len(*refusals) != 1 || !strings.Contains((*refusals)[0], "value-adapter-name marker") {
		t.Fatalf("refusals = %v, want one naming the value-adapter-name marker", *refusals)
	}
}

// P3's read of the seat: the interface qualifier is the package CLASS's name less its suffix, as go2cs-gen reads it
// off the symbol (AdapterInterfacePrefix). A package named for a C# keyword has the class event_package, so its
// prefix is event_, never getSanitizedIdentifier's @event, which put an @ inside the identifier
// (`RealClockᴠ@event_Recorder`, CS1526). The ValueAdapterIfaceNameCollision row's event package pins it end to end.
func TestValueAdapterInterfacePrefixIsThePackageClassName(t *testing.T) {
	for packageName, want := range map[string]string{
		"clock":    "clock_",
		"event":    "event_",
		"internal": "internal_",
		"string":   "string_",
	} {
		if got := valueAdapterInterfacePrefix(packageName); got != want {
			t.Errorf("valueAdapterInterfacePrefix(%q) = %q, want %q", packageName, got, want)
		}
	}
}

// A STRUCT in a keyword-named package composes its cast-site name with a verbatim @ (`@event_Thing`, the same C#
// identifier as event_Thing), while the group key is read from the record's class spelling. The lookup ignores the
// leading @, so a colliding group still qualifies its foreign interface.
func TestValueAdapterNameCollisionMatchesAKeywordNamedStructPackage(t *testing.T) {
	isolateConverterPathGlobals(t)
	isolateAdapterPairGlobals(t)

	recordEmittedPointerAdapterPairs([]string{
		"[assembly: GoImplement<event_package.Thing, Shower>]",
		"[assembly: GoImplement<event_package.Thing, other_package.Shower>]",
	})

	composed := "@event_Thing" + ValueAdapterInfix + "Shower"
	fileName := filepath.Join(t.TempDir(), "keyword.cs")

	if err := os.WriteFile(fileName, []byte("x = new "+valueAdapterNameMarker(composed, "other_")+"(c);\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	resolveAdapterNameMarkers([]string{fileName})

	content, err := os.ReadFile(fileName)

	if err != nil {
		t.Fatal(err)
	}

	if want := "x = new @event_Thing" + ValueAdapterInfix + "other_Shower(c);\n"; strings.ReplaceAll(string(content), "\r\n", "\n") != want {
		t.Fatalf("resolved %q, want %q", content, want)
	}
}
