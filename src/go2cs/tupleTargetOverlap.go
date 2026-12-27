// tupleTargetOverlap.go - Gbtc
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
	"slices"
)

// Go stores the targets of a parallel assignment from left to right: `a, a[0] = d, 10` stores all of a, and then its
// first element. A whole array or struct that is copied in place is stored after the C# tuple assignment
// (valueAssignInPlace), so a later target that lies within it, or holds it, is stored after it too.

// targetStep is one step from a variable to a part of it: a field (field), an element (index) or what a pointer points
// to. deref is set where the step leaves the variable: a pointer's, and an element of a slice.
type targetStep struct {
	field *types.Var
	index ast.Expr
	deref bool
}

// targetPath is the variable a store target is rooted at, nil where it is no variable (`f().x`), and the steps from it.
type targetPath struct {
	root  *types.Var
	steps []targetStep
}

// direct reports whether the target lies within its root variable: no step leaves it through a pointer or a slice.
func (path targetPath) direct() bool {
	return path.root != nil && !slices.ContainsFunc(path.steps, func(step targetStep) bool { return step.deref })
}

// targetPathOf reads the path of a store target.
func (v *Visitor) targetPathOf(target ast.Expr) targetPath {
	switch expr := ast.Unparen(target).(type) {
	case *ast.Ident:
		root, _ := v.info.ObjectOf(expr).(*types.Var)
		return targetPath{root: root}
	case *ast.StarExpr:
		return v.targetPathOf(expr.X).through(targetStep{deref: true})
	case *ast.IndexExpr:
		base := v.info.TypeOf(expr.X)

		if base == nil {
			return targetPath{}
		}

		path := v.targetPathOf(expr.X)

		if pointer, isPointer := base.Underlying().(*types.Pointer); isPointer {
			base, path = pointer.Elem(), path.through(targetStep{deref: true})
		}

		_, isArray := base.Underlying().(*types.Array)
		return path.through(targetStep{index: expr.Index, deref: !isArray})
	case *ast.SelectorExpr:
		selection, isSelection := v.info.Selections[expr]

		if !isSelection {
			// A variable of another package, `pkg.Var`.
			root, _ := v.info.ObjectOf(expr.Sel).(*types.Var)
			return targetPath{root: root}
		}

		path, holder := v.targetPathOf(expr.X), selection.Recv()

		for _, index := range selection.Index() {
			if pointer, isPointer := holder.Underlying().(*types.Pointer); isPointer {
				holder, path = pointer.Elem(), path.through(targetStep{deref: true})
			}

			structType, isStruct := holder.Underlying().(*types.Struct)

			if !isStruct {
				return targetPath{}
			}

			field := structType.Field(index)
			path, holder = path.through(targetStep{field: field}), field.Type()
		}

		return path
	}

	return targetPath{}
}

func (path targetPath) through(step targetStep) targetPath {
	return targetPath{root: path.root, steps: append(slices.Clip(path.steps), step)}
}

// targetsCanOverlap reports whether a store to one target can reach storage of the other. A map element is a value of
// its own, which no other target lies in.
func (v *Visitor) targetsCanOverlap(first, second ast.Expr) bool {
	if v.isMapElement(first) || v.isMapElement(second) {
		return false
	}

	firstPath, secondPath := v.targetPathOf(first), v.targetPathOf(second)
	bothDirect := firstPath.direct() && secondPath.direct()

	if firstPath.root != nil && firstPath.root == secondPath.root {
		for i := range min(len(firstPath.steps), len(secondPath.steps)) {
			one, other := firstPath.steps[i], secondPath.steps[i]

			// Two fields of one struct, or two elements of one array, are apart, and so is all that lies within them. Past a
			// further pointer or slice only the types tell.
			if one.field != other.field || one.index != nil && other.index != nil && v.indexesDiffer(one.index, other.index) {
				within := targetPath{root: firstPath.root, steps: firstPath.steps[i+1:]}
				withinOther := targetPath{root: firstPath.root, steps: secondPath.steps[i+1:]}

				if within.direct() && withinOther.direct() {
					return false
				}

				break
			}
		}

		if bothDirect {
			return true
		}
	} else if bothDirect {
		return false
	}

	if v.isOutOfReach(firstPath) || v.isOutOfReach(secondPath) {
		return false
	}

	firstType, secondType := v.info.TypeOf(first), v.info.TypeOf(second)

	if firstType == nil || secondType == nil {
		return false
	}

	return typeHoldsValueOf(firstType, secondType) || typeHoldsValueOf(secondType, firstType)
}

