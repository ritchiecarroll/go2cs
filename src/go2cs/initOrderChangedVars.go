// initOrderChangedVars.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the package vars whose value depends on WHEN an initializer reads them: `var total = count` holds what
// the initializers before it left in count, so a copy of a var the package's code changes keeps its place in Go's order.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
)

// packageChangedVars holds the current package's vars its code assigns, takes the address of, or shares the storage of
// through a slice (packageVarMutations).
var packageChangedVars map[*types.Var]bool

// collectChangedPackageVars records packageChangedVars and hands back the analysis it comes from.
func collectChangedPackageVars(fset *token.FileSet, pkg *types.Package, info *types.Info, syntax []*ast.File) (mutated, addressed, aliased map[*types.Var]bool) {
	mutated, addressed, aliased = packageVarMutations(fset, pkg, info, syntax)

	packageChangedVars = maps.Clone(mutated)
	maps.Copy(packageChangedVars, aliased)

	return mutated, addressed, aliased
}

// initializerIsOrdered reports whether a package-var initializer has a place in Go's order that a program can see: it is
// observable (observableInitializer), or it copies a var the package's code changes.
func initializerIsOrdered(info *types.Info, scope *types.Scope, expr ast.Expr) bool {
	var deps []*types.Var

	return observableInitializer(info, scope, expr) ||
		lazyInitializerRefusal(info, scope, expr, &deps) == "" && slices.ContainsFunc(deps, func(dep *types.Var) bool {
			return packageChangedVars[dep] || packageAddressedGlobals[dep]
		})
}
