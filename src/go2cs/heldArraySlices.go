// heldArraySlices.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// A STRUCT FOUND THROUGH A SLICE OF ITS ARRAY: for `type T struct { arr [4]int; n int }` and `s := t.arr[:]`,
// `(*T)(unsafe.Pointer(&s[0]))` is t. An array that is not held inline has storage of its own, and a slice has that storage
// alone, so the pointer to its element did not lead to t. Nothing at the cast can tell; the slice expression can, since it
// names t. In Go `t.arr[:]` is `(&t.arr)[:]`, and golib's pointer to the field knows the variable: `inItsPlace()` says where the
// array is, and golib answers every later question about its elements from there (HeldArrays.cs).
//
// So the slice expression is converted as the slice of the field's pointer, `Ꮡt.of(T.Ꮡarr).inItsPlace().slice()`, where a package
// of the load converts an unsafe.Pointer to a pointer to the struct the array is in, or to one that holds it, and that pointer may
// come from an element of such an array. So is a slice of a pointer to an array of the type of such a field, `p[:]` after
// `p := &t.arr`. Everywhere else a slice stays as it is written, `t.arr[..]`, and so does one whose elements alone are used,
// `copy(b, t.arr[:])`.
//
// A package converts before the packages that import it, so a struct that only an importer finds from a slice made here is not seen.

// heldArraySlices are the slice expressions of the package being converted whose operand is the pointer to the array, with the
// operand they were written with.
var heldArraySlices map[*ast.SliceExpr]ast.Expr

// foundHeldArrayOwners are the structs the package being converted, or one it imports, finds from a pointer.
var foundHeldArrayOwners heldArrayOwners

// heldArrayOwner is a struct that has an array and that a package finds from a pointer: to `from`, or nil for a pointer of an
// unknown type, an unsafe.Pointer from elsewhere or a *T of a type parameter.
type heldArrayOwner struct {
	owner types.Type
	from  types.Type
}

// heldArrayOwners are those structs by ownerKey.
type heldArrayOwners map[string][]heldArrayOwner

// packageHeldArrayOwners are the structs each package of one load finds itself. The next load, which has another file set, starts
// anew: `-stdlib` loads every package by itself, and a package kept here keeps its syntax and types.
var (
	packageHeldArrayOwners map[*packages.Package]heldArrayOwners
	heldArrayOwnersLoad    *token.FileSet
)

// sliceHeldArraysThroughTheirPointers rewrites the package's syntax. It follows the inline array admission, whose structs need
// nothing of it.
func sliceHeldArraysThroughTheirPointers(pkg *packages.Package) {
	heldArraySlices, foundHeldArrayOwners = nil, nil

	if heldArrayOwnersLoad != pkg.Fset {
		packageHeldArrayOwners, heldArrayOwnersLoad = map[*packages.Package]heldArrayOwners{}, pkg.Fset
	}

	if pkg.Types == nil || pkg.TypesInfo == nil {
		return
	}

	// What a package converted before it finds is found in this one's variables too. pointed are those a `p *[4]int` of this
	// package may point into.
	owners, pointed := heldArrayOwners{}, heldArrayOwners{}

	packages.Visit([]*packages.Package{pkg}, nil, func(from *packages.Package) {
		for key, found := range ownersFoundBy(from) {
			owners[key] = append(owners[key], found...)

			if from == pkg || namedByAnImporter(found[0].owner, from.Types, pkg.Types) {
				pointed[key] = append(pointed[key], found...)
			}
		}
	})

	if len(owners) == 0 {
		return
	}

	foundHeldArrayOwners = owners
	info := pkg.TypesInfo
	usedUp := map[ast.Expr]bool{}
	views := memoryViews(pkg)

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			for _, operand := range elementsOnlyOperands(n, info) {
				usedUp[ast.Unparen(operand)] = true
			}

			slice, ok := n.(*ast.SliceExpr)

			if !ok || heldArraySlices[slice] != nil || usedUp[slice] {
				return true
			}

			array := slice.X

			if pointer, ok := pointerToHeldArray(slice.X, owners, pointed, info); ok && !views[usedObject(pointer, info)] {
				// `p[:]` is `(*p)[:]`.
				target, _ := pointerOf(info.TypeOf(pointer))
				array = &ast.StarExpr{Star: pointer.Pos(), X: pointer}
				info.Types[array] = types.TypeAndValue{Type: target.Elem()}
			} else if !isHeldArray(slice.X, owners, info) {
				return true
			}

			address := &ast.UnaryExpr{OpPos: slice.X.Pos(), Op: token.AND, X: array}
			info.Types[address] = types.TypeAndValue{Type: types.NewPointer(info.TypeOf(array))}

			if heldArraySlices == nil {
				heldArraySlices = map[*ast.SliceExpr]ast.Expr{}
			}

			heldArraySlices[slice] = slice.X
			slice.X = address

			return true
		})
	}
}

