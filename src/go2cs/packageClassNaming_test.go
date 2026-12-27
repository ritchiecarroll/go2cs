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
			// The version segment stays: two majors of one path declare one name (go.yaml.in/yaml/v2 and
			// /v3 are both `package yaml`), so dropping it would make them one class.
			name:       "stdlib major-version directory keeps its version segment",
			importPath: "math/rand/v2",
			pkgName:    "rand",
			pkgDir:     filepath.Join(goRootSrc, "math", "rand", "v2"),
			expected:   "math.rand.v2.rand_package",
		},
		{
			// The directory stays in the namespace: a name that differs from its directory other than
			// by a version suffix or by case could collide with a sibling's (packageKeepsDirectorySegment).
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
// to keep working there — a /vN directory hosts the parent-named package, beneath its version segment
// as the declaration side composes it.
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

// packageClassPath is the spelling every type REFERENCE takes (getFullyQualifiedTypeName's foreign branch, which a
// GoImplement record is written from), and it must name the class the import alias and the declaration name. A
// module path with no "/" is its own tail to both of those, and packageClassPath skipped it: `module myapp` with a
// root `package clock` declares myapp.clock_package, and the record spelled myapp_package (CS0246, the
// RootPackageName row). The slashed rows are the control, unchanged by the cure.
func TestPackageClassPathAgreesWithTheImportAlias(t *testing.T) {
	saved := importPackageDirs
	defer func() { importPackageDirs = saved }()

	tests := []struct {
		importPath, pkgName, want string
	}{
		{"myapp", "clock", "myapp/clock"},                         // slashless, named unlike the module: keeps the segment
		{"myapp", "myapp", "myapp"},                               // slashless, named for the module
		{"fmt", "fmt", "fmt"},                                     // the stdlib's own slashless shape
		{"myapp", "Myapp", "Myapp"},                               // case only: the tail is replaced, as for a slashed path
		{"clock.v2", "clock", "clock.v2/clock"},                   // slashless name.vN: keeps the segment, as gopkg.in/yaml.v3 does
		{"example.com/myapp", "clock", "example.com/myapp/clock"}, // slashed control
		{"gopkg.in/yaml.v3", "yaml", "gopkg.in/yaml.v3/yaml"},     // name.vN: keeps the version segment
		{"math/rand/v2", "rand", "math/rand/v2/rand"},             // /vN: keeps the version segment
		{"github.com/json-iterator/go", "jsoniter", "github.com/json-iterator/go/jsoniter"},

		// An ordinary package's name may end in _test, with its folder's or alone.
		{"example.com/app/fake_test", "fake_test", "example.com/app/fake_test"},
		{"example.com/app/named", "named_test", "example.com/app/named/named_test"},
	}

	for _, test := range tests {
		t.Run(test.importPath+"|"+test.pkgName, func(t *testing.T) {
			if actual := packageClassPath(test.importPath, test.pkgName); actual != test.want {
				t.Fatalf("packageClassPath(%q, %q) = %q, want %q", test.importPath, test.pkgName, actual, test.want)
			}

			importPackageDirs = map[string]importedPackageMeta{test.importPath: {Name: test.pkgName}}

			alias := convertImportPathToNamespace(test.importPath, PackageSuffix)
			reference := convertImportPathToNamespace(packageClassPath(test.importPath, test.pkgName), PackageSuffix)

			importPackageDirs = map[string]importedPackageMeta{}

			if reference != alias {
				t.Errorf("a type reference names %q where the import alias names %q", reference, alias)
			}
		})
	}
}
