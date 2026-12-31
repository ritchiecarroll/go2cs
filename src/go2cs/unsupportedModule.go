// unsupportedModule.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"

	"golang.org/x/tools/go/packages"
)

// unsupportedPackages names the packages that convert file by file and cannot run, each with the reason and the way out.
// Without the entry the run ends well, and the program fails in the C# build or in the package's initializer, where
// nothing names the module or says what to do.
//
// goccy/go-json: its encoder copies the bytes of a map's values into a []byte and reads them back as values
// (map_collect.go), and .NET has no reference in a byte array; it calls a method through a func value made from the
// method's code address (marshaler.go); and v0.10 reads types through linknames into reflect's *rtype. The package named is
// internal/encoder, which a module that stands in for go-json through a replace directive does not have.
var unsupportedPackages = map[string]string{
	"github.com/goccy/go-json/internal/encoder": "github.com/goccy/go-json cannot run as C#: it keeps values that hold pointers in a " +
		"[]byte. A replace directive with the one-file module go2cs offers makes the program use encoding/json instead " +
		"(docs/KnownIssues.md#some-widely-used-modules-do-not-convert-yet)",
}

// unsupportedPackageRefusal is the error refuseUnsupportedPackage returns.
type unsupportedPackageRefusal struct {
	pkgPath  string
	position string
	text     string
}

func (refusal *unsupportedPackageRefusal) Error() string {
	return fmt.Sprintf("package %s: %s; see the %s diagnostic", refusal.pkgPath, refusal.text, diagnosticUnsupportedPackageRefused)
}

// report prints the refusal as a canonical diagnostic at the package's first file.
func (refusal *unsupportedPackageRefusal) report() {
	reportDiagnostic(refusal.position, diagnosticUnsupportedPackageRefused, refusal.text)
}

// refuseUnsupportedPackage returns the refusal of a package that unsupportedPackages names, or nil.
func refuseUnsupportedPackage(pkg *packages.Package) *unsupportedPackageRefusal {
	text, named := unsupportedPackages[pkg.PkgPath]

	if !named {
		return nil
	}

	refusal := &unsupportedPackageRefusal{pkgPath: pkg.PkgPath, text: text}

	if len(pkg.Syntax) > 0 {
		refusal.position = pkg.Fset.Position(pkg.Syntax[0].Name.Pos()).String()
	}

	return refusal
}