// memoryViews are the variables that are given one value, where they are declared, by a conversion of an unsafe.Pointer that says
// nothing of an array: `q := (*[4]byte)(p)` is a view of the memory at p, as `(*[4]byte)(p)[:]` is.
func memoryViews(pkg *packages.Package) map[types.Object]bool {
	info, views, given := pkg.TypesInfo, map[types.Object]bool{}, map[types.Object]bool{}

	give := func(name ast.Expr) {
		if object := usedObject(name, info); object != nil {
			given[object] = true
		}
	}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				for i, left := range node.Lhs {
					name, _ := left.(*ast.Ident)

					if name == nil || info.Defs[name] == nil {
						give(left)
					} else if len(node.Lhs) == len(node.Rhs) {
						if word, ok := unsafePointerOperand(node.Rhs[i], info); ok {
							_, converted := unsafePointerOperand(word, info)
							views[info.Defs[name]] = !converted
						}
					}
				}
			case *ast.RangeStmt:
				give(node.Key)
				give(node.Value)
			case *ast.UnaryExpr:
				if node.Op == token.AND {
					give(node.X)
				}
			}

			return true
		})
	}

	for object := range given {
		delete(views, object)
	}

	return views
}

// usedObject is the variable that expr names, or nil.
func usedObject(expr ast.Expr, info *types.Info) types.Object {
	if name, ok := ast.Unparen(expr).(*ast.Ident); ok {
		return info.Uses[name]
	}

	return nil
}

// elementsOnlyOperands are the operands of n that n takes the elements or the length of, and nothing else: no pointer to an element
// of `copy(b, t.arr[:])` or `range t.arr[:]` exists afterwards, so such a slice stays as it is written.
func elementsOnlyOperands(n ast.Node, info *types.Info) []ast.Expr {
	switch node := n.(type) {
	case *ast.RangeStmt:
		return []ast.Expr{node.X}
	case *ast.CallExpr:
		if fun := info.Types[node.Fun]; fun.IsType() && len(node.Args) == 1 {
			if basic, ok := fun.Type.Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
				return node.Args
			}

			return nil
		}

		switch builtin := calledBuiltin(node.Fun, info); {
		case builtin == nil:
			return nil
		case slices.Contains([]string{"copy", "clear", "len", "cap"}, builtin.Name()):
			return node.Args
		case builtin.Name() == "append" && node.Ellipsis.IsValid():
			return node.Args[1:]
		}
	}

	return nil
}

// ownersFoundBy are the structs of pkg's conversions `(*S)(p)`, p an unsafe.Pointer, and those they hold by value, that have an
// array.
func ownersFoundBy(pkg *packages.Package) heldArrayOwners {
	if owners, ok := packageHeldArrayOwners[pkg]; ok {
		return owners
	}

	owners := heldArrayOwners{}
	packageHeldArrayOwners[pkg] = owners
	info := pkg.TypesInfo

	if info == nil || pkg.Types == nil || !slices.Contains(pkg.Types.Imports(), types.Unsafe) {
		return owners
	}

	for _, file := range pkg.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)

			if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() || !isUnsafePointerType(info.TypeOf(call.Args[0])) {
				return true
			}

			pointer, ok := info.TypeOf(call.Fun).Underlying().(*types.Pointer)

			if !ok {
				return true
			}

			from := pointeeBehind(call.Args[0], info)

			if from != nil && typeContainsTypeParams(from) {
				from = nil
			}

			byValueStructs(pointer.Elem(), 0, map[string]bool{}, func(t types.Type) {
				if key, ok := ownerKey(t); ok && hasArrayField(t.Underlying().(*types.Struct)) {
					owners[key] = append(owners[key], heldArrayOwner{t, from})
				}
			})

			return true
		})
	}

	return owners
}