// isUnboxedLocal reports whether object is a local variable or a parameter whose address nothing holds.
func (v *Visitor) isUnboxedLocal(object *types.Var) bool {
	return object.Parent() != nil && object.Pkg() != nil && object.Parent() != object.Pkg().Scope() && !v.identEscapesHeap[object]
}

// isOutOfReach reports whether a target that goes through a pointer or a slice cannot lie in this one: a local variable
// that has no box and is no array or struct. A slice of a local array points into it, box or no box.
func (v *Visitor) isOutOfReach(path targetPath) bool {
	if len(path.steps) > 0 || path.root == nil || !v.isUnboxedLocal(path.root) || v.hasArrayCore(path.root.Type()) {
		return false
	}

	_, isStruct := path.root.Type().Underlying().(*types.Struct)
	return !isStruct
}

func (v *Visitor) isMapElement(target ast.Expr) bool {
	index, isIndex := ast.Unparen(target).(*ast.IndexExpr)

	if !isIndex {
		return false
	}

	base := v.info.TypeOf(index.X)

	if base == nil {
		return false
	}

	_, isMap := base.Underlying().(*types.Map)
	return isMap || isTypeParamMap(base)
}

// earlierTargetStoresMap reports whether target is a map element and one of the targets ahead of it can store the map
// itself, `m, m["k"] = t, 10`: Go reads the map before it stores anything, so the element goes into the old map.
func (v *Visitor) earlierTargetStoresMap(earlier []ast.Expr, target ast.Expr) bool {
	if !v.isMapElement(target) {
		return false
	}

	container := ast.Unparen(target).(*ast.IndexExpr).X

	return slices.ContainsFunc(earlier, func(other ast.Expr) bool {
		return v.targetsCanOverlap(other, container)
	})
}

func isTypeParamMap(t types.Type) bool {
	typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam)
	return isTypeParam && typeParamMapCore(typeParam) != nil
}

// indexesDiffer reports whether two indexes are constants of different values.
func (v *Visitor) indexesDiffer(first, second ast.Expr) bool {
	one, other := v.info.Types[first].Value, v.info.Types[second].Value
	return one != nil && other != nil && !constant.Compare(constant.ToInt(one), token.EQL, constant.ToInt(other))
}

// typeHoldsValueOf reports whether a value of type holder can hold one of type part in its own storage: as itself, as a
// field or as an element of an array. A pointer conversion can put two types of one underlying type over one value, and
// a type parameter can be any type.
func typeHoldsValueOf(holder, part types.Type) bool {
	if types.Identical(holder.Underlying(), part.Underlying()) {
		return true
	}

	if _, isTypeParam := types.Unalias(part).(*types.TypeParam); isTypeParam {
		return true
	}

	if _, isTypeParam := types.Unalias(holder).(*types.TypeParam); isTypeParam {
		return true
	}

	switch underlying := holder.Underlying().(type) {
	case *types.Array:
		return typeHoldsValueOf(underlying.Elem(), part)
	case *types.Struct:
		for field := range underlying.Fields() {
			if typeHoldsValueOf(field.Type(), part) {
				return true
			}
		}
	}

	return false
}

// targetKeepsItsLocation reports whether a store target names the same location after the statement's own stores as
// before them, so that the target can be written after them as it stands: a part of a variable, or of what a local
// pointer points to, whose indexes are constants or local variables. A pointer or an index that the statement stores,
// or that anything can reach through a pointer, does not count, and neither does a pointer or a slice read on the way.
func (v *Visitor) targetKeepsItsLocation(target ast.Expr, targets []ast.Expr) bool {
	path := v.targetPathOf(target)

	if path.root == nil {
		return false
	}

	keepsValue := func(object *types.Var) bool {
		return v.isUnboxedLocal(object) && !slices.ContainsFunc(targets, func(other ast.Expr) bool {
			ident, isIdent := ast.Unparen(other).(*ast.Ident)
			return isIdent && v.info.ObjectOf(ident) == object
		})
	}

	for i, step := range path.steps {
		if step.deref {
			if _, isPointer := path.root.Type().Underlying().(*types.Pointer); i > 0 || !isPointer || !keepsValue(path.root) {
				return false
			}
		}

		if step.index == nil || v.info.Types[step.index].Value != nil {
			continue
		}

		index, isIdent := ast.Unparen(step.index).(*ast.Ident)

		if !isIdent {
			return false
		}

		if object, isVar := v.info.ObjectOf(index).(*types.Var); !isVar || !keepsValue(object) {
			return false
		}
	}

	return true
}
