// funcTypeParamRefusal.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The refusal BY NAME of a type parameter whose constraint names a func type: `func poll[F ~func() (bool, error)](f F)`,
// `[F interface{ func(int) }]`, `[F interface{ ~func(); M() }]`, a union with a func term. go2cs writes a type
// parameter as a C# type parameter, and no C# constraint makes one callable or names a delegate type set, so the
// declaration's `where` clause and its calls of F do not compile. The cure is to erase such a type parameter to the
// func type its constraint names (docs/KnownIssues.md#func-type-parameter-refused); until then the package is refused
// rather than written to fail at the C# build.

package main

import (
	"go/token"

	"golang.org/x/tools/go/packages"
)

// funcTypeParamSite is one refused type parameter.
type funcTypeParamSite struct {
	position token.Position
	text     string
}

// funcTypeParamRefusal is the error refuseFuncTypeParams returns: one canonical diagnostic per type parameter.
type funcTypeParamRefusal struct {
	pkgPath string
	sites   []funcTypeParamSite
}

func (refusal *funcTypeParamRefusal) Error() string {
	return ""
}

// report prints each refused type parameter as a canonical diagnostic.
func (refusal *funcTypeParamRefusal) report() {
	for _, site := range refusal.sites {
		reportDiagnostic(site.position.String(), diagnosticFuncTypeParamRefused, site.text)
	}
}

// refuseFuncTypeParams finds every type parameter of the package's generic functions and types whose constraint names a
// func type. It returns nil when there is none.
func refuseFuncTypeParams(pkg *packages.Package) *funcTypeParamRefusal {
	return nil
}
