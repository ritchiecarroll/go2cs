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

// visitUnsafePointerFiles calls visit for each loaded file that can convert to unsafe.Pointer. A file needs neither the import of unsafe
// nor a name of it: the result of a function of another file, `func up(n uintptr) unsafe.Pointer`, or a field or variable of that type,
// converts too. So every file outside the standard library is visited. A load holds the standard library as well, and few of its files
// convert, while a walk over all of them is seconds of a conversion: there it is the files of a package that imports unsafe, or that
// declares, or imports a package that declares, a type that is unsafe.Pointer (`type Ptr = unsafe.Pointer`).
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

		all := packageOutsideGoroot(pkg) || declaresOne(pkg.Types)

		for _, imported := range pkg.Types.Imports() {
			all = all || declaresOne(imported)
		}

		if all {
			for _, file := range pkg.Syntax {
				visit(file, pkg.TypesInfo)
			}
		}
	})
}
