// structStandIn.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A field that closes a struct cycle .NET cannot load (structLoadCycleRefusal.go) and whose type is a generic type:
//
//	type Wrap[T any] struct{ items []T }
//	type A struct{ b B }
//	type B struct{ kids Wrap[A] }
//
// The loader refuses the declared type Wrap<A> while A loads, whatever Wrap stores. The field is stored as the same generic type
// over a type outside the cycle, Wrap<EmptyStruct>, and read as Wrap<A> in place (golib's GoTwin.Shape):
//
//	[GoTwinField(typeof(Wrap<A>), "kids")] internal Wrap<EmptyStruct> ᵂkids;
//	[UnscopedRef] internal readonly ref Wrap<A> kids => ref GoTwin.Shape<Wrap<EmptyStruct>, Wrap<A>>(ref Unsafe.AsRef(in ᵂkids));
//
// The two have one layout. Wrap cannot hold an A by value there, since A would hold itself and Go refuses that; a parameter that
// is held by reference only does not move a field. holdsParamByValue asks it all the same, and such a field stays refused.

package main

import (
	"go/types"
)

// fieldTwin is how a field that closes a cycle is stored: as golib's cell (a slice, an array, a map or a channel), or, with a
// standIn, as that type.
type fieldTwin struct {
	standIn types.Type
}

// structStandIn is the type a field of a generic type is stored as: current, or the declared type where current is nil, with each
// type argument that is one of the cycle's types replaced. It is nil where nothing is left to replace, and where an argument has
// no stand-in.
func structStandIn(field loadField, current types.Type, memberKeys map[any]bool) types.Type {
	if current == nil {
		current = field.open
	}

	replaced, ok := standInArguments(current, field.subst, memberKeys)

	if !ok || types.Identical(replaced, current) {
		return nil
	}

	return replaced
}

// standInArguments replaces the members of a cycle among the type arguments of open, at any depth that the loader reads. subst is
// open at the instantiation that the cycle was found in. ok is false where one of them has no stand-in.
func standInArguments(open, subst types.Type, memberKeys map[any]bool) (replaced types.Type, ok bool) {
	argument := func(open, subst types.Type, standIn types.Type) (types.Type, bool) {
		if key, isValue := valueKey(subst); isValue && memberKeys[key] {
			return standIn, standIn != nil
		}

		return standInArguments(open, subst, memberKeys)
	}

	empty := types.NewStruct(nil, nil)

	switch u := types.Unalias(open).(type) {
	case *types.Named:
		s, isNamed := types.Unalias(subst).(*types.Named)

		if !isNamed || s.TypeArgs().Len() != u.TypeArgs().Len() {
			s = u
		}

		if !namedIsValue(u) || u.TypeArgs().Len() == 0 {
			return open, true
		}

		args, changed := make([]types.Type, u.TypeArgs().Len()), false

		for i := range args {
			param := u.Origin().TypeParams().At(i)
			args[i], ok = argument(u.TypeArgs().At(i), s.TypeArgs().At(i), standInFor(u.Origin(), param))

			if !ok {
				return nil, false
			}

			changed = changed || !types.Identical(args[i], u.TypeArgs().At(i))
		}

		if !changed {
			return open, true
		}

		instance, err := types.Instantiate(nil, u.Origin(), args, false)

		return instance, err == nil
	case *types.Slice:
		elem, ok := argument(u.Elem(), sameKind(u, subst).(*types.Slice).Elem(), empty)
		return types.NewSlice(elem), ok
	case *types.Array:
		elem, ok := argument(u.Elem(), sameKind(u, subst).(*types.Array).Elem(), empty)
		return types.NewArray(elem, u.Len()), ok
	case *types.Chan:
		elem, ok := argument(u.Elem(), sameKind(u, subst).(*types.Chan).Elem(), empty)
		return types.NewChan(u.Dir(), elem), ok
	case *types.Map:
		s := sameKind(u, subst).(*types.Map)
		key, keyOK := argument(u.Key(), s.Key(), empty)
		elem, elemOK := argument(u.Elem(), s.Elem(), empty)

		return types.NewMap(key, elem), keyOK && elemOK
	}

	return open, true
}

// standInFor is the type that stands in for an argument of the generic type origin's parameter param: the empty struct, or, where
// the parameter's constraint has methods, the constraint, which C# takes as its own implementation. It is nil where the generic
// type holds the parameter by value, and where its C# clause asks for more than either has: an operator, a slice's or a map's
// interface, or a constraint that names type parameters itself; and where another parameter's constraint names this one,
// `[S ~[]E, E any]`.
func standInFor(origin *types.Named, param *types.TypeParam) types.Type {
	if holdsParamByValue(origin.Underlying(), param, map[heldParam]bool{}) {
		return nil
	}

	for other := range origin.TypeParams().TypeParams() {
		if other == param {
			continue
		}

		for _, named := range append(typeParamTermTypes(other), other.Constraint()) {
			if typeMentionsTypeParam(named, param, map[types.Type]bool{}) {
				return nil
			}
		}
	}

	constraint, ok := param.Constraint().Underlying().(*types.Interface)

	if !ok {
		return nil
	}

	if constraint.NumMethods() == 0 {
		for _, term := range typeParamTermTypes(param) {
			if _, isStruct := term.Underlying().(*types.Struct); !isStruct {
				return nil
			}
		}

		return types.NewStruct(nil, nil)
	}

	if named, isNamed := types.Unalias(param.Constraint()).(*types.Named); isNamed && constraint.IsMethodSet() && named.TypeArgs().Len() == 0 {
		return named
	}

	return nil
}

// heldParam is one question of holdsParamByValue.
type heldParam struct {
	t     types.Type
	param *types.TypeParam
}

// holdsParamByValue reports whether a type with this underlying type holds a value of the type parameter in itself. A slice, a
// map, a channel, a pointer, an interface and a func are references to their elements.
func holdsParamByValue(t types.Type, param *types.TypeParam, seen map[heldParam]bool) bool {
	switch u := types.Unalias(t).(type) {
	case *types.TypeParam:
		return u == param
	case *types.Struct:
		for field := range u.Fields() {
			if holdsParamByValue(field.Type(), param, seen) {
				return true
			}
		}
	case *types.Array:
		return holdsParamByValue(u.Elem(), param, seen)
	case *types.Named:
		if question := (heldParam{u, param}); seen[question] || !namedIsValue(u) {
			return false
		} else {
			seen[question] = true
		}

		for i := range u.TypeArgs().Len() {
			if holdsParamByValue(u.TypeArgs().At(i), param, seen) && holdsParamByValue(u.Origin().Underlying(), u.Origin().TypeParams().At(i), seen) {
				return true
			}
		}

		// A type declared in a generic function can name its parameter with no type argument.
		if u.TypeArgs().Len() == 0 {
			return holdsParamByValue(u.Underlying(), param, seen)
		}
	}

	return false
}
