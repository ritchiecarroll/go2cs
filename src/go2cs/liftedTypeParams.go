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
	"slices"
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
	captured := mentionedTypeParams(t)

	sort.Slice(captured, func(i, j int) bool {
		if captured[i].Index() != captured[j].Index() {
			return captured[i].Index() < captured[j].Index()
		}

		return captured[i].Obj().Name() < captured[j].Obj().Name()
	})

	return captured
}

// mentionedTypeParams returns the type parameters t mentions, in the order the walk over t meets them, which two types
// of one structure share whatever their parameters are.
func mentionedTypeParams(t types.Type) []*types.TypeParam {
	if t == nil {
		return nil
	}

	var found []*types.TypeParam
	seen := map[types.Type]bool{}

	add := func(typeParam *types.TypeParam) {
		if !slices.Contains(found, typeParam) {
			found = append(found, typeParam)
		}
	}

	drop := func(declared *types.TypeParamList) {
		for typeParam := range declared.TypeParams() {
			found = slices.DeleteFunc(found, func(mentioned *types.TypeParam) bool { return mentioned == typeParam })
		}
	}

	var walk func(types.Type)

	walk = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		switch typ := t.(type) {
		case *types.TypeParam:
			add(typ)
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

				// `box[int]`, with box declared in the generic function, is a type of its own for each instantiation of
				// the function as well (localGenericOuterParams).
				if origin := typ.Origin(); functionLocalNamed(typ) && !listsMentionedParamsOnly(origin) {
					for _, typeParam := range localTypeEnclosingParams(origin) {
						walk(typeParam)
					}
				} else if functionLocalNamed(typ) {
					walk(origin.Underlying())

					drop(origin.TypeParams())
				}
			} else if functionLocalNamed(typ) {
				// A FUNCTION-LOCAL named type of a generic function closes over ALL of that function's parameters,
				// which Go spells nowhere: Go names it with every type argument (`main.getter[int,string]` for
				// `type getter interface{ Get() V }` in `func f[K comparable, V any]`) and each instantiation is a type
				// of its own, so its lift declares them all (localTypeEnclosingParams) and a type mentioning it binds
				// them too. Its own structure is walked as well, which a local type of a function without type
				// parameters reaches nothing through.
				for _, typeParam := range localTypeEnclosingParams(typ) {
					if pointer, erased := staticErasedPointer(typeParam); erased {
						walk(pointer)
					} else {
						add(typeParam)
					}
				}

				walk(typ.Underlying())

				// A generic one also mentions parameters it declares itself (`type LI[T any] interface{ String() T }`),
				// which it captures from nothing.
				drop(typ.TypeParams())
			}
		case *types.Alias:
			walk(types.Unalias(typ))
		}
	}

	walk(t)

	return found
}

// localTypeEnclosingParams returns the type parameters of the function a function-local named type is declared in,
// in declaration order: a generic function's own, or a method's receiver parameters. A type declared in a function
// without type parameters gets none. Nor does a pointer type (`type ptr *int`), whose declaration has no generic form
// (genericNamedPointerRefusal.go): the uses alone took the arguments (CS0308). A local type with parameters of its own
// gets them too (localGenericOuterParams), unless one of its own has the name of an enclosing one, which its C#
// declaration could not list twice. Some generic ones list only those that they mention (listsMentionedParamsOnly).
func localTypeEnclosingParams(named *types.Named) []*types.TypeParam {
	if _, isPointer := named.Underlying().(*types.Pointer); isPointer {
		return nil
	}

	scope := localTypeFuncScope(named)

	if scope == nil {
		return nil
	}

	var params []*types.TypeParam

	for _, name := range scope.Names() {
		if typeName, ok := scope.Lookup(name).(*types.TypeName); ok {
			if typeParam, ok := typeName.Type().(*types.TypeParam); ok && typeParam.Obj() == typeName {
				params = append(params, typeParam)
			}
		}
	}

	sort.Slice(params, func(i, j int) bool { return params[i].Index() < params[j].Index() })

	if len(params) > 0 && listsMentionedParamsOnly(named.Origin()) {
		mentioned := liftCapturedTypeParams(named.Origin().Underlying())
		params = slices.DeleteFunc(params, func(param *types.TypeParam) bool { return !slices.Contains(mentioned, param) })
	}

	for i := range named.TypeParams().Len() {
		for _, param := range params {
			if param.Obj().Name() == named.TypeParams().At(i).Obj().Name() {
				return nil
			}
		}
	}

	return params
}

