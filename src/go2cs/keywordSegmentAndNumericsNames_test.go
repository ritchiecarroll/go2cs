// keywordSegmentAndNumericsNames_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "testing"

// TestKeywordDirectorySegmentsAreEscaped holds the C# keywords that are Go keywords too. No Go identifier
// can be spelled one, but a directory segment can (golang/protobuf's ptypes/struct), and both the
// declared namespace and the consumer's imported one are built through the same escape.
func TestKeywordDirectorySegmentsAreEscaped(t *testing.T) {
	for _, word := range []string{
		"break", "case", "const", "continue", "default", "else", "for", "goto", "if", "interface", "return",
		"struct", "switch",
	} {
		if got := getSanitizedImport(word); got != "@"+word {
			t.Errorf("getSanitizedImport(%q) = %q, want %q", word, got, "@"+word)
		}

		if got := getCoreSanitizedIdentifier(word); got != "@"+word {
			t.Errorf("getCoreSanitizedIdentifier(%q) = %q, want %q", word, got, "@"+word)
		}
	}

	// The declaration side: the package `structpb` keeps its `struct` directory segment.
	if got, want := namespaceWithDirectorySegment("go.example.ptypes", "example/ptypes/struct", "structpb", ""), "go.example.ptypes.@struct"; got != want {
		t.Errorf("namespaceWithDirectorySegment = %q, want %q", got, want)
	}

	// The consumer side composes the same dotted path one segment at a time.
	if got, want := getSanitizedImport("example.case.lib"), "example.@case.lib"; got != want {
		t.Errorf("getSanitizedImport(dotted) = %q, want %q", got, want)
	}

	// C# contextual keywords stay bare: they are valid namespace segments.
	for _, word := range []string{"select", "var"} {
		if got := getSanitizedImport(word); got != word {
			t.Errorf("getSanitizedImport(%q) = %q, want it bare", word, got)
		}
	}
}

// TestReservedDirectorySegmentsAgree holds the golib-reserved half of the same root: the declaring side
// Δ-renames a reserved directory element, so the import side must spell it the same way.
func TestReservedDirectorySegmentsAgree(t *testing.T) {
	if got, want := namespaceWithDirectorySegment("go.example", "example/slice", "sl", ""), "go.example.Δslice"; got != want {
		t.Errorf("namespaceWithDirectorySegment = %q, want %q", got, want)
	}

	for _, c := range []struct{ path, suffix, want string }{
		{"example/array/x", PackageSuffix, "example.Δarray.x_package"},
		{"example/type/inner/y", PackageSuffix, "example.Δtype.inner.y_package"},
		{"example/struct/z", PackageSuffix, "example.@struct.z_package"},
		// The CLASS element keeps its spelling, even when a caller hands it with the suffix already on.
		{"example/atomic_package", "", "example.atomic_package"},
		// A composed class reference in a non-final piece is not a reserved directory: it stays as written.
		{"example.com/main_package/x", PackageSuffix, "example.com.main_package.x_package"},
	} {
		if got := convertImportPathToNamespace(c.path, c.suffix); got != c.want {
			t.Errorf("convertImportPathToNamespace(%q, %q) = %q, want %q", c.path, c.suffix, got, c.want)
		}
	}

	// An import ALIAS is spelled by getSanitizedImport, which stays free of the rename.
	if got := getSanitizedImport("slice"); got != "slice" {
		t.Errorf("getSanitizedImport(%q) = %q, want it bare", "slice", got)
	}
}

// TestSystemNumericsTypeNamesAreQualified holds the System.Numerics half of systemCollidingTypeNames: the
// csproj template carries a global `using System.Numerics;`, so a bare local Vector in a file-scope
// record is ambiguous (CS0104, gonum's mat.Vector) unless rooted at the package class. Each name is in the
// set, and, as a type the package declares (the rooting's precondition since the whole-surface set), is rooted.
func TestSystemNumericsTypeNamesAreQualified(t *testing.T) {
	saved := packageSystemCollidingTypeNames
	t.Cleanup(func() { packageSystemCollidingTypeNames = saved })
	packageSystemCollidingTypeNames = map[string][]int{}

	for _, name := range []string{
		"BigInteger", "BitOperations", "Complex", "Matrix3x2", "Matrix4x4", "Plane", "Quaternion", "Vector",
		"Vector2", "Vector3", "Vector4",
	} {
		if !systemCollidingTypeNames.Contains(name) {
			t.Errorf("%s is not in systemCollidingTypeNames", name)
		}

		packageSystemCollidingTypeNames[name] = []int{0}
		record := "GoImplement<" + name + ", fmt_package.Stringer>"
		want := "GoImplement<go.main_package." + name + ", fmt_package.Stringer>"

		if got := qualifySystemCollidingLocalTypeRefs(record, "go.main_package"); got != want {
			t.Errorf("qualifySystemCollidingLocalTypeRefs(%q) = %q, want %q", record, got, want)
		}
	}

	// A name System.Numerics does not declare, and a foreign qualified one, stay as written.
	for _, record := range []string{"GoImplement<Matrix, fmt_package.Stringer>", "GoImplement<mat_package.Vector, fmt_package.Stringer>"} {
		if got := qualifySystemCollidingLocalTypeRefs(record, "go.main_package"); got != record {
			t.Errorf("qualifySystemCollidingLocalTypeRefs(%q) = %q, want it unchanged", record, got)
		}
	}
}
