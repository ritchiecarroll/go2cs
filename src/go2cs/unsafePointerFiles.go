// unsafePointerFiles.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// visitUnsafePointerFiles calls visit for each loaded file that can convert to unsafe.Pointer: one that imports unsafe, or one whose
// package, or a package it imports, declares a type that is unsafe.Pointer (`type Ptr = unsafe.Pointer`). A load holds the standard
// library too, and few of its files do, while a walk over all of them is seconds of a conversion.
func visitUnsafePointerFiles(loaded []*packages.Package, visit func(file *ast.File, info *types.Info)) {
	declares := map[*types.Package]bool{}

	declaresOne := func(pkg *types.Package) bool {
		answer, known := declares[pkg]

		if !known {
			scope := pkg.Scope()

			for _, name := range scope.Names() {
				if typeName, ok := scope.Lookup(name).(*types.TypeName); ok && isUnsafePointerType(typeName.Type()) {
					answer = true
					break
				}
			}

			declares[pkg] = answer
		}

		return answer
	}

	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.TypesInfo == nil || pkg.Types == nil {
			return
		}

		all := declaresOne(pkg.Types)

		for _, imported := range pkg.Types.Imports() {
			all = all || imported != types.Unsafe && declaresOne(imported)
		}

		for _, file := range pkg.Syntax {
			if all || importsUnsafe(file) {
				visit(file, pkg.TypesInfo)
			}
		}
	})
}

func importsUnsafe(file *ast.File) bool {
	for _, spec := range file.Imports {
		if spec.Path.Value == `"unsafe"` || spec.Path.Value == "`unsafe`" {
			return true
		}
	}

	return false
}
