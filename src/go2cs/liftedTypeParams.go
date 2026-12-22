// liftedTypeParams.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"sort"
)

// An anonymous type LIFTED out of a generic declaration closes over that declaration's type parameters
// -- Go 1.26's crypto/x509 `type constraints[T, V any] struct { permitted interface{ query(V) (T, bool) } }`.
// C# has no anonymous types, so the lift is a declaration of its own, and a declaration that names `T`
// and `V` must declare them: `partial interface constraints_permitted<T, V>`, referenced as
// `constraints_permitted<T, V>` wherever the generic struct names it. Lifted without them, both names
// were unbound (CS0246), and crypto/x509 blocked every remaining project of H7 pass 7.

// declaresTypeParams reports whether t is the declaration of a generic type, as opposed to an instantiation of
// one. Lifted, such a type is declared in a function body (`type LI[T any] interface{ String() T }`), and binds
// parameters of its own rather than its surroundings'.
func declaresTypeParams(t types.Type) bool {
	named, ok := t.(*types.Named)

	return ok && named.Origin() == named && named.TypeParams().Len() > 0
}

// liftCapturedTypeParams returns the type parameters t mentions, in their declared order.
func liftCapturedTypeParams(t types.Type) []*types.TypeParam {
	if t == nil {
		return nil
	}

	found := map[*types.TypeParam]bool{}
	seen := map[types.Type]bool{}

	var walk func(types.Type)

	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		switch typ := t.(type) {
		case *types.TypeParam:
			found[typ] = true
		case *types.Pointer:
			walk(typ.Elem())
		case *types.Slice:
			walk(typ.Elem())
		case *types.Array:
			walk(typ.Elem())
		case *types.Map:
			walk(typ.Key())
			walk(typ.Elem())
		case *types.Chan:
			walk(typ.Elem())
		case *types.Tuple:
			for i := 0; i < typ.Len(); i++ {
				walk(typ.At(i).Type())
			}
		case *types.Signature:
			walk(typ.Params())
			walk(typ.Results())
		case *types.Struct:
			for i := 0; i < typ.NumFields(); i++ {
				walk(typ.Field(i).Type())
			}
		case *types.Interface:
			for i := 0; i < typ.NumExplicitMethods(); i++ {
				walk(typ.ExplicitMethod(i).Type())
			}

			for i := 0; i < typ.NumEmbeddeds(); i++ {
				walk(typ.EmbeddedType(i))
			}
		case *types.Named:
			if args := typ.TypeArgs(); args != nil {
				for i := 0; i < args.Len(); i++ {
					walk(args.At(i))
				}
			} else if functionLocalNamed(typ) {
				// A FUNCTION-LOCAL named type closes over the enclosing function's parameters it mentions, which Go
				// spells nowhere (`type getter interface{ Get() T }` in a generic function lifts as `localIface_getter<T>`),
				// so it is walked through: an interface reaching T only through the local interfaces it embeds
				// (`type both interface{ getter; setter }`) lifted binding nothing (CS0246).
				walk(typ.Underlying())

				// Its lift binds the others too (localBoundTypeParams), and so must whatever names it.
				for _, typeParam := range localBoundTypeParams(typ) {
					found[typeParam] = true
				}

				// A generic one also mentions parameters it declares itself (`type LI[T any] interface{ String() T }`),
				// which it captures from nothing.
				for i := 0; i < typ.TypeParams().Len(); i++ {
					delete(found, typ.TypeParams().At(i))
				}
			}
		case *types.Alias:
			walk(types.Unalias(typ))
		}
	}

	walk(t)

	captured := make([]*types.TypeParam, 0, len(found))

	for typeParam := range found {
		captured = append(captured, typeParam)
	}

	sort.Slice(captured, func(i, j int) bool {
		if captured[i].Index() != captured[j].Index() {
			return captured[i].Index() < captured[j].Index()
		}

		return captured[i].Obj().Name() < captured[j].Obj().Name()
	})

	return captured
}

// functionLocalNamed reports whether a named type is declared inside a function rather than at package level.
func functionLocalNamed(named *types.Named) bool {
	obj := named.Obj()

	return obj != nil && obj.Pkg() != nil && obj.Parent() != nil && obj.Parent() != obj.Pkg().Scope()
}

