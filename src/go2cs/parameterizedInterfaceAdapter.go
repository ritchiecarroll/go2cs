// parameterizedInterfaceAdapter.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// A type converted to a generic interface with a type parameter that no method of the type settles.
//
// `None{}` is an `Option[T]` for every T, `Some[int]{3}` too, and `one{}`, whose method is `Get() int`, is a `getter[T, int]` for
// every T. So is a type that is converted to an interface declared in a generic function, whose C# declaration takes the
// function's parameters ahead of its own (localGenericOuterParams): `type getter[E any] interface{ Get() E }` in `f[T any]` is
// `f_getter<T, E>`. No partial declaration of the type can implement the interface for each, so go2cs-gen writes an adapter
// class that is generic over the type's own parameters and those the methods leave open:
//
//	class NoneᴠOption<T> : Option<T>          // holds a None
//	class SomeᴠOption<V, T> : Option<T>       // holds a Some<V>
//	class oneᴠgetter<K> : getter<K, nint>     // holds a one
//
// The methods may also ask for an argument of the type's own: `pair[A, B]`, whose method is `Name() B`, is a `namer` with
// `Name() string` only where B is string. A conversion of `pair[T, string]` in a generic function takes an adapter that is
// generic over the parameters left:
//
//	class pairᴠnamer<A> : namer               // holds a pair<A, @string>
//
// One class serves every conversion of the pair, and the cast site names it at its arguments, `new SomeᴠOption<nint, T>(…)`.
//
// The record names both definitions, and then the arguments of each in order, where golib's placeholders stand for the type's
// parameters and, after those, for the interface's open ones:
//
//	GoImplement(typeof(Some<>), typeof(Option<>), InterfaceTypeArguments = new[] { typeof(GoTypeParameter1) })
//	GoImplement(typeof(pair<,>), typeof(namer), StructTypeArguments = new[] { typeof(GoTypeParameter0), typeof(@string) })

package main

