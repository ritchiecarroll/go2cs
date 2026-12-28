// foreignStructs.go - Gbtc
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
)

// packageForeignStructs is the struct types of the package being converted whose values the operating system allocates:
// `var p *T; proc.Call(…, uintptr(unsafe.Pointer(&p)))` (issue 107, part B). resetPackageState clears it.
//
// A T with a pointer field lies in that memory with a word where the C# struct holds a reference, which is the case of a
// C struct under cgo. So it takes that struct's marker (cgoStructMarker), and go2cs-gen gives its pointer fields a getter
// and a setter in place of a `ref`: a read answers a pointer to the address in the word, and a store is seen. No `ref` to
// such a field compiles, so none can be handed on and written behind the setter's back.
var packageForeignStructs map[*types.TypeName]bool

// collectForeignStructs returns the struct types declared in pkg, with a pointer field, that a system call in files
// returns a pointer to, and those they point to in turn.
//
// Only these: a store to a pointer field of a marked struct asks where the struct lies, and no other struct pays for it.
func collectForeignStructs(files []*ast.File, info *types.Info, pkg *types.Package) map[*types.TypeName]bool {
	var result map[*types.TypeName]bool
	var mark func(t types.Type)

	mark = func(t types.Type) {
		named, ok := types.Unalias(t).(*types.Named)

		if !ok || named.Obj().Pkg() != pkg || named.TypeArgs().Len() > 0 || result[named.Obj()] {
			return
		}

		fields, ok := named.Underlying().(*types.Struct)

		if !ok || !structHasPointerField(fields) {
			return
		}

		if result == nil {
			result = map[*types.TypeName]bool{}
		}

		result[named.Obj()] = true

		for i := 0; i < fields.NumFields(); i++ {
			if pointer, isPointer := types.Unalias(fields.Field(i).Type()).(*types.Pointer); isPointer {
				mark(pointer.Elem())
			}
		}
	}

	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)

			if !ok || !syscallFunnelCall(info, call) && !windowsProcCall(info, call) {
				return true
			}

			for _, arg := range call.Args {
				if outer, isPointer := types.Unalias(pointerArgumentType(info, arg)).(*types.Pointer); isPointer {
					if inner, isPointer := types.Unalias(outer.Elem()).(*types.Pointer); isPointer {
						mark(inner.Elem())
					}
				}
			}

			return true
		})
	}

	return result
}

// pointerArgumentType returns the type of x where arg is `uintptr(unsafe.Pointer(x))`, and nil for any other argument.
func pointerArgumentType(info *types.Info, arg ast.Expr) types.Type {
	operand := pointerDerivedArgSource(info, ast.Unparen(arg))

	if operand == nil {
		return nil
	}

	conversion, ok := ast.Unparen(operand).(*ast.CallExpr)

	if !ok || len(conversion.Args) != 1 {
		return nil
	}

	if tv, found := info.Types[conversion.Fun]; !found || !tv.IsType() {
		return nil
	}

	return info.TypeOf(conversion.Args[0])
}

// isForeignStruct reports whether t is one of packageForeignStructs.
func isForeignStruct(t types.Type) bool {
	if len(packageForeignStructs) == 0 || t == nil {
		return false
	}

	named, ok := types.Unalias(t).(*types.Named)
	return ok && packageForeignStructs[named.Obj()]
}

// foreignStructReadThroughParam reports whether body reads or stores `p.f` or `*p` for the parameter (or receiver) obj, a
// pointer to one of packageForeignStructs. Such a parameter is declared as a pointer-typed local
// (addressTakenPointerParams): the usual entry alias is a `ref` to the whole struct, which its memory cannot answer, and
// through the local each `p.f` is the field's own read or store.
func foreignStructReadThroughParam(body *ast.BlockStmt, obj types.Object, info *types.Info) bool {
	pointer, ok := types.Unalias(obj.Type()).(*types.Pointer)

	if !ok || !isForeignStruct(pointer.Elem()) {
		return false
	}

	isParam := func(expr ast.Expr) bool {
		ident, isIdent := ast.Unparen(expr).(*ast.Ident)
		return isIdent && info.Uses[ident] == obj
	}

	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		switch expr := n.(type) {
		case *ast.SelectorExpr:
			// A method of T itself, `p.M()`, takes the pointer; a field, and a method promoted through one, take the struct.
			if selection := info.Selections[expr]; selection != nil && isParam(expr.X) {
				found = found || selection.Kind() == types.FieldVal || len(selection.Index()) > 1
			}
		case *ast.StarExpr:
			found = found || isParam(expr.X)
		}

		return !found
	})

	return found
}

// foreignLayoutMarker is cgoStructMarker's answer, and the same marker for one of packageForeignStructs.
func foreignLayoutMarker(declared types.Type) string {
	if isForeignStruct(declared) {
		return cgoStructMarkerAttr
	}

	return cgoStructMarker(declared)
}

// structHasPointerField reports whether a field of structType is, after aliases, a pointer or an unsafe.Pointer. A
// DEFINED pointer type is not one: its C# type is a wrapper with no accessor of its own.
func structHasPointerField(structType *types.Struct) bool {
	for i := 0; i < structType.NumFields(); i++ {
		switch fieldType := types.Unalias(structType.Field(i).Type()).(type) {
		case *types.Pointer:
			return true
		case *types.Basic:
			if fieldType.Kind() == types.UnsafePointer {
				return true
			}
		}
	}

	return false
}

// foreignStructFieldCopies reports whether a field of type field, read from one of packageForeignStructs and named like a
// member of the pointer's own C# type (`p.Value`, which has no property), reads from the struct's decoded value. Only for
// a pointer or a basic value, whose copy is the whole of it: a store through a copied array would be lost.
func foreignStructFieldCopies(owner, field types.Type) bool {
	if !isForeignStruct(owner) {
		return false
	}

	switch field.Underlying().(type) {
	case *types.Pointer, *types.Basic:
		return true
	}

	return false
}
