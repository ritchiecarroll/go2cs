// typeUnification.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// What two types with type parameters have to have in common to be the same type.
//
// bindTypeParams reads a declared type against an instantiation of it, so only the declared side has parameters to bind. Here
// both sides have them: `pair[A, B]`, whose method is `Name() B`, is a `namer` with `Name() string` where B is string, and a
// `getter[K]` with `Name() K` where K is B.

package main

import "go/types"

// typeUnifier collects the bindings of the type parameters it is given. Any other type parameter stands for itself.
type typeUnifier struct {
	// rank orders the parameters that may be bound. Of two parameters that have to be equal, the one with the higher rank is
	// bound to the other.
	rank map[*types.TypeParam]int

	bound map[*types.TypeParam]types.Type
}

func newTypeUnifier(params ...*types.TypeParam) *typeUnifier {
	unifier := &typeUnifier{rank: make(map[*types.TypeParam]int, len(params)), bound: make(map[*types.TypeParam]types.Type)}

	for i, param := range params {
		unifier.rank[param] = i
	}

	return unifier
}

// resolve writes a type with every binding applied.
func (u *typeUnifier) resolve(t types.Type) types.Type {
	// A binding may name parameters that were bound after it. None names itself (unify), so this ends.
	for range len(u.bound) {
		next := substituteTypeParams(t, u.bound)

		if next == t {
			break
		}

		t = next
	}

	return t
}

// unify binds what makes two types identical, and reports false where nothing does.
func (u *typeUnifier) unify(a, b types.Type) bool {
	a, b = types.Unalias(u.resolve(a)), types.Unalias(u.resolve(b))

	if types.Identical(a, b) {
		return true
	}

	if param, other, ok := u.choose(a, b); ok {
		// `T` is never `[]T`.
		if namesTypeParam(other, param) {
			return false
		}

		u.bound[param] = other

		return true
	}

	switch typ := a.(type) {
	case *types.Pointer:
		other, ok := b.(*types.Pointer)
		return ok && u.unify(typ.Elem(), other.Elem())
	case *types.Slice:
		other, ok := b.(*types.Slice)
		return ok && u.unify(typ.Elem(), other.Elem())
	case *types.Array:
		other, ok := b.(*types.Array)
		return ok && typ.Len() == other.Len() && u.unify(typ.Elem(), other.Elem())
	case *types.Chan:
		other, ok := b.(*types.Chan)
		return ok && typ.Dir() == other.Dir() && u.unify(typ.Elem(), other.Elem())
	case *types.Map:
		other, ok := b.(*types.Map)
		return ok && u.unify(typ.Key(), other.Key()) && u.unify(typ.Elem(), other.Elem())
	case *types.Signature:
		other, ok := b.(*types.Signature)
		return ok && typ.Variadic() == other.Variadic() && u.unifyTuples(typ.Params(), other.Params()) && u.unifyTuples(typ.Results(), other.Results())
	case *types.Struct:
		other, ok := b.(*types.Struct)

		if !ok || typ.NumFields() != other.NumFields() {
			return false
		}

		for i := range typ.NumFields() {
			field, otherField := typ.Field(i), other.Field(i)

			if field.Embedded() != otherField.Embedded() || typ.Tag(i) != other.Tag(i) || field.Id() != otherField.Id() || !u.unify(field.Type(), otherField.Type()) {
				return false
			}
		}

		return true
	case *types.Interface:
		other, ok := b.(*types.Interface)

		// The methods of a complete interface are sorted by name.
		if !ok || typ.NumMethods() != other.NumMethods() || !typ.IsMethodSet() || !other.IsMethodSet() {
			return false
		}

		for i := range typ.NumMethods() {
			if typ.Method(i).Id() != other.Method(i).Id() || !u.unify(typ.Method(i).Type(), other.Method(i).Type()) {
				return false
			}
		}

		return true
	case *types.Named:
		other, ok := b.(*types.Named)

		if !ok || typ.Origin() != other.Origin() || typ.TypeArgs().Len() != other.TypeArgs().Len() {
			return false
		}

		for i := range typ.TypeArgs().Len() {
			if !u.unify(typ.TypeArgs().At(i), other.TypeArgs().At(i)) {
				return false
			}
		}

		return typ.TypeArgs().Len() > 0
	}

	return false
}

func (u *typeUnifier) unifyTuples(a, b *types.Tuple) bool {
	if a.Len() != b.Len() {
		return false
	}

	for i := range a.Len() {
		if !u.unify(a.At(i).Type(), b.At(i).Type()) {
			return false
		}
	}

	return true
}

// choose returns the parameter to bind of two types that differ, and what to bind it to.
func (u *typeUnifier) choose(a, b types.Type) (*types.TypeParam, types.Type, bool) {
	paramA, okA := a.(*types.TypeParam)
	paramB, okB := b.(*types.TypeParam)
	rankA, rankB := -1, -1

	if okA {
		if rank, ok := u.rank[paramA]; ok {
			rankA = rank
		}
	}

	if okB {
		if rank, ok := u.rank[paramB]; ok {
			rankB = rank
		}
	}

	switch {
	case rankA < 0 && rankB < 0:
		return nil, nil, false
	case rankA > rankB:
		return paramA, b, true
	default:
		return paramB, a, true
	}
}

// namesTypeParam reports whether a type names one type parameter.
func namesTypeParam(t types.Type, param *types.TypeParam) bool {
	return !types.Identical(substituteTypeParams(t, map[*types.TypeParam]types.Type{param: types.Universe.Lookup("error").Type()}), t)
}