import (
	"fmt"
	"go/types"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

// parameterizedInterface is what a conversion to such an interface records and writes.
type parameterizedInterface struct {
	// definition is the record name of the interface side, `typeof(getter<,>)`, or the name of an interface with no parameters.
	definition string

	// interfaceArguments is the interface's arguments as the record spells them. It is nil for an interface with no parameters,
	// and for a type with none that settles none, `GoImplement(typeof(None), typeof(Option<>))`.
	interfaceArguments []string

	// structArguments is the type's own arguments as the record spells them, nil where its methods leave every one open.
	structArguments []string

	// adapterArguments is the adapter's type-argument list at the cast site, `<nint, T>`. It is empty where the methods settle
	// every parameter: the type implements the interface as any other does.
	adapterArguments string
}

// conversionTargetNamed is a conversion target's defined type, the pointee for a pointer target, or nil for an interface or a
// type that is not a defined one.
func conversionTargetNamed(targetType types.Type) *types.Named {
	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok || isInterfaceType(named) {
		return nil
	}

	return named
}

// parameterizedInterfaceAdapter returns the record and the adapter of a conversion whose interface has a parameter that the
// type's methods leave open, or that is declared in a generic function, and of one inside a generic function that the type's
// methods allow at some of its own arguments only. It returns nil for any other pair, and for an interface that is a
// shape-witness carrier, whose C# parameters are not its Go parameters. The adapter of a type that is one takes the type's
// witnesses after the type's parameters, `class sizedᴠOption<V, VΔsizer, T> : Option<T>`.
func (v *Visitor) parameterizedInterfaceAdapter(targetType, interfaceType types.Type, targetTypeName, interfaceTypeName string) *parameterizedInterface {
	target := conversionTargetNamed(targetType)

	if target == nil {
		return nil
	}

	witnesses := shapeWitnessArity(target.Origin().Obj())

	if witnesses != shapeWitnessArityDelta(target.Origin().Obj()) {
		return nil
	}

	iface, ifaceParams, ifaceOuter, ifaceArguments, ok := v.parameterizedInterfaceSide(interfaceType, interfaceTypeName)

	if !ok {
		return nil
	}

	_, targetText, targetIsGeneric := strings.Cut(strings.TrimSuffix(targetTypeName, ">"), "<")
	targetParams, targetOuter := v.declaredTypeParams(target)

	if targetIsGeneric != (len(targetParams) > 0) {
		return nil
	}

	settled, own, ok := typeArgumentsSettledBy(targetType, targetParams, iface, ifaceParams)

	if !ok {
		return nil
	}

	// The interface's arguments may name a carrier over the type's parameters, `boxed[T]`, whose witness no record spells,
	// and a parameter that the methods settle has the witness of what it is settled to.
	if witnesses > 0 && (!placeholdersMeetConstraints(settled) || settlesWitnessed(target, own)) {
		return nil
	}

	siteIsOpen := v.interfaceOverTypeParams(interfaceType)

	// A type at fixed arguments and such an interface keep the closed adapter class (closedCarrier.go).
	if len(own) > 0 && !siteIsOpen && !v.interfaceOverTypeParams(targetType) {
		return nil
	}

	open := len(ifaceParams) - len(settled)

	if len(own) == 0 {
		named, isNamed := types.Unalias(interfaceType).(*types.Named)

		if !isNamed || len(ifaceParams) == 0 {
			return nil
		}

		local := ifaceOuter > 0 || targetOuter > 0 && named.TypeArgs().Len() > 0

		if !targetIsGeneric && !local && !siteIsOpen {
			return nil
		}

		// The interface over the type's own parameters is recorded as such (openInterfaceRecordName), unless an argument has a
		// constraint that no placeholder meets.
		if targetIsGeneric && !local && open == 0 && (!siteIsOpen || placeholdersMeetConstraints(settled)) {
			return nil
		}
	}

	result := &parameterizedInterface{definition: interfaceTypeName}

	if len(ifaceParams) > 0 {
		base, _, _ := strings.Cut(interfaceTypeName, "<")
		result.definition = openGenericImplementRecordPrefix + base + "<" + strings.Repeat(",", len(ifaceParams)-1) + ">)"
	}

	if writesInterface := len(ifaceParams) > 0 && (targetIsGeneric || open < len(ifaceParams)); writesInterface || len(own) > 0 {
		structArguments, interfaceArguments, ok := v.recordTypeArguments(targetParams, witnesses, own, ifaceParams, settled)

		if !ok {
			return nil
		}

		if len(own) > 0 {
			result.structArguments = structArguments
		}

		if writesInterface {
			result.interfaceArguments = interfaceArguments
		}
	}

	if open == 0 && len(own) == 0 {
		return result
	}

	var arguments []string

	if targetIsGeneric && len(own) == 0 {
		arguments = append(arguments, targetText)
	} else if targetIsGeneric {
		targetArguments := splitTopLevelTypes(targetText)

		if len(targetArguments) != len(targetParams)+witnesses {
			return nil
		}

		for i, param := range targetParams {
			if own[param] == nil {
				arguments = append(arguments, strings.TrimSpace(targetArguments[i]))
			}
		}

		for _, witness := range targetArguments[len(targetParams):] {
			arguments = append(arguments, strings.TrimSpace(witness))
		}
	}

	for i, param := range ifaceParams {
		if settled[param] == nil {
			arguments = append(arguments, ifaceArguments[i])
		}
	}

	// `box[string]` as a `namer` names no parameter. Its conversion is closed, unless the type is a local one of a generic
	// function whose parameters it does not take.
	if len(arguments) == 0 {
		return nil
	}

	result.adapterArguments = "<" + strings.Join(arguments, ", ") + ">"

	return result
}

// parameterizedInterfaceSide is the interface of a conversion as it is declared: its methods, the type parameters its C#
// declaration has (outer of them the enclosing function's), and the arguments this conversion gives them. It reports false for
// one whose arguments cannot be told from its declaration.
func (v *Visitor) parameterizedInterfaceSide(interfaceType types.Type, interfaceTypeName string) (iface *types.Interface, params []*types.TypeParam, outer int, arguments []string, ok bool) {
	_, _, hasArguments := strings.Cut(interfaceTypeName, "<")

	switch t := types.Unalias(interfaceType).(type) {
	case *types.Named:
		if iface, ok = t.Origin().Underlying().(*types.Interface); !ok || !hasGoArity(t) {
			return nil, nil, 0, nil, false
		}

		params, outer = v.declaredTypeParams(t)

		for i, param := range params {
			if own := i - (len(params) - t.TypeArgs().Len()); own >= 0 {
				arguments = append(arguments, v.getCSharpTypeName(t.TypeArgs().At(own)))
			} else {
				arguments = append(arguments, v.getCSharpTypeName(param))
			}
		}
	case *types.Interface:
		// One written in place is lifted to an interface over the type parameters it names.
		iface, params = t, liftCapturedTypeParams(t)

		for _, param := range params {
			arguments = append(arguments, v.getCSharpTypeName(param))
		}

		if hasArguments && !strings.HasSuffix(interfaceTypeName, "<"+strings.Join(arguments, ", ")+">") {
			return nil, nil, 0, nil, false
		}
	default:
		return nil, nil, 0, nil, false
	}

	return iface, params, outer, arguments, hasArguments == (len(params) > 0)
}

// hasGoArity reports whether a type's C# declaration has the type parameters of its Go one, and no others.
func hasGoArity(named *types.Named) bool {
	return shapeWitnessArity(named.Origin().Obj()) == 0 && shapeWitnessArityDelta(named.Origin().Obj()) == 0
}

// declaredTypeParams is the type parameters a defined type's C# declaration has, in order: those of the enclosing function
// that a function-local type takes, which outer counts for a type with parameters of its own, and then its own.
func (v *Visitor) declaredTypeParams(named *types.Named) (params []*types.TypeParam, outer int) {
	own := named.Origin().TypeParams()

	if own.Len() == 0 {
		return v.localTypeArgs(named), 0
	}

	for _, name := range v.localGenericOuterParams(named) {
		for _, param := range v.enclosingFuncTypeParams() {
			if param.Obj().Name() == name {
				params = append(params, param)
			}
		}
	}

	outer = len(params)

	for i := range own.Len() {
		params = append(params, own.At(i))
	}

	return params, outer
}

// typeArgumentsSettledBy returns what the two declarations ask of each other's type parameters for the type to implement the
// interface: the argument that each parameter of the interface has to have, and that each parameter of the type has to
// have, over the parameters that are left. A parameter that is absent may be any type. It reports false where no
// arguments make the methods agree.
func typeArgumentsSettledBy(targetType types.Type, targetParams []*types.TypeParam, iface *types.Interface, ifaceParams []*types.TypeParam) (settled, own map[*types.TypeParam]types.Type, ok bool) {
	var over types.Type = overOwnTypeParams(conversionTargetNamed(targetType))

	if _, isPointer := types.Unalias(targetType).(*types.Pointer); isPointer {
		over = types.NewPointer(over)
	}

	// Both may be declared in one generic function and take its parameters, each at its own instantiation: the
	// interface's side is read over parameters of its own.
	renamed := make(map[*types.TypeParam]types.Type, len(ifaceParams))
	params := append([]*types.TypeParam{}, targetParams...)

	for _, param := range ifaceParams {
		name := types.NewTypeName(param.Obj().Pos(), param.Obj().Pkg(), param.Obj().Name(), nil)
		fresh := types.NewTypeParam(name, types.NewInterfaceType(nil, nil))
		renamed[param] = fresh
		params = append(params, fresh)
	}

	unifier := newTypeUnifier(params...)

	for i := range iface.NumMethods() {
		method := iface.Method(i)
		found, _, _ := types.LookupFieldOrMethod(over, false, method.Pkg(), method.Name())

		if implementation, isMethod := found.(*types.Func); !isMethod || !unifier.unify(substituteTypeParams(method.Type(), renamed), implementation.Type()) {
			return nil, nil, false
		}
	}

	// What is settled over a parameter of the interface that stays open is written over the interface's own.
	original := make(map[*types.TypeParam]types.Type, len(ifaceParams))

	for _, param := range ifaceParams {
		original[renamed[param].(*types.TypeParam)] = param
	}

	settled, own = make(map[*types.TypeParam]types.Type), make(map[*types.TypeParam]types.Type)

	for _, param := range ifaceParams {
		if fresh := renamed[param].(*types.TypeParam); unifier.bound[fresh] != nil {
			settled[param] = substituteTypeParams(unifier.resolve(fresh), original)
		}
	}

	for _, param := range targetParams {
		if unifier.bound[param] != nil {
			own[param] = substituteTypeParams(unifier.resolve(param), original)
		}
	}

	return settled, own, true
}

// recordTypeArguments spells the arguments of the type and of the interface for a record: `typeof(nint)` for one the
// methods settle, with golib's placeholders for the type's parameters in it, and the placeholders after those for the
// interface's open ones. An argument that is a generic type with a constraint that a placeholder does not meet, `list[N]`
// for `type list[N number] []N`, is written as its definition and then its own arguments (definitionNotation). It reports
// false where a record cannot carry them: more parameters than golib has placeholders, or a constraint inside a type that
// has no definition. The type's witnesses, which follow its parameters, take the placeholders before the interface's.
func (v *Visitor) recordTypeArguments(targetParams []*types.TypeParam, witnesses int, own map[*types.TypeParam]types.Type, ifaceParams []*types.TypeParam, settled map[*types.TypeParam]types.Type) (structArguments, interfaceArguments []string, ok bool) {
	// Both sides may name the parameters of one enclosing function (typeArgumentsSettledBy), so an open one of the
	// interface that is the type's as well stands under a parameter of its own.
	mapping := make(map[*types.TypeParam]types.Type, len(targetParams)+len(ifaceParams))
	openArguments := make(map[*types.TypeParam]types.Type, len(ifaceParams))
	count := 0

	standIn := func(param *types.TypeParam) types.Type {
		name := types.NewTypeName(param.Obj().Pos(), nil, fmt.Sprintf("%s%d", proxyTypeParameterStandIn, count), nil)
		count++

		return types.NewNamed(name, types.NewStruct(nil, nil), nil)
	}

	for _, param := range targetParams {
		mapping[param] = standIn(param)
	}

	count += witnesses

	for _, param := range ifaceParams {
		if settled[param] == nil {
			openArguments[param] = standIn(param)

			if mapping[param] == nil {
				mapping[param] = openArguments[param]
			}
		}
	}

	if count > proxyTypeParameterPlaceholders {
		return nil, nil, false
	}

	spell := func(over, placeholder types.Type) ([]string, bool) {
		argument := placeholder

		if over != nil {
			if argument = substituteTypeParams(over, mapping); mentionsTypeParam(argument, map[types.Type]bool{}) {
				return nil, false
			}
		}

		name := convertToCSTypeName(v.getFullyQualifiedTypeName(argument, false))
		name = strings.ReplaceAll(name, proxyTypeParameterStandIn, proxyTypeParameterPlaceholder)

		if over == nil || placeholderMeetsConstraints(over, map[types.Type]bool{}) {
			return []string{name}, true
		}

		return definitionNotation(name)
	}

	for _, param := range targetParams {
		argument, ok := spell(own[param], mapping[param])

		if !ok {
			return nil, nil, false
		}

		structArguments = append(structArguments, argument...)
	}

	for i := range witnesses {
		structArguments = append(structArguments, fmt.Sprintf("%s%d", proxyTypeParameterPlaceholder, len(targetParams)+i))
	}

	for _, param := range ifaceParams {
		argument, ok := spell(settled[param], openArguments[param])

		if !ok {
			return nil, nil, false
		}

		interfaceArguments = append(interfaceArguments, argument...)
	}

	return structArguments, interfaceArguments, true
}

// placeholdersMeetConstraints reports whether the arguments that the methods settle can be written over golib's placeholders
// as they are.
func placeholdersMeetConstraints(settled map[*types.TypeParam]types.Type) bool {
	for _, argument := range settled {
		if !placeholderMeetsConstraints(argument, map[types.Type]bool{}) {
			return false
		}
	}

	return true
}

// definitionNotation writes a C# type that names a placeholder as the definition of its generic type and then each of its
// arguments, `list<>` and `GoTypeParameter0` for `list<GoTypeParameter0>`: C# checks no constraint of a definition. It reports
// false for one that is no generic type, such as the tuple of a func type's results.
func definitionNotation(name string) ([]string, bool) {
	base, arguments, isGeneric := strings.Cut(name, "<")

	if !strings.Contains(name, proxyTypeParameterPlaceholder) || !isGeneric && strings.Contains(base, proxyTypeParameterPlaceholder) {
		return []string{name}, true
	}

	arguments, closed := strings.CutSuffix(arguments, ">")

	if !isGeneric || !closed || strings.ContainsAny(base, "()[]") || strings.ContainsAny(arguments, "()[]") {
		return nil, false
	}

	parts := splitTopLevelTypes(arguments)
	notation := []string{base + "<" + strings.Repeat(",", len(parts)-1) + ">"}

	for _, part := range parts {
		inner, ok := definitionNotation(strings.TrimSpace(part))

		if !ok {
			return nil, false
		}

		notation = append(notation, inner...)
	}

	return notation, true
}

// parameterizedRecordTarget is the record name of the type's side, its definition where it is generic.
func (v *Visitor) parameterizedRecordTarget(targetType types.Type, targetTypeName string, pointerTarget bool) string {
	recordName := openGenericImplementRecordPrefix + targetTypeName + ")"

	if strings.Contains(targetTypeName, "<") {
		definition, ok := v.openGenericImplementRecordName(targetType, targetTypeName)

		if !ok {
			return ""
		}

		recordName = definition
	}

	if pointerTarget {
		recordName = PointerPrefix + "<" + recordName + ">"
	}

	return recordName
}

// recordParameterizedInterfaceImplementation records the pair. Every conversion of it records the same arguments, since they
// are read from the two declarations. Called under packageLock.
func recordParameterizedInterfaceImplementation(parameterized *parameterizedInterface, recordName string) {
	if implementations, exists := interfaceImplementations[parameterized.definition]; exists {
		implementations.Add(recordName)
	} else {
		interfaceImplementations[parameterized.definition] = hashset.NewHashSet([]string{recordName})
	}

	key := closedCarrierPairKey(parameterized.definition, recordName)

	if parameterized.interfaceArguments != nil {
		interfaceRecordTypeArguments[key] = parameterized.interfaceArguments
	}

	if parameterized.structArguments != nil {
		structRecordTypeArguments[key] = parameterized.structArguments
	}

	// An adapter class is written for the pair itself: the type's implementation of a wider interface does not give it.
	if parameterized.adapterArguments != "" {
		adapterClassImplementations.Add(parameterized.definition + "|" + recordName)
	}
}

// recordTypeArgumentList is the part of a definition record that writes the arguments of one of its sides, or "" for none:
// `, StructTypeArguments = new[] { typeof(go.golib.GoTypeParameter0), typeof(@string) }`. The writer's qualify spells a type of the
// package from its assembly attributes.
func recordTypeArgumentList(property string, arguments []string, qualify func(string) string) string {
	if len(arguments) == 0 {
		return ""
	}

	spelled := make([]string, len(arguments))

	for i, argument := range arguments {
		spelled[i] = "typeof(" + qualify(argument) + ")"
	}

	return ", " + property + " = new[] { " + strings.Join(spelled, ", ") + " }"
}

// settlesWitnessed reports whether the methods settle a type parameter that the type's C# declaration has a witness for.
func settlesWitnessed(target *types.Named, own map[*types.TypeParam]types.Type) bool {
	decl := shapeWitnessDeclFor(target.Origin().Obj())

	for param := range own {
		if index := param.Index(); decl != nil && decl.tps[index] != nil && target.Origin().TypeParams().At(index) == param {
			return true
		}
	}

	return false
}