// namedByAnImporter reports whether pkg has a name for t, which an imported package finds, and so can take the address of an array in
// it: every program imports runtime at some distance, whose own structs have arrays of every common type. (A method that gives
// the address of an array in a struct that is not exported is not seen.)
func namedByAnImporter(t types.Type, foundBy, pkg *types.Package) bool {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok {
		return slices.Contains(pkg.Imports(), foundBy)
	}

	declaring := named.Obj().Pkg()

	return declaring == pkg || named.Obj().Exported() && slices.Contains(pkg.Imports(), declaring)
}

// ownerKey is inlineTypeKey, where the instances of a generic type are one.
func ownerKey(t types.Type) (string, bool) {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		t = named.Origin()
	}

	return inlineTypeKey(t)
}

func hasArrayField(st *types.Struct) bool {
	for i := range st.NumFields() {
		if _, ok := st.Field(i).Type().Underlying().(*types.Array); ok {
			return true
		}
	}

	return false
}

// pointeeBehind is the pointee type of the pointer an unsafe.Pointer expression is made from, through its moves:
// int for `unsafe.Add(unsafe.Pointer(&s[2]), -16)`. Nil where no pointer is in sight.
func pointeeBehind(expr ast.Expr, info *types.Info) types.Type {
	for {
		expr = ast.Unparen(expr)
		t := info.TypeOf(expr)

		if t == nil {
			return nil
		}

		if pointer, ok := t.Underlying().(*types.Pointer); ok {
			return pointer.Elem()
		}

		switch node := expr.(type) {
		case *ast.BinaryExpr:
			expr = node.X
		case *ast.CallExpr:
			selector, isSelector := ast.Unparen(node.Fun).(*ast.SelectorExpr)

			if len(node.Args) == 0 || !info.Types[node.Fun].IsType() && !(isSelector && info.Uses[selector.Sel] == types.Unsafe.Scope().Lookup("Add")) {
				return nil
			}

			expr = node.Args[0]
		default:
			return nil
		}
	}
}

// isHeldArray reports whether expr is an array in one of owners, a field `t.arr` or a row of one, `t.rows[1]`, with elements that
// one of the owner's pointers may come from.
func isHeldArray(expr ast.Expr, owners heldArrayOwners, info *types.Info) bool {
	t := info.TypeOf(expr)

	if t == nil {
		return false
	}

	array, ok := t.Underlying().(*types.Array)

	if !ok {
		return false
	}

	for {
		expr = ast.Unparen(expr)
		index, ok := expr.(*ast.IndexExpr)

		if !ok {
			break
		}

		if _, ok := info.TypeOf(index.X).Underlying().(*types.Array); !ok {
			return false
		}

		expr = index.X
	}

	selector, ok := expr.(*ast.SelectorExpr)

	if !ok {
		return false
	}

	owner, _, ok := arrayFieldOwner(selector, info)

	if !ok || inlineArrayHeld(owner) {
		return false
	}

	key, ok := ownerKey(owner)

	return ok && slices.ContainsFunc(owners[key], func(found heldArrayOwner) bool {
		return found.from == nil || holdsByValue(array.Elem(), found.from, 0)
	})
}

// isElementOfHeldArray reports whether expr is `&t.arr[i]`, t.arr an array in one of owners.
func isElementOfHeldArray(expr ast.Expr, owners heldArrayOwners, info *types.Info) bool {
	address, ok := ast.Unparen(expr).(*ast.UnaryExpr)

	if !ok || address.Op != token.AND {
		return false
	}

	index, ok := ast.Unparen(address.X).(*ast.IndexExpr)

	return ok && isHeldArray(index.X, owners, info)
}

// unsafePointerOperand is x of `(*T)(x)`, x an unsafe.Pointer, and of `unsafe.Pointer(x)`, x a pointer.
func unsafePointerOperand(expr ast.Expr, info *types.Info) (ast.Expr, bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)

	if !ok || len(call.Args) != 1 || !info.Types[call.Fun].IsType() || isUnsafePointerType(info.TypeOf(call)) == isUnsafePointerType(info.TypeOf(call.Args[0])) {
		return nil, false
	}

	return call.Args[0], true
}

// pointerOf is the pointer type t is, or that a type parameter stands for (`[P *[4]int]`).
func pointerOf(t types.Type) (*types.Pointer, bool) {
	if param, ok := types.Unalias(t).(*types.TypeParam); ok {
		if pointer, ok := pointerCoreConstraint(param); ok {
			return pointer, true
		}

		return typeParamCorePointer(param)
	}

	pointer, ok := t.Underlying().(*types.Pointer)

	return pointer, ok
}

