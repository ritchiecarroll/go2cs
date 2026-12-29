// genericElementProxy.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A constraint proxy whose ELEMENT is generic: `*box[int]` and `*box[string]` as type arguments under
// `[T interface{ Len() int }]`. One proxy class serves every instantiation, generic over the element's own C#
// parameters, as the generic pointer adapter does: `class boxжlenerᴾ<T> : lener` holding `ж<box<T>>`. A call names it at
// the element's arguments, `size<boxжlenerᴾ<nint>>(a)`, which a call inside a generic function can do as well
// (`size<boxжlenerᴾ<T>>(b)`), so the record names the element's DEFINITION: `GoImplement(typeof(box<>), typeof(lener),
// ConstraintProxy = true)`.
//
// The constraint's own type arguments are written over the element's parameters. `[K, V any, S store[K, V]]` called with
// `*cache[int]`, whose method is `Get(string) V`, needs `cacheжstoreᴾ<V> : store<@string, V>`, and the call's arguments
// alone cannot tell a `string` that is the method's own from one that is V. The element's methods can
// (openProxyConstraint). A typeof argument cannot name the element's V, so golib's placeholder types stand for the
// element's parameters by position: `typeof(store<@string, go.golib.GoTypeParameter0>)`.

package main

import (
	"fmt"
	"go/token"
	"go/types"
	"strings"
)

// proxyTypeParameterPlaceholder names golib's placeholder for the proxy element's C# type parameter at a position,
// proxyTypeParameterStandIn its spelling while the record is rendered, which no Go type can share, and
// proxyTypeParameterPlaceholders is how many golib declares.
const (
	proxyTypeParameterPlaceholder  = "go.golib.GoTypeParameter"
	proxyTypeParameterStandIn      = "GoTypeParameter" + NonSelfConstraintProxySuffix
	proxyTypeParameterPlaceholders = 16
)

// proxyElementRecord is the element side of a constraint proxy's record, `item` or `typeof(box<>)`, and the type
// arguments its proxy takes at this use, `<nint>` for a generic element and "" for any other.
func (v *Visitor) proxyElementRecord(elemNamed *types.Named) (record string, typeArgs string) {
	fullName := v.getFullyQualifiedTypeName(elemNamed, false)

	if elemNamed.Obj().Pkg() != v.pkg {
		fullName = convertToCSFullTypeName(fullName)
	}

	csName := convertToCSTypeName(fullName)

	if definition, ok := v.openGenericImplementRecordName(elemNamed, csName); ok {
		rendered := v.getCSharpTypeName(elemNamed)

		if start := strings.IndexByte(rendered, '<'); start >= 0 {
			return definition, rendered[start:]
		}
	}

	return fullName, ""
}

// escapedLocalTypeRef is a constraint-proxy record's type reference with a bare name, one of this package's types, spelled as
// its C# declaration is: a type named `is` or `lock` is `@is` or `@lock` there, and `record` is `Δrecord`. The proxies are
// recorded by Go name.
func escapedLocalTypeRef(ref string) string {
	if token.IsIdentifier(ref) && (nameCollisions[ref] || keywords.Contains(ref)) {
		return getSanitizedIdentifier(ref)
	}

	return ref
}

// overOwnTypeParams is a generic named type instantiated at its own type parameters (`box[T]` for `box[int]`), the form
// one C# declaration serving every instantiation spells, and any other type as it is.
func overOwnTypeParams(named *types.Named) *types.Named {
	params := named.Origin().TypeParams()

	if params.Len() == 0 {
		return named
	}

	args := make([]types.Type, params.Len())

	for i := range params.Len() {
		args[i] = params.At(i)
	}

	if instance, err := types.Instantiate(nil, named.Origin(), args, false); err == nil {
		return instance.(*types.Named)
	}

	return named
}

// openProxyConstraint rewrites a generic constraint closed at one instantiation (`store[string, int]`) over the type
// parameters of the element that satisfies it (`store[string, V]` for `*cache[V]`), read from the element's own methods:
// each method the constraint declares is matched against the element's, which settles every parameter the constraint's
// methods name. unforwardable says why it cannot be: a parameter no method names leaves the proxy's interface open to
// more than one instantiation, and one class cannot be all of them.
func openProxyConstraint(elemNamed, constraint *types.Named) (open *types.Named, unforwardable string) {
	if constraint.TypeArgs().Len() == 0 {
		return constraint, ""
	}

	element := overOwnTypeParams(elemNamed)

	if count := elemNamed.Origin().TypeParams().Len(); count > proxyTypeParameterPlaceholders {
		return nil, fmt.Sprintf("%s has %d type parameters, and a record names at most %d", elemNamed.Obj().Name(), count, proxyTypeParameterPlaceholders)
	}

	origin := constraint.Origin()
	iface, ok := origin.Underlying().(*types.Interface)

	if !ok {
		return nil, fmt.Sprintf("%s is not an interface", origin.Obj().Name())
	}

	bound := make(map[*types.TypeParam]types.Type, origin.TypeParams().Len())

	// The pointer-method idiom's own term settles the parameter it points to (`Setter[Ref]` over `*Ref`).
	if term, ok := interfacePointerTermBesideMethods(iface, 0); ok && !bindTypeParams(term, types.NewPointer(element), bound) {
		return nil, fmt.Sprintf("the constraint's pointer term is not *%s", elemNamed.Obj().Name())
	}

	for i := range iface.NumMethods() {
		method := iface.Method(i)
		found, _, _ := types.LookupFieldOrMethod(types.NewPointer(element), true, method.Pkg(), method.Name())

		if implementation, ok := found.(*types.Func); !ok || !bindTypeParams(method.Type(), implementation.Type(), bound) {
			return nil, fmt.Sprintf("the method %s of %s does not settle the constraint's type arguments", method.Name(), elemNamed.Obj().Name())
		}
	}

	args := make([]types.Type, origin.TypeParams().Len())

	for i := range args {
		param := origin.TypeParams().At(i)

		if args[i] = bound[param]; args[i] == nil {
			return nil, fmt.Sprintf("no method of the constraint names its type parameter %s, so one proxy class cannot stand for every instantiation", param.Obj().Name())
		}
	}

	instance, err := types.Instantiate(nil, origin, args, false)

	if err != nil {
		return nil, err.Error()
	}

	return instance.(*types.Named), ""
}

// placeholderProxyConstraint is an open constraint (openProxyConstraint) with the element's type parameters replaced by
// the stand-ins for golib's placeholders, each at the position the parameter takes among the element's C# ones.
func (v *Visitor) placeholderProxyConstraint(elemNamed, open *types.Named) *types.Named {
	params := make([]*types.TypeParam, 0, elemNamed.Origin().TypeParams().Len())
	position := func(i int) int { return i }

	if elemNamed.Origin().TypeParams().Len() > 0 {
		position = func(i int) int { return shapeWitnessKeptPosition(elemNamed.Origin().Obj(), i) }

		for i := range elemNamed.Origin().TypeParams().Len() {
			params = append(params, elemNamed.Origin().TypeParams().At(i))
		}
	} else {
		params = v.localTypeArgs(elemNamed)
	}

	mapping := make(map[*types.TypeParam]types.Type, len(params))

	for i, param := range params {
		name := types.NewTypeName(param.Obj().Pos(), nil, fmt.Sprintf("%s%d", proxyTypeParameterStandIn, position(i)), nil)
		mapping[param] = types.NewNamed(name, types.NewStruct(nil, nil), nil)
	}

	named, _ := substituteTypeParams(open, mapping).(*types.Named)

	return named
}
