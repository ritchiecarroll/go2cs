// noEscapeIdentity.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

// normalizeNoEscapeIdentitiesInLoad rewrites the body that hides a pointer from Go's escape analysis into the identity
// it is, before anything reads a function body. The runtime's noescape, internal/abi's NoEscape and the many copies of
// them are written
//
//	x := uintptr(p)
//	return unsafe.Pointer(x ^ 0)
//
// and become `return p`; noEscapePtr's `return (*T)(unsafe.Pointer(x ^ 0))` becomes `return (*T)(unsafe.Pointer(p))`.
// In Go the number is the pointer. Here a number names only what has an address, and a variable that holds a pointer
// has none, so the trip through the number lost the variable or was refused (segmentio/encoding's json passes
// noescape(unsafe.Pointer(&p)) for a map or a pointer). There is no escape analysis to hide from.
//
// Only that shape is rewritten: the number is used once, in an exclusive or with the constant 0, in the one result of
// the return statement that follows it. A tree a test variant shares with its production package is rewritten once.
func normalizeNoEscapeIdentitiesInLoad(loaded []*packages.Package) {
	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		if pkg.TypesInfo == nil {
			return
		}

		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(node ast.Node) bool {
				if body, ok := node.(*ast.BlockStmt); ok {
					normalizeNoEscapeIdentity(body, pkg.TypesInfo)
				}

				return true
			})
		}
	})
}

func normalizeNoEscapeIdentity(body *ast.BlockStmt, info *types.Info) {
	if len(body.List) != 2 {
		return
	}

	define, ok := body.List[0].(*ast.AssignStmt)

	if !ok || define.Tok != token.DEFINE || len(define.Lhs) != 1 || len(define.Rhs) != 1 {
		return
	}

	name, ok := define.Lhs[0].(*ast.Ident)

	if !ok || info.Defs[name] == nil {
		return
	}

	number, ok := ast.Unparen(define.Rhs[0]).(*ast.CallExpr)

	if !ok || len(number.Args) != 1 || !info.Types[number.Fun].IsType() || !isUnsafePointerType(info.TypeOf(number.Args[0])) ||
		!types.Identical(types.Unalias(info.TypeOf(number)), types.Typ[types.Uintptr]) {
		return
	}

	result, ok := body.List[1].(*ast.ReturnStmt)

	if !ok || len(result.Results) != 1 {
		return
	}

	// The result, or what its conversions convert, down to unsafe.Pointer(x ^ 0).
	for place := &result.Results[0]; ; {
		conversion, ok := ast.Unparen(*place).(*ast.CallExpr)

		if !ok || len(conversion.Args) != 1 || !info.Types[conversion.Fun].IsType() {
			return
		}

		if isUnsafePointerType(info.TypeOf(conversion)) && isXorZeroOf(conversion.Args[0], info.Defs[name], info) {
			*place = number.Args[0]
			body.List = body.List[1:]
			return
		}

		place = &conversion.Args[0]
	}
}

// isXorZeroOf reports whether expr is `x ^ 0` for the variable x.
func isXorZeroOf(expr ast.Expr, x types.Object, info *types.Info) bool {
	binary, ok := ast.Unparen(expr).(*ast.BinaryExpr)

	if !ok || binary.Op != token.XOR {
		return false
	}

	name, ok := ast.Unparen(binary.X).(*ast.Ident)

	if !ok || info.Uses[name] != x {
		return false
	}

	value := info.Types[binary.Y].Value

	return value != nil && value.Kind() == constant.Int && constant.Sign(value) == 0
}