// pointerToHeldArray is the pointer p of `p[:]` or `(*p)[:]` where the array has the type of one in one of pointed.
func pointerToHeldArray(expr ast.Expr, owners, pointed heldArrayOwners, info *types.Info) (ast.Expr, bool) {
	if star, ok := ast.Unparen(expr).(*ast.StarExpr); ok {
		expr = star.X
	}

	// `(*[N]byte)(p)[:n:n]`, p an unsafe.Pointer, is a view of the memory p names (arrayPointerViewDoor.go). But
	// `(*[4]int)(unsafe.Pointer(&t.arr))[:]` is `(&t.arr)[:]`, and `(*[2]int)(unsafe.Pointer(&t.arr[0]))` starts where t.arr does.
	if word, ok := unsafePointerOperand(expr, info); ok {
		pointer, ok := unsafePointerOperand(word, info)

		if !ok {
			return nil, false
		}

		if !types.Identical(info.TypeOf(pointer), info.TypeOf(expr)) {
			return expr, isElementOfHeldArray(pointer, owners, info)
		}

		expr = pointer
	}

	t := info.TypeOf(expr)

	if t == nil {
		return nil, false
	}

	pointer, ok := pointerOf(t)

	if !ok {
		return nil, false
	}

	array, ok := pointer.Elem().Underlying().(*types.Array)

	if !ok {
		return nil, false
	}

	open := typeContainsTypeParams(array.Elem())

	for _, found := range pointed {
		for _, owner := range found {
			if inlineArrayHeld(owner.owner) || owner.from != nil && !open && !holdsByValue(array.Elem(), owner.from, 0) {
				continue
			}

			if hasArrayOf(owner.owner.Underlying().(*types.Struct), pointer.Elem()) {
				return expr, true
			}
		}
	}

	return nil, false
}

// hasArrayOf reports whether a field of st is an array of type t, or has rows of it. An array of a type parameter, in a generic
// struct or function, is any array of that length.
func hasArrayOf(st *types.Struct, t types.Type) bool {
	for i := range st.NumFields() {
		for field := st.Field(i).Type(); ; {
			array, ok := field.Underlying().(*types.Array)

			if !ok {
				break
			}

			if types.Identical(field, t) || (typeContainsTypeParams(field) || typeContainsTypeParams(t)) && array.Len() == t.Underlying().(*types.Array).Len() {
				return true
			}

			field = array.Elem()
		}
	}

	return false
}

// holdsByValue reports whether t is part, or has a part of that type.
func holdsByValue(t, part types.Type, depth int) bool {
	if types.Identical(t, part) {
		return true
	}

	if depth > 10 {
		return false
	}

	switch underlying := t.Underlying().(type) {
	case *types.Array:
		return holdsByValue(underlying.Elem(), part, depth+1)
	case *types.Struct:
		for i := range underlying.NumFields() {
			if holdsByValue(underlying.Field(i).Type(), part, depth+1) {
				return true
			}
		}
	}

	return false
}

// isFoundFromAPointer reports whether t is a struct with an array that the program finds from a pointer, which the address of a field
// of a new struct, `&(&T{}).arr`, must then lead to. Everywhere else the field is a variable of its own: nothing else has the struct.
func isFoundFromAPointer(t types.Type) bool {
	for _, owners := range foundHeldArrayOwners {
		if slices.ContainsFunc(owners, func(found heldArrayOwner) bool { return types.Identical(found.owner, t) }) {
			return true
		}
	}

	return false
}

// heldArraySlice converts a slice expression whose operand sliceHeldArraysThroughTheirPointers made the array's pointer.
func (v *Visitor) heldArraySlice(sliceExpr *ast.SliceExpr) string {
	// The slice panics for a nil pointer itself.
	pointer := strings.TrimSuffix(v.convExpr(sliceExpr.X, nil), ".nilcheck()") + ".inItsPlace()"
	array := types.Unalias(v.info.TypeOf(sliceExpr.X).Underlying().(*types.Pointer).Elem())

	if _, isNamed := array.(*types.Named); isNamed {
		return v.sliceOf(pointer+"."+v.wrapperValueMember(array), sliceExpr)
	}

	// The operand is a primary expression now, as the pointer itself was not.
	through := *sliceExpr
	through.X = &ast.Ident{NamePos: sliceExpr.X.Pos(), Name: "_"}

	return v.anonymousArrayBoxSlice(pointer, &through)
}
