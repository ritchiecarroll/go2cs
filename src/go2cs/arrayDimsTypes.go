// arrayDimsTypes.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// THE ARRAY-DIMS COMPANION OF A GENERIC TYPE (issue 104). A stack whose Pop has `var zero T` builds a zero of T in a method,
// and a method has no type parameters of its own to carry the length of a `[2]int`. So the TYPE carries it, as a generic
// function does: `partial struct stack<T, Tᴀ> where Tᴀ : IGoArrayDims`, `stack<array<nint>, ᴀ2>` where Go has
// `stack[[2]int]`, and every method and every generic that names `stack[T]` has the companion of its T to name it with.
//
// Only a type of package main takes one: its C# arity is seen by no other assembly. And only where the program instantiates
// it over an unnamed array, so that every other generic type keeps its text. computeArrayDimsFacts finds them: a
// generic type's parameter is a slot there beside a generic function's, and the instantiation of a type passes the need
// and the length on as a call does.

package main

import (
	"fmt"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// arrayDimsGenericTypes is the generic types of the package that can carry a companion, with the slot of each of their type
// parameters, and of each method's name for it, added to owner.
func arrayDimsGenericTypes(handle *packages.Package, isTestFile func(token.Pos) bool, owner map[*types.TypeParam]typeParamSlot) map[*types.TypeName]bool {
	found := map[*types.TypeName]bool{}

	if handle.Types.Name() != "main" {
		return found
	}

	scope := handle.Types.Scope()

	for _, name := range scope.Names() {
		typ, ok := scope.Lookup(name).(*types.TypeName)

		if !ok || typ.IsAlias() || isTestFile(typ.Pos()) {
			continue
		}

		named, ok := typ.Type().(*types.Named)

		// An interface keeps its arity: a type implements it by records that count its parameters.
		if !ok || named.TypeParams().Len() == 0 || types.IsInterface(named) {
			continue
		}

		found[typ] = true

		add := func(list *types.TypeParamList) {
			for i := range list.Len() {
				owner[list.At(i)] = typeParamSlot{typ: typ, index: i}
			}
		}

		add(named.TypeParams())

		for method := range named.Methods() {
			add(method.Signature().RecvTypeParams())
		}
	}

	return found
}

// receiverTypeName is the type that declares the method fn, or nil for a function.
func receiverTypeName(fn *types.Func) *types.TypeName {
	if recv := fn.Signature().Recv(); recv != nil {
		return shapeWitnessReceiverNamed(recv.Type())
	}

	return nil
}

// dimsTypeParams is the type parameters a function's body names: its own, or for a method those of its receiver.
func dimsTypeParams(fn *types.Func) *types.TypeParamList {
	if list := fn.Signature().RecvTypeParams(); list != nil {
		return list
	}

	return fn.Signature().TypeParams()
}

// arrayDimsTypeParams reports the type parameters of the generic type typ that carry a companion, by index.
func (v *Visitor) arrayDimsTypeParams(typ types.Object) []int {
	name, ok := typ.(*types.TypeName)

	if !ok || v.pkg == nil || name.Pkg() != v.pkg || v.pkg.Name() != "main" {
		return nil
	}

	if facts := arrayDimsFactsFor(descriptorCarrierPackage(name.Pkg()), v.arrayDimsInputs()); facts != nil {
		return facts.types[name]
	}

	return nil
}

// arrayDimsTypeNames maps the carrying parameters in list, those of the generic type typ or of one of its methods, to their
// companions' names.
func (v *Visitor) arrayDimsTypeNames(typ types.Object, list *types.TypeParamList) map[*types.TypeParam]string {
	indices := v.arrayDimsTypeParams(typ)

	if len(indices) == 0 {
		return nil
	}

	names := make(map[*types.TypeParam]string, len(indices))

	for _, index := range indices {
		if index < list.Len() {
			names[list.At(index)] = arrayDimsCompanionName(list.At(index).Obj().Name())
		}
	}

	return names
}

// arrayDimsTypeArgs renders the companion arguments that an instantiation of the generic type typ takes after its own.
func (v *Visitor) arrayDimsTypeArgs(typ types.Object, typeArgs *types.TypeList, form shapeWitnessForm) []string {
	var args []string

	for _, index := range v.arrayDimsTypeParams(typ) {
		if index >= typeArgs.Len() {
			continue
		}

		arg := v.arrayDimsCompanionArg(typeArgs.At(index))

		if len(arrayDimsOf(typeArgs.At(index))) > 0 {
			arg = v.shapeWitnessOwnQualifier(arg, form) + arg
		}

		args = append(args, arg)
	}

	return args
}

// recordArrayDimsType has package_info.cs declare the dims type a rendered name uses, in a package where a type carries a
// companion: such a type is named in fields and signatures, where a type private to one function's file could not stand.
func (v *Visitor) recordArrayDimsType(dims []int64) {
	if v.pkg == nil || v.pkg.Name() != "main" {
		return
	}

	facts := arrayDimsFactsFor(descriptorCarrierPackage(v.pkg), v.arrayDimsInputs())

	if facts == nil || len(facts.types) == 0 {
		return
	}

	values := make([]string, len(dims))

	for i, dim := range dims {
		values[i] = strconv.FormatInt(dim, 10)
	}

	name := arrayDimsTypeName(dims)
	shapeWitnessPairs[name] = fmt.Sprintf("public sealed class %s : IGoArrayDims { public static nint[] Dims { get; } = [%s]; }", name, strings.Join(values, ", "))
}

// arrayDimsTypeArity is how many companions the generic type object carries: the extra places an open generic name over it has. The
// facts are the ones of the package being converted (computed as its first file is visited).
func arrayDimsTypeArity(object types.Object) int {
	typ, ok := object.(*types.TypeName)

	if !ok {
		return 0
	}

	arrayDimsFactsCacheLock.Lock()
	defer arrayDimsFactsCacheLock.Unlock()

	if arrayDimsFactsValue == nil || arrayDimsFactsKey != typ.Pkg() {
		return 0
	}

	return len(arrayDimsFactsValue.types[typ])
}
