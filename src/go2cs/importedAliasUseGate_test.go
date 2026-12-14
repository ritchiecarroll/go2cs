// importedAliasUseGate_test.go - Gbtc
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

	"golang.org/x/tools/go/packages"
)

// An imported alias PARSED from a dependency's package_info.cs declares its `global using` only once an
// emitted reference has resolved through it, as a derived one does (seat #41). The parsed set is the
// dependency's set FOR THE TARGET GOOS, so emitting it whole made package_info.cs carry every alias the
// target's flavor of the dependency publishes: FieldAccessReinterpret's committed (windows) file declared
// syscallꓸHandle and syscallꓸSockaddr, which the program never names, and the same file built for linux
// failed CS0426 (no ΔHandle in linux's syscall) and CS0305 (linux's ΔSockaddr is generic). Gated on use,
// the emission depends only on what the Go source references, which compiles on every target.
func TestParsedImportedAliasDeclaresOnlyWhenReferenced(t *testing.T) {
	isolateConverterPathGlobals(t)
	fileName := seedAliasCollisionTestInfo(t, t.TempDir())

	resetPackageState(&packages.Package{})
	packageName = "ecdh"
	packageNamespace = "go.crypto"

	// The shape of syscall on windows: a type the consumer references, and two Δ-renamed ones it
	// never names.
	applyExportedTypeAliases([][2]string{
		{"RawSockaddrInet4", "RawSockaddrInet4"},
		{"Handle", ShadowVarMarker + "Handle"},
		{"Sockaddr", ShadowVarMarker + "Sockaddr"},
	}, PackageInfo{PackageName: "syscall", RootPackageName: "syscall", SourceDir: "syscall"})

	if got := getAliasedTypeName("syscall.RawSockaddrInet4"); got != "syscall"+TypeAliasDot+"RawSockaddrInet4" {
		t.Fatalf("a referenced foreign type must render through its alias, got %q", got)
	}

	writePackageInfoFile(fileName, false)

	declarations := strings.Join(emittedImportedAliases(t, fileName), "\n")

	if !strings.Contains(declarations, "syscall"+TypeAliasDot+"RawSockaddrInet4 =") {
		t.Errorf("the referenced alias must be declared:\n%s", declarations)
	}

	for _, unused := range []string{"Handle", "Sockaddr"} {
		if strings.Contains(declarations, "syscall"+TypeAliasDot+unused+" =") {
			t.Errorf("an alias the package never references must not be declared (syscall.%s):\n%s", unused, declarations)
		}
	}
}

// An imported alias's TARGET class keeps a major-version tail as a namespace segment only when the
// package does: math/rand/v2 (`package rand`) and gopkg.in/yaml.v3 (`package yaml`) append the package
// name after the version, while k8s.io/api/autoscaling/v2 (`package v2`, named for its tail) keeps
// no extra segment, exactly as its namespace does (packageKeepsDirectorySegment). Appending there
// named a nonexistent nested class, go.k8s.io.api.autoscaling.v2.v2_package (CS0426).
func TestImportedAliasTargetFollowsTheVersionSegmentRule(t *testing.T) {
	cases := []struct {
		info   PackageInfo
		alias  string
		target string
	}{
		{PackageInfo{PackageName: "math.rand.v2", RootPackageName: "rand", SourceDir: "math/rand/v2"},
			"rand.Other", "go.math.rand.v2.rand_package." + ShadowVarMarker + "Other"},
		{PackageInfo{PackageName: "gopkg.in.yaml.v3", RootPackageName: "yaml", SourceDir: "gopkg.in/yaml.v3"},
			"yaml.Other", "go.gopkg.@in.yaml.v3.yaml_package." + ShadowVarMarker + "Other"},
		{PackageInfo{PackageName: "k8s.io.api.autoscaling.v2", RootPackageName: "v2", SourceDir: "k8s.io/api/autoscaling/v2"},
			"v2.Other", "go.k8s.io.api.autoscaling.v2_package." + ShadowVarMarker + "Other"},
	}

	for _, c := range cases {
		isolateConverterPathGlobals(t)
		resetPackageState(&packages.Package{})
		packageName = "consumer"
		packageNamespace = "go"

		applyExportedTypeAliases([][2]string{{"Other", ShadowVarMarker + "Other"}}, c.info)

		if got := importedTypeAliases[c.alias]; got != c.target {
			t.Errorf("%s: alias %s targets %q, want %q", c.info.PackageName, c.alias, got, c.target)
		}
	}
}
