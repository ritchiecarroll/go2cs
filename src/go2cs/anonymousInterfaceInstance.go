// anonymousInterfaceInstance.go - Gbtc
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
	"sync"
)

// An interface written in place over a type parameter, `type held[T any] struct{ s interface{ Get() T } }`, lifts to a
// generic C# interface, `held_s<T>` (visitInterfaceType). A value converted to that slot reads the slot's type at the
// site, where Go has substituted the type arguments: `held[int]{s: c}` converts c to `interface{ Get() int }`, another
// go/types object that carries neither the lift's name nor its arguments.
//
// anonymousInterfaceNamed gives such a slot the named view the conversion reads for a declared generic interface: the
// lift's synthetic generic interface (inlineConstraintOrigin, which gives an inline constraint the same view)
// instantiated at the site's arguments. The declaration is found by the position of the interface's first method,
// which substitution keeps, and the arguments by reading the declared methods against the site's.

// declaredCapturedInterfaces indexes, for one package's type information, the interfaces written in place over type
// parameters by the position of their first explicit method.
var (
	declaredCapturedInterfaces     = map[*types.Info]map[token.Pos]*types.Interface{}
	declaredCapturedInterfacesLock sync.Mutex
)

func capturedInterfacesOf(info *types.Info) map[token.Pos]*types.Interface {
	declaredCapturedInterfacesLock.Lock()
	defer declaredCapturedInterfacesLock.Unlock()

	if index, ok := declaredCapturedInterfaces[info]; ok {
		return index
	}

	index := map[token.Pos]*types.Interface{}

	for expr, value := range info.Types {
		if _, written := expr.(*ast.InterfaceType); !written {
			continue
		}

		if iface, ok := value.Type.(*types.Interface); ok && iface.NumExplicitMethods() > 0 && len(liftCapturedTypeParams(iface)) > 0 {
			index[iface.ExplicitMethod(0).Pos()] = iface
		}
	}

	declaredCapturedInterfaces[info] = index

	return index
}

// anonymousInterfaceNamed returns t as the instantiated generic interface its declaration lifts to, when t is an
// interface this package writes in place over type parameters, read at any instantiation of them; t itself otherwise.
func (v *Visitor) anonymousInterfaceNamed(t types.Type) types.Type {
	iface, ok := t.(*types.Interface)

	if !ok || iface.NumExplicitMethods() == 0 || v.info == nil {
		return t
	}

	declared, ok := capturedInterfacesOf(v.info)[iface.ExplicitMethod(0).Pos()]

	if !ok {
		return t
	}

	captured := liftCapturedTypeParams(declared)
	bound := make(map[*types.TypeParam]types.Type, len(captured))

	if !bindTypeParams(declared, iface, bound) {
		return t
	}

	args := make([]types.Type, len(captured))

	for i, param := range captured {
		arg, found := bound[param]

		if _, erased := v.typeParamErased(param); !found || erased {
			return t
		}

		args[i] = arg
	}

	origin, _ := v.inlineConstraintOrigin(declared, captured, "")

	if instance, err := types.Instantiate(nil, origin, args, false); err == nil {
		return instance
	}

	return t
}

// bindTypeParams reads declared against actual, an instantiation of it, and adds each type parameter's argument to
// bound. It reports false where the two differ in shape.
func bindTypeParams(declared, actual types.Type, bound map[*types.TypeParam]types.Type) bool {
	declared, actual = types.Unalias(declared), types.Unalias(actual)

	if param, ok := declared.(*types.TypeParam); ok {
		if existing, seen := bound[param]; seen {
			return types.Identical(existing, actual)
		}

		bound[param] = actual

		return true
	}

	switch typ := declared.(type) {
	case *types.Pointer:
		other, ok := actual.(*types.Pointer)
		return ok && bindTypeParams(typ.Elem(), other.Elem(), bound)
	case *types.Slice:
		other, ok := actual.(*types.Slice)
		return ok && bindTypeParams(typ.Elem(), other.Elem(), bound)
	case *types.Array:
		other, ok := actual.(*types.Array)
		return ok && bindTypeParams(typ.Elem(), other.Elem(), bound)
	case *types.Chan:
		other, ok := actual.(*types.Chan)
		return ok && bindTypeParams(typ.Elem(), other.Elem(), bound)
	case *types.Map:
		other, ok := actual.(*types.Map)
		return ok && bindTypeParams(typ.Key(), other.Key(), bound) && bindTypeParams(typ.Elem(), other.Elem(), bound)
	case *types.Signature:
		other, ok := actual.(*types.Signature)
		return ok && bindTupleTypeParams(typ.Params(), other.Params(), bound) && bindTupleTypeParams(typ.Results(), other.Results(), bound)
	case *types.Struct:
		other, ok := actual.(*types.Struct)

		if !ok || typ.NumFields() != other.NumFields() {
			return false
		}

		for i := range typ.NumFields() {
			if !bindTypeParams(typ.Field(i).Type(), other.Field(i).Type(), bound) {
				return false
			}
		}
	case *types.Interface:
		other, ok := actual.(*types.Interface)

		if !ok || typ.NumExplicitMethods() != other.NumExplicitMethods() || typ.NumEmbeddeds() != other.NumEmbeddeds() {
			return false
		}

		for i := range typ.NumExplicitMethods() {
			if !bindTypeParams(typ.ExplicitMethod(i).Type(), other.ExplicitMethod(i).Type(), bound) {
				return false
			}
		}

		for i := range typ.NumEmbeddeds() {
			if !bindTypeParams(typ.EmbeddedType(i), other.EmbeddedType(i), bound) {
				return false
			}
		}
	case *types.Named:
		other, ok := actual.(*types.Named)

		if !ok || typ.TypeArgs().Len() != other.TypeArgs().Len() {
			return false
		}

		for i := range typ.TypeArgs().Len() {
			if !bindTypeParams(typ.TypeArgs().At(i), other.TypeArgs().At(i), bound) {
				return false
			}
		}
	}

	return true
}

func bindTupleTypeParams(declared, actual *types.Tuple, bound map[*types.TypeParam]types.Type) bool {
	if declared.Len() != actual.Len() {
		return false
	}

	for i := range declared.Len() {
		if !bindTypeParams(declared.At(i).Type(), actual.At(i).Type(), bound) {
			return false
		}
	}

	return true
}

// registerCapturedInterfaceLift records the lift of an interface written in place over type parameters, for a
// conversion to it that a file or a function above the declaration makes (inlineConstraintOrigin's marker).
func registerCapturedInterfaceLift(declared types.Type, liftName string) {
	if iface, ok := declared.(*types.Interface); ok {
		registerConstraintLift(inlineConstraintKey(iface), liftName)
	}
}
