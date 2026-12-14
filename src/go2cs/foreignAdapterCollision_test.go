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

	importedPointerImplements = emptyLike(importedPointerImplements)
	importedValueImplements = emptyLike(importedValueImplements)
	importedForeignInterfaceImplementKeys = emptyLike(importedForeignInterfaceImplementKeys)
	importedPointerAdapterPrefixes = make(map[string]string)

	defer func() {
		importedPointerImplements = savedPointer
		importedValueImplements = savedValue
		importedForeignInterfaceImplementKeys = savedForeign
		importedPointerAdapterPrefixes = savedPrefixes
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
