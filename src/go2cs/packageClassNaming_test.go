// packageClassNaming_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"path/filepath"
	"strings"
	"testing"
)

// The emitted package class is named for the Go PACKAGE, not for the last segment of its import
// path, and an importer has to spell it the same way the declaration does. The two sides disagreed
// for any package whose name differs from its directory and which the namespace builder skipped:
// the standard library used to be skipped wholesale, on the premise that a stdlib package is always
// named for its directory. crypto/x509/internal/macos is `package macOS`, so its importers emitted
// `macos_package` against a declared `macOS_package` — invisible until darwin was built at all,
// then CS0234 in crypto/x509's root_darwin.cs.
//
// This pins the rule rather than the one instance: when the import graph knows a package's name,
// that name is the class segment, wherever the package lives.
func TestImportedPackageClassFollowsPackageName(t *testing.T) {
	goRootSrc := filepath.Join(build.Default.GOROOT, "src")

	saved := importPackageDirs
	defer func() { importPackageDirs = saved }()

	tests := []struct {
		name       string
		importPath string
		pkgName    string
		pkgDir     string
		expected   string
	}{
		{
			name:       "stdlib package named differently from its directory",
			importPath: "crypto/x509/internal/macos",
			pkgName:    "macOS",
			pkgDir:     filepath.Join(goRootSrc, "crypto", "x509", "internal", "macos"),
			expected:   "crypto.x509.@internal.macOS_package",
		},
		{
			name:       "ordinary stdlib package keeps its path segment",
			importPath: "encoding/json",
			pkgName:    "json",
			pkgDir:     filepath.Join(goRootSrc, "encoding", "json"),
			expected:   "encoding.json_package",
		},
		{
			name:       "stdlib major-version directory follows the package name",
			importPath: "math/rand/v2",
			pkgName:    "rand",
			pkgDir:     filepath.Join(goRootSrc, "math", "rand", "v2"),
			expected:   "math.rand.v2.rand_package",
		},
		{
			// The directory stays in the namespace: a name that differs from its directory other than
			// by case could collide with a sibling's (packageKeepsDirectorySegment).
			name:       "module dependency named differently from its directory",
			importPath: "github.com/mattn/go-isatty",
			pkgName:    "isatty",
			pkgDir:     filepath.Join("C:", "gopath", "pkg", "mod", "github.com", "mattn", "go-isatty"),
			expected:   "github.com.mattn.go_isatty.isatty_package",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			importPackageDirs = map[string]importedPackageMeta{
				test.importPath: {Dir: test.pkgDir, Name: test.pkgName},
			}

			if actual := convertImportPathToNamespace(test.importPath, PackageSuffix); actual != test.expected {
				t.Errorf("convertImportPathToNamespace(%q) = %q, want %q\n"+
					"  the importer's spelling of the package class must match the declaration's,\n"+
					"  which is named for the Go package (%q), not for the path tail",
					test.importPath, actual, test.expected, test.pkgName)
			}
		})
	}
}

// The major-version convention is the FALLBACK for when the import graph has no entry, and it has
// to keep working there — a /vN directory hosts the parent-named package, beneath its whole path.
func TestMajorVersionFallbackAppliesWithoutGraphMetadata(t *testing.T) {
	saved := importPackageDirs
	defer func() { importPackageDirs = saved }()

	importPackageDirs = map[string]importedPackageMeta{}

	const expected = "math.rand.v2.rand_package"

	if actual := convertImportPathToNamespace("math/rand/v2", PackageSuffix); actual != expected {
		t.Errorf("convertImportPathToNamespace(\"math/rand/v2\") = %q, want %q with no graph entry",
			actual, expected)
	}
}