// localBoundTypeParams returns the type parameters in scope where a FUNCTION-LOCAL defined type is declared: a generic
// function's, or its receiver's. A defined type is a type of its own per instantiation of the function that declares
// it, whether or not it names a parameter: with `type key struct{}` in `func keyOf[T any]() any`, keyOf[int]() and
// keyOf[string]() are values of two types. Its lift binds them all (`keyOf_key<T>`); bound to those it names only, it was
// one C# type, whose values compared equal, met in one map key and matched each other's type assertions.
//
// It returns nil for a type that lifts otherwise: one that declares parameters of its own binds those
// (getGenericDefinition), a pointer type has no generic form (genericNamedPointerRefusal.go), and an interface, which is
// no value's dynamic type, binds what it mentions (liftCapturedTypeParams).
func localBoundTypeParams(named *types.Named) []*types.TypeParam {
	if !functionLocalNamed(named) || named.TypeParams().Len() > 0 {
		return nil
	}

	switch named.Underlying().(type) {
	case *types.Pointer, *types.Interface:
		return nil
	}

	var bound []*types.TypeParam

	for scope := named.Obj().Parent(); scope != nil && scope != named.Obj().Pkg().Scope(); scope = scope.Parent() {
		for _, name := range scope.Names() {
			if typeName, ok := scope.Lookup(name).(*types.TypeName); ok {
				if typeParam, isTypeParam := typeName.Type().(*types.TypeParam); isTypeParam {
					bound = append(bound, typeParam)
				}
			}
		}
	}

	return bound
}

// localTypeArgs returns, for a FUNCTION-LOCAL named type that closes over the enclosing function's type parameters
// (`type getter interface{ Get() T }`, `type wrap struct{ gval[T] }`), the parameters its lift declares, in order: its
// C# type arguments (`localIface_getter<T>`, `localWrapped_wrap<T>`), which Go spells nowhere, so an implement record
// takes them as the type's own (genericInterfaceRecordName, openGenericImplementRecordName). An interface lifts with
// what liftCapturedTypeParams finds (visitInterfaceType), any other local type with what localTypeUsedTypeParams finds
// (visitStructType, visitTypeSpec), which binds what an erased parameter's pointer type mentions in its place. It
// returns nil for any other type.
func (v *Visitor) localTypeArgs(t types.Type) []*types.TypeParam {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok || named.TypeArgs().Len() > 0 || !functionLocalNamed(named) {
		return nil
	}

	if isInterfaceType(named) {
		return liftCapturedTypeParams(named.Underlying())
	}

	used := v.localTypeUsedTypeParams(named)

	if len(used) == 0 {
		return nil
	}

	byName := map[string]*types.TypeParam{}

	for _, typeParam := range v.enclosingFuncTypeParams() {
		byName[typeParam.Obj().Name()] = typeParam
	}

	args := make([]*types.TypeParam, 0, len(used))

	for _, name := range used {
		typeParam, found := byName[name]

		if !found {
			return nil
		}

		args = append(args, typeParam)
	}

	return args
}

// capturedLiftKey identifies a capturing lift by the parameter OBJECTS it closes over and its signature:
// the same text is the same type only under the same declaration's parameters.
func capturedLiftKey(captured []*types.TypeParam, signature types.Type) string {
	key := ""

	for _, typeParam := range captured {
		key += fmt.Sprintf("%p,", typeParam.Obj())
	}

	if signature != nil {
		key += "|" + signature.String()
	}

	return key
}

// capturedTypeParamNames is the captured parameters' names, for liftedTypeParamList (visitIdent.go),
// the spelling every lift that binds type parameters shares. As for a lift out of a generic function
// (localTypeUsedTypeParams), the lift carries NO constraint clauses: the enclosing declaration's own
// clauses govern every use, and a lifted interface binding `<T, V>` is legal C# without them.
func capturedTypeParamNames(captured []*types.TypeParam) []string {
	names := make([]string, len(captured))

	for i, typeParam := range captured {
		names[i] = getSanitizedIdentifier(typeParam.Obj().Name())
	}

	return names
}