// listsMentionedParamsOnly reports whether a function-local type with parameters of its own lists, of the enclosing
// function's, only those that it mentions, since its implement records may have to name an instantiation, `getter[int]`,
// and a record can name no T of the function. An interface does: a type without parameters implements `getter[int]` of
// `type getter[E any] interface{ Get() E }`. So does a type with a promoted method over its own parameters: of
// `type wrap[K any] struct{ base[K] }`, with `func (b base[K]) Key() K`, only `wrap[string]` has the method
// `Key() string`. Such a type that mentions none of the function's parameters is one C# type for every instantiation of
// the function (KnownIssues.md).
func listsMentionedParamsOnly(origin *types.Named) bool {
	if origin.TypeParams().Len() == 0 {
		return false
	}

	if isInterfaceType(origin) {
		return true
	}

	methods := types.NewMethodSet(types.NewPointer(origin))

	for i := range methods.Len() {
		if mentionsTypeParam(methods.At(i).Type(), map[types.Type]bool{}) {
			return true
		}
	}

	return false
}

// localGenericOuterParams returns the names of the enclosing function's type parameters that a function-local type with
// parameters of its own declares ahead of them, or nil for any other type. `type box[K any] struct{ k K }` in
// `func f[T any]()` is `f_box<T, K>`, and `box[int]` is `f_box<T, nint>`: Go names it `main.box[string;int]`, with f's
// argument before the semicolon, and `box[int]` of f[int] and of f[string] are two types.
func (v *Visitor) localGenericOuterParams(t types.Type) []string {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok || named.TypeParams().Len() == 0 || !functionLocalNamed(named) {
		return nil
	}

	return v.localTypeUsedTypeParams(named.Origin())
}

// localTypeFuncScope is the FUNCTION scope (the child of a file scope) a function-local named type is declared under.
func localTypeFuncScope(named *types.Named) *types.Scope {
	obj := named.Obj()

	if obj == nil || obj.Pkg() == nil {
		return nil
	}

	pkgScope := obj.Pkg().Scope()

	for scope := obj.Parent(); scope != nil && scope.Parent() != nil; scope = scope.Parent() {
		if scope.Parent().Parent() == pkgScope {
			return scope
		}
	}

	return nil
}

// staticErasedPointer is typeParamErased for a type parameter read outside the emission of its own declaration: a
// plain function's pointer-core parameter (`[P *T]`, collectErasedTypeParams), or a pointer-method idiom parameter
// (shapeWitnessDeclOwning). A METHOD's receiver parameters are erased only by the second rule, since a method declares
// no type parameters of its own.
func staticErasedPointer(typeParam *types.TypeParam) (*types.Pointer, bool) {
	if shapeWitnessDeclOwning(typeParam) != nil {
		return pointerMethodCore(typeParam)
	}

	if receiverTypeParam(typeParam) {
		return nil, false
	}

	return pointerCoreConstraint(typeParam)
}

// receiverTypeParam reports whether a type parameter is a method's receiver parameter: its scope holds the receiver
// variable, whose named type's origin has a method declared over that scope.
func receiverTypeParam(typeParam *types.TypeParam) bool {
	scope := typeParam.Obj().Parent()

	if scope == nil {
		return false
	}

	for _, name := range scope.Names() {
		variable, ok := scope.Lookup(name).(*types.Var)

		if !ok {
			continue
		}

		t := types.Unalias(variable.Type())

		if pointer, ok := t.(*types.Pointer); ok {
			t = types.Unalias(pointer.Elem())
		}

		named, ok := t.(*types.Named)

		if !ok {
			continue
		}

		origin := named.Origin()

		for i := 0; i < origin.NumMethods(); i++ {
			if origin.Method(i).Scope() == scope {
				return true
			}
		}
	}

	return false
}

// functionLocalNamed reports whether a named type is declared inside a function rather than at package level.
func functionLocalNamed(named *types.Named) bool {
	obj := named.Obj()

	return obj != nil && obj.Pkg() != nil && obj.Parent() != nil && obj.Parent() != obj.Pkg().Scope()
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
		return liftCapturedTypeParams(named)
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
