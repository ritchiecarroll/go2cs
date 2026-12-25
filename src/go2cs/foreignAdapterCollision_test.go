// foreignAdapterCollision_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// An importer that reuses a foreign pointer adapter must name it as the DECLARING package's records collide
// (importedPointerAdapterPrefixes), because the importer's own records never hold the pair. These arms read the
// load side, where that collision is decided; the cast side is guarded by the ForeignAdapterNameCollision row.

package main

import (
	"go/ast"
	"go/types"
	"strconv"
	"testing"
)

// withImportedImplementState runs fn over fresh imported-implement registries, restoring them after: they are
// package-scoped state the real conversion resets per package.
func withImportedImplementState(t *testing.T, fn func()) {
	t.Helper()

	savedPointer := importedPointerImplements
	savedValue := importedValueImplements
	savedForeign := importedForeignInterfaceImplementKeys
	savedPrefixes := importedPointerAdapterPrefixes
	savedRecords := importedImplementRecords

	importedPointerImplements = emptyLike(importedPointerImplements)
	importedValueImplements = emptyLike(importedValueImplements)
	importedForeignInterfaceImplementKeys = emptyLike(importedForeignInterfaceImplementKeys)
	importedPointerAdapterPrefixes = make(map[string]string)
	importedImplementRecords = make(map[string][]importedImplementRecord)

	defer func() {
		importedPointerImplements = savedPointer
		importedValueImplements = savedValue
		importedForeignInterfaceImplementKeys = savedForeign
		importedPointerAdapterPrefixes = savedPrefixes
		importedImplementRecords = savedRecords
	}()

	fn()
}

// emptyLike answers an empty registry of the given registry's type, the value resetPackageState assigns.
func emptyLike[S ~map[K]V, K comparable, V any](_ S) S {
	return make(S)
}

// TestImportedPointerAdapterPrefixesFollowTheDeclaringPackagesCollisions is the defect's load side: objs records
// *Item against two interfaces named Object, so its generator mints Itemжkinds_Object and Itemжmeta_Object, and an
// importer must find those prefixes against the two record keys. Item's third record, against a distinct name, and
// a second struct's lone Object record stay out of the map: they compose bare, as before.
func TestImportedPointerAdapterPrefixesFollowTheDeclaringPackagesCollisions(t *testing.T) {
	lines := []string{
		"[assembly: GoImplement<Item, go.m.kinds_package.Object>(Pointer = true)]",
		"[assembly: GoImplement<Item, go.m.meta_package.Object>(Pointer = true)]",
		"[assembly: GoImplement<Item, go.m.meta_package.Named>(Pointer = true)]",
		"[assembly: GoImplement<Other, go.m.kinds_package.Object>(Pointer = true)]",
	}

	withImportedImplementState(t, func() {
		loadPackageImplementLines(lines, "objs", "m/objs")

		want := map[string]string{
			implementRecordKey("objs", "Item", "go.m.kinds_package.Object", "objs"): "kinds_",
			implementRecordKey("objs", "Item", "go.m.meta_package.Object", "objs"):  "meta_",
		}

		if len(importedPointerAdapterPrefixes) != len(want) {
			t.Fatalf("prefixes %v, want exactly %v", importedPointerAdapterPrefixes, want)
		}

		for key, prefix := range want {
			if got := importedPointerAdapterPrefixes[key]; got != prefix {
				t.Errorf("key %q: prefix %q, want %q", key, got, prefix)
			}

			if !importedPointerImplements.Contains(key) {
				t.Errorf("key %q: the record itself was not loaded", key)
			}
		}
	})
}

// TestImportedPointerAdapterPrefixesLeaveTheLocalMemberBare is the rule's other half: in a colliding group the
// declaring package's OWN interface keeps the bare name (compress/flate's Reader beside io.Reader), so only the
// foreign member takes a prefix.
func TestImportedPointerAdapterPrefixesLeaveTheLocalMemberBare(t *testing.T) {
	lines := []string{
		"[assembly: GoImplement<src, Reader>(Pointer = true)]",
		"[assembly: GoImplement<src, io_package.Reader>(Pointer = true)]",
	}

	withImportedImplementState(t, func() {
		loadPackageImplementLines(lines, "flate", "compress/flate")

		if len(importedPointerAdapterPrefixes) != 1 {
			t.Fatalf("prefixes %v, want only the foreign member", importedPointerAdapterPrefixes)
		}

		if got := importedPointerAdapterPrefixes[implementRecordKey("flate", "src", "io_package.Reader", "flate")]; got != "io_" {
			t.Errorf("foreign member prefix %q, want %q", got, "io_")
		}
	})
}