// The fallback's two version forms must each agree with the spelling the graph gives the same package, which is
// what its declaration emits. The gopkg.in form (`yaml.v3`, version after a dot) used to fall through to the
// path-derived class gopkg.@in.yaml.v3_package, which no assembly declares (P3's YVN review, NIT 2).
func TestVersionTailFallbackMatchesGraphSpelling(t *testing.T) {
	saved := importPackageDirs
	defer func() { importPackageDirs = saved }()

	for _, test := range []struct {
		importPath, name, expected string
	}{
		{"gopkg.in/yaml.v3", "yaml", "gopkg.@in.yaml.v3.yaml_package"},
		{"gopkg.in/yaml.v2", "yaml", "gopkg.@in.yaml.v2.yaml_package"},
		{"go.yaml.in/yaml/v3", "yaml", "go.yaml.@in.yaml.v3.yaml_package"},
		{"math/rand/v2", "rand", "math.rand.v2.rand_package"},
	} {
		importPackageDirs = map[string]importedPackageMeta{test.importPath: {Name: test.name}}
		withGraph := convertImportPathToNamespace(test.importPath, PackageSuffix)

		importPackageDirs = map[string]importedPackageMeta{}
		withoutGraph := convertImportPathToNamespace(test.importPath, PackageSuffix)

		if withGraph != test.expected || withoutGraph != test.expected {
			t.Errorf("%s: with a graph entry %q, without one %q, want %q for both",
				test.importPath, withGraph, withoutGraph, test.expected)
		}
	}
}

// A known collision, pinned so a change to it is deliberate: under the version-tail rule a dotted tail becomes
// namespace levels, so `P/yaml.v2` and `P/yaml/v2` (both `package yaml`) spell the same class. No real module
// pair of this shape is known, so it is documented (ConversionStrategies, beside the namespace rule), not cured.
func TestDottedAndSlashedVersionTailsShareASpelling(t *testing.T) {
	saved := importPackageDirs
	defer func() { importPackageDirs = saved }()

	importPackageDirs = map[string]importedPackageMeta{
		"example.com/p/yaml.v2": {Name: "yaml"},
		"example.com/p/yaml/v2": {Name: "yaml"},
	}

	const expected = "example.com.p.yaml.v2.yaml_package"

	for _, importPath := range []string{"example.com/p/yaml.v2", "example.com/p/yaml/v2"} {
		if actual := convertImportPathToNamespace(importPath, PackageSuffix); actual != expected {
			t.Errorf("convertImportPathToNamespace(%q) = %q, want today's shared spelling %q", importPath, actual, expected)
		}
	}
}

// An imported package's exported type alias targets its CLASS, which loadImportedTypeAliases derives
// from the package's metadata (importedPackageClassPath) rather than from the type graph. That spelling
// must be the one the type renderer gives the same package's members (renderedPackageNamespace): it used
// to replace the path's final segment with the package name unconditionally, which names
// go.math.rand.rand_package once a version tail keeps its directory, and named the parent's class for a
// directory that differs from its package's name, so an alias read from a published package_info.cs
// targeted a class that no assembly declares.
func TestImportedAliasTargetClassMatchesRenderedClass(t *testing.T) {
	isolateConverterPathGlobals(t)

	for _, tc := range []struct{ importPath, name string }{
		{"fmt", "fmt"},
		{"unicode/utf8", "utf8"},
		{"math/rand/v2", "rand"},            // a /vN tail
		{"gopkg.in/yaml.v3", "yaml"},        // a name.vN tail
		{"go.yaml.in/yaml/v3", "yaml"},      // a module major
		{"example.com/structs/foo1", "foo"}, // a directory named differently from its package
		{"github.com/mattn/go-isatty", "isatty"},
	} {
		info := PackageInfo{ImportPath: tc.importPath, PackageName: strings.ReplaceAll(tc.importPath, "/", "."), RootPackageName: tc.name}
		// Compared as the renderer keys a namespace: keyword escapes (`gopkg.@in`) normalized away.
		got := normalizedAliasNamespace(getCoreSanitizedIdentifier(importedPackageClassPath(info)) + PackageSuffix)
		want := renderedPackageNamespace(tc.importPath, tc.name)

		if got != want {
			t.Errorf("%s (package %s): alias target class %q, rendered class %q", tc.importPath, tc.name, got, want)
		}
	}

	// A module-cache or local module's PackageName is already qualified, ends in the package name and carries
	// no ImportPath (getImportPackageInfo): it is the class path as it stands.
	qualified := PackageInfo{PackageName: "gopkg.@in.yaml.v3.yaml", RootPackageName: "yaml"}

	if got := importedPackageClassPath(qualified); got != qualified.PackageName {
		t.Errorf("qualified %s: alias target class path %q", qualified.PackageName, got)
	}
}