// TestImportSpecQualifierKeysAnAliasedImportByItsAlias is L3a's root: a file's ambiguous-qualifier bindings are
// read before its imports are visited, so the qualifier comes from the spec. An aliased import binds its alias,
// never its package name; a plain import binds the package name; blank and dot imports bind nothing.
func TestImportSpecQualifierKeysAnAliasedImportByItsAlias(t *testing.T) {
	runtimePkg := types.NewPackage("k8s.io/apimachinery/pkg/util/runtime", "runtime")

	cases := []struct {
		name  string
		alias string
		want  string
	}{
		{"aliased", "utilruntime", "utilruntime"},
		{"plain", "", "runtime"},
		{"blank", "_", ""},
		{"dot", ".", ""},
	}

	for _, c := range cases {
		spec := &ast.ImportSpec{Path: &ast.BasicLit{Value: strconv.Quote(runtimePkg.Path())}}

		if c.alias != "" {
			spec.Name = ast.NewIdent(c.alias)
		}

		if got := importSpecQualifier(spec, runtimePkg); got != c.want {
			t.Errorf("%s import: qualifier %q, want %q", c.name, got, c.want)
		}
	}
}

// TestAmbiguousQualifiersAreKeyedAsTheEmissionSpellsThem holds L3a's near miss: a qualifier the package Δ-renames
// is emitted as the renamed identifier, aliased or not, so the set, the spec lookup and packageInfoQualifier all
// answer the renamed key. The set is read before the renames are computed and respelled after, so a rename of the
// previous package never reaches it.
func TestAmbiguousQualifiersAreKeyedAsTheEmissionSpellsThem(t *testing.T) {
	savedRenames, savedPaths, savedSet := packageImportAliasRenames, importQualifierPaths, ambiguousPackageQualifiers

	t.Cleanup(func() {
		packageImportAliasRenames, importQualifierPaths, ambiguousPackageQualifiers = savedRenames, savedPaths, savedSet
	})

	utilPkg := types.NewPackage("m/a/util", "util")
	modePkg := types.NewPackage("m/c/mode", "mode")

	// One file imports m/a/util plainly, another binds m/c/mode to the same name by alias.
	importQualifierPaths = map[string]map[string]bool{
		"util": {utilPkg.Path(): true, modePkg.Path(): true},
		"mode": {modePkg.Path(): true},
	}

	renamed := ShadowVarMarker + "util"

	t.Run("renamed", func(t *testing.T) {
		packageImportAliasRenames = map[string]string{"util": renamed}
		spellAmbiguousPackageQualifiers()

		if len(ambiguousPackageQualifiers) != 1 || !ambiguousPackageQualifiers[renamed] {
			t.Fatalf("ambiguous %v, want only %q", ambiguousPackageQualifiers, renamed)
		}

		aliased := &ast.ImportSpec{Name: ast.NewIdent("util"), Path: &ast.BasicLit{Value: strconv.Quote(modePkg.Path())}}
		plain := &ast.ImportSpec{Path: &ast.BasicLit{Value: strconv.Quote(utilPkg.Path())}}

		for _, c := range []struct {
			name string
			spec *ast.ImportSpec
			pkg  *types.Package
		}{{"aliased", aliased, modePkg}, {"plain", plain, utilPkg}} {
			if got := importSpecQualifier(c.spec, c.pkg); got != renamed {
				t.Errorf("%s import: qualifier %q, want %q", c.name, got, renamed)
			}
		}

		v := &Visitor{importPathAliases: map[string]string{}}

		if got := v.packageInfoQualifier(utilPkg); got != renamed {
			t.Errorf("packageInfoQualifier %q, want %q", got, renamed)
		}
	})

	t.Run("stale renames", func(t *testing.T) {
		// The same Go-spelled set, respelled under a package that renames nothing: the key follows the renames in force
		// when spellAmbiguousPackageQualifiers runs, never those in force when the set was read.
		packageImportAliasRenames = map[string]string{}
		spellAmbiguousPackageQualifiers()

		if len(ambiguousPackageQualifiers) != 1 || !ambiguousPackageQualifiers["util"] {
			t.Fatalf("ambiguous %v, want only %q", ambiguousPackageQualifiers, "util")
		}
	})
}

// TestQualifierAnotherFileBindsUnderAnotherNameIsRooted holds the three-file shape: one file imports m/one/stats, a
// second imports m/two/stats as st2, and a third, importing neither, names a type of m/two/stats in a record. The
// record's `stats` is the first file's package, so the record is rooted. A package a file binds to the name, and one
// a file dot-imports, keep the using.
func TestQualifierAnotherFileBindsUnderAnotherNameIsRooted(t *testing.T) {
	savedRenames, savedPaths, savedDots := packageImportAliasRenames, importQualifierPaths, importDotPaths

	t.Cleanup(func() {
		packageImportAliasRenames, importQualifierPaths, importDotPaths = savedRenames, savedPaths, savedDots
	})

	packageImportAliasRenames = map[string]string{}

	one := types.NewPackage("m/one/stats", "stats")
	two := types.NewPackage("m/two/stats", "stats")

	cases := []struct {
		name  string
		paths map[string]map[string]bool
		dots  map[string]bool
		pkg   *types.Package
		want  bool
	}{
		{"bound under another name", map[string]map[string]bool{"stats": {one.Path(): true}, "st2": {two.Path(): true}}, nil, two, true},
		{"bound under this name", map[string]map[string]bool{"stats": {one.Path(): true}, "st2": {two.Path(): true}}, nil, one, false},
		{"both bound under this name", map[string]map[string]bool{"stats": {one.Path(): true, two.Path(): true}}, nil, two, false},
		{"dot import", map[string]map[string]bool{"stats": {one.Path(): true}}, map[string]bool{two.Path(): true}, two, false},
		{"no file imports it", map[string]map[string]bool{"stats": {one.Path(): true}}, nil, two, true},
		{"name bound by no file", map[string]map[string]bool{"st2": {two.Path(): true}}, nil, two, false},
	}

	for _, c := range cases {
		importQualifierPaths, importDotPaths = c.paths, c.dots

		v := &Visitor{fileQualifierPaths: map[string]string{}, suppliedAliasTargets: map[string]string{}}

		if got := v.qualifierNamesOtherPackage("stats", c.pkg); got != c.want {
			t.Errorf("%s: qualifierNamesOtherPackage %v, want %v", c.name, got, c.want)
		}
	}
}

// TestKnownIssueSameNamedPackagesNamedByNoImportStayUnrootedPinned pins the two forms the Known issues entry "Two
// packages of one name used by one package, one of them under another name or by a dot import, can fail to build"
// describes. In the first, one file imports m/two/stats as two and no file imports m/one/stats, so a record that
// names a type of m/one/stats says `stats`, which package_info.cs gives to m/two/stats. In the second, one file
// dot-imports m/two/stats and another imports m/one/stats, so a forwarder that names a type of m/two/stats says
// `stats`, which is m/one/stats. Neither record is rooted. The cure of either form turns its line here to true.
func TestKnownIssueSameNamedPackagesNamedByNoImportStayUnrootedPinned(t *testing.T) {
	savedRenames, savedPaths, savedDots := packageImportAliasRenames, importQualifierPaths, importDotPaths

	t.Cleanup(func() {
		packageImportAliasRenames, importQualifierPaths, importDotPaths = savedRenames, savedPaths, savedDots
	})

	packageImportAliasRenames = map[string]string{}

	one := types.NewPackage("m/one/stats", "stats")
	two := types.NewPackage("m/two/stats", "stats")

	cases := []struct {
		name  string
		paths map[string]map[string]bool
		dots  map[string]bool
		pkg   *types.Package
	}{
		{"an alias and a conversion, neither package imported by its name", map[string]map[string]bool{"two": {two.Path(): true}}, nil, one},
		{"a dot import beside a plain import", map[string]map[string]bool{"stats": {one.Path(): true}}, map[string]bool{two.Path(): true}, two},
	}

	for _, c := range cases {
		importQualifierPaths, importDotPaths = c.paths, c.dots

		v := &Visitor{fileQualifierPaths: map[string]string{}, suppliedAliasTargets: map[string]string{}}

		if v.qualifierNamesOtherPackage("stats", c.pkg) {
			t.Errorf("%s: the record is rooted now; move the form out of the Known issues entry and turn this line", c.name)
		}
	}
}
