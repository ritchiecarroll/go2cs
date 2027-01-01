// foreignPairStructConversion.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

// foreignPairStructConversion renders an explicit conversion between two struct types that BOTH belong
// to other packages, `lib.Pitch(o)` with o an `other.Pitch`. Go converts the two because their fields
// are identical. C# has one unrelated type per declaration, and a conversion operator must be declared
// by one of its two types; both are closed assemblies here, so neither can host one and the cast the
// converter emits for every other named target, `(lib.Pitch)o`, binds nothing (CS0030).
//
// The pair is recorded as any other conversion is, and go2cs-gen writes ONE static function for it in
// the converting package's class (ImplicitConvGenerator, ForeignPairFunction):
//
//	internal static lib.Pitch libꓸPitch(other.Pitch src) => new lib.Pitch(src.Hz);
//
// and the site calls it, `libꓸPitch(o)`. The function is named as Go names its target, package then
// type; a second source type overloads the same name. Its operand is evaluated once, as Go's is.
//
// The route is taken only where the function can be written and nothing else already converts:
//
//   - both types are declared with a struct type literal. A type written over another named type,
//     `type Tag locale.Locale`, converts to and from that base by its own operator, and two such types
//     convert through the bases (foreignDefinedStructConversion below);
//   - neither is generic, and neither is this package's own type (a local side hosts the operator);
//   - every field is exported. An unexported field of another package is out of this package's
//     reach in C# as it is by name in Go, and that pair keeps its cast, which names the site;
//   - an unnamed struct type that a field's type holds is one C# type on both sides (foreignStructsShareLifts).
//     Each package can lift its own for one, and the function would need a second conversion per field.
func (v *Visitor) foreignPairStructConversion(callExpr *ast.CallExpr) (string, bool) {
	if len(callExpr.Args) != 1 {
		return "", false
	}

	tv, ok := v.info.Types[callExpr.Fun]

	if !ok || !tv.IsType() {
		return "", false
	}

	arg := callExpr.Args[0]
	target, source := v.foreignLiteralStruct(tv.Type), v.foreignLiteralStruct(v.info.TypeOf(arg))

	if (target == nil) != (source == nil) && v.foreignUnnamedStructPair(tv.Type, v.info.TypeOf(arg)) {
		return v.foreignStructMoveCall(tv.Type, v.info.TypeOf(arg), v.convExpr(arg, nil))
	}

	if target == nil || source == nil {
		return v.foreignDefinedStructConversion(tv.Type, arg)
	}

	if !v.foreignStructsShareLifts(target.Obj().Pkg(), source.Obj().Pkg(), target) {
		return "", false
	}

	if types.Identical(target, source) {
		return "", false
	}

	// The package under test is part of this assembly when its suite is recompiled with it, so its type hosts the
	// operator, and go2cs-gen writes no function: the pair is recorded, and the cast binds that operator.
	if v.recompiledWithTests(target) || v.recompiledWithTests(source) {
		v.recordStructConversion(target, source)
		return "", false
	}

	// The function builds its result from the operand's fields; the copy Go converts is taken where the
	// result is transferred (structConversionCopy.go).
	return v.foreignPairFunctionCall(target, source, func() string { return v.convExpr(arg, nil) })
}

// recompiledWithTests reports a type of the package under test in an external test package that is compiled together
// with that package's own sources: the recompile model, the one that keeps the package's path in testPackagePath
// (packageUnderTestPath).
func (v *Visitor) recompiledWithTests(named *types.Named) bool {
	return v.options.testExternalVariant && v.options.testProductionPath == "" && named.Obj().Pkg().Path() == v.options.testPackagePath
}

// recompiledClassQualifier returns the class of the package under test, with its dot, for an external test package that is
// compiled together with that package's own sources, and "" for every other conversion.
func (o Options) recompiledClassQualifier() string {
	if !o.testExternalVariant || o.testProductionPath != "" || o.testPackageName == "" {
		return ""
	}

	return "global::" + packageNamespace + "." + getSanitizedImport(o.testPackageName+PackageSuffix) + "."
}

// foreignPairFunctionCall calls the function go2cs-gen writes for the pair, and records the pair for it.
func (v *Visitor) foreignPairFunctionCall(target, source *types.Named, operand func() string) (string, bool) {
	functionName, ok := v.foreignPairFunctionName(target)

	if !ok {
		return "", false
	}

	v.recordStructConversion(target, source)

	return functionName + "(" + operand() + ")", true
}

// recordStructConversion records a pair for which go2cs-gen writes the operator, or the function.
func (v *Visitor) recordStructConversion(target, source *types.Named) {
	sourceName, targetName := v.getCSharpTypeName(source), v.getCSharpTypeName(target)

	packageLock.Lock()

	if conversions, exists := implicitConversions[sourceName]; exists {
		conversions.Add(targetName)
	} else {
		implicitConversions[sourceName] = hashset.NewHashSet([]string{targetName})
	}

	packageLock.Unlock()

	v.recordConversionPackageUsing(source)
	v.recordConversionPackageUsing(target)
}

// foreignDefinedStructConversion renders a conversion between two struct types of which one is written over
// a type of another package, `tea.KeyReleaseMsg(k)` with k a `tea.KeyPressMsg`, both `type … Key` there.
// Neither has an operator for the other, but each converts to and from the type it is written over, so the
// value goes up to the type both come from and down again, a cast for each step:
// `(tea.KeyReleaseMsg)(tea.Key)k`. Two types that end at different struct literals have those two converted
// between, by the pair's function, or by the operator of the one that is this package's own.
//
// One step alone is the cast the converter writes anyway. So is a conversion with one of this package's
// struct literals, whose operator is declared here (go2cs-gen builds the other side through its definitions).
func (v *Visitor) foreignDefinedStructConversion(targetType types.Type, arg ast.Expr) (string, bool) {
	up, down := v.structDefinitions(v.info.TypeOf(arg)), v.structDefinitions(targetType)

	if len(up) == 0 || len(down) == 0 {
		return "", false
	}

	local := func(named *types.Named) bool { return named.Obj().Pkg() == v.pkg }
	endsLocal := func(definitions []*types.Named) bool { return local(definitions[len(definitions)-1]) }

	// A type of this package over another package's, `type Mine tea.KeyPressMsg`, has no members here for an operator.
	overForeign := func(definitions []*types.Named) bool { return local(definitions[0]) && !endsLocal(definitions) }

	if (endsLocal(up) || endsLocal(down)) && !overForeign(up) && !overForeign(down) {
		return "", false
	}

	i, j, shared := len(up)-1, len(down)-1, false

	for at, definition := range up {
		if to := slices.IndexFunc(down, func(other *types.Named) bool { return types.Identical(definition, other) }); to >= 0 {
			i, j, shared = at, to, true
			break
		}
	}

	if shared && i+j < 2 {
		return "", false
	}

	cast := func(converted string, to *types.Named) string {
		v.recordConversionPackageUsing(to)
		return "(" + v.getCSharpTypeName(to) + ")" + converted
	}

	climbed := func() string {
		converted := v.convExpr(arg, nil)

		if v.needsParentheses(arg) {
			converted = "(" + converted + ")"
		}

		for _, definition := range up[1 : i+1] {
			converted = cast(converted, definition)
		}

		return converted
	}

	var converted string

	switch source, target := up[i], down[j]; {
	case shared:
		converted = climbed()
	case !v.isStructLiteralType(source) || !v.isStructLiteralType(target):
		return "", false
	case local(source) || local(target):
		v.recordStructConversion(target, source)
		converted = cast(climbed(), target)
	case v.foreignLiteralStruct(source) == nil || v.foreignLiteralStruct(target) == nil,
		!v.foreignStructsShareLifts(target.Obj().Pkg(), source.Obj().Pkg(), target):
		return "", false
	default:
		called, ok := v.foreignPairFunctionCall(target, source, climbed)

		if !ok || j == 0 {
			return called, ok
		}

		converted = called
	}

	for j--; j >= 0; j-- {
		converted = cast(converted, down[j])
	}

	// Wrapped as every cast is, for a selector or a call after it; a whole expression drops the pair again.
	return "(" + converted + ")", true
}

// structDefinitions is t and the named types it is written over, one after the other, down to the one written
// with a struct literal or the last that can be followed: struct types, none generic. Any other type answers nil.
func (v *Visitor) structDefinitions(t types.Type) []*types.Named {
	var definitions []*types.Named

	for t != nil {
		named, ok := types.Unalias(t).(*types.Named)

		if !ok || named.Obj().Pkg() == nil || named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0 {
			break
		}

		if _, isStruct := named.Underlying().(*types.Struct); !isStruct {
			break
		}

		definitions = append(definitions, named)
		t, _ = writtenTypeSpecRHS(named.Obj())
	}

	return definitions
}

// isStructLiteralType reports whether named is written with a struct type literal.
func (v *Visitor) isStructLiteralType(named *types.Named) bool {
	rhs, found := writtenTypeSpecRHS(named.Obj())
	return found && isUnnamedStruct(rhs)
}

// foreignLiteralStruct returns t as a named struct type one side of a foreign pair can be: declared by
// ANOTHER package with a struct type literal, not generic, every field exported. Any other type answers nil.
func (v *Visitor) foreignLiteralStruct(t types.Type) *types.Named {
	if t == nil {
		return nil
	}

	named, ok := types.Unalias(t).(*types.Named)

	if !ok || named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0 {
		return nil
	}

	obj := named.Obj()

	if obj == nil || obj.Pkg() == nil || obj.Pkg() == v.pkg {
		return nil
	}

	structType, ok := named.Underlying().(*types.Struct)

	if !ok {
		return nil
	}

	if !v.isStructLiteralType(named) {
		return nil
	}

	for i := 0; i < structType.NumFields(); i++ {
		if !structType.Field(i).Exported() {
			return nil
		}
	}

	return named
}

// foreignStructsShareLifts reports whether every unnamed struct type that a field of t's struct holds, behind a pointer, a
// map or a func type as well, is the same C# type in the packages a and b, which each declare a struct with those fields.
// One package has one C# type for it, and two have one when both name the same package's lift. The empty struct is golib's
// everywhere.
func (v *Visitor) foreignStructsShareLifts(a, b *types.Package, t types.Type) bool {
	if a == b {
		return true
	}

	structType, ok := t.Underlying().(*types.Struct)

	if !ok {
		return false
	}

	for field := range structType.Fields() {
		if !everyUnnamedStruct(field.Type(), func(held *types.Struct) bool {
			inA, nameInA := v.liftNamedIn(a, held)
			inB, nameInB := v.liftNamedIn(b, held)

			return isEmptyStructType(held) || inA != nil && inA == inB && nameInA == nameInB
		}) {
			return false
		}
	}

	return true
}

// liftNamedIn is the lift that the C# of another package names for st: its own, or that of the first of its imports that has
// one (importedStructLiftSource, asked for that package).
func (v *Visitor) liftNamedIn(pkg *types.Package, st *types.Struct) (*types.Package, string) {
	if owner, name, _ := v.liftUsedBy(pkg, st); owner != nil {
		return owner, name
	}

	imports := slices.Clone(pkg.Imports())
	slices.SortFunc(imports, func(a, b *types.Package) int { return strings.Compare(a.Path(), b.Path()) })

	for _, imported := range imports {
		if owner, name, _ := v.liftUsedBy(imported, st); owner != nil {
			return owner, name
		}
	}

	return nil, ""
}

// foreignPairFunctionName is the name of the function go2cs-gen writes for a pair with this target:
// the target package's class name without its suffix, the alias dot, and the type's C# name
// (`libꓸPitch`). The generator derives the same name from the two C# symbols, so a renamed type or a
// package named differently from its directory agree on both sides.
func (v *Visitor) foreignPairFunctionName(target *types.Named) (string, bool) {
	return foreignFunctionName(target.Obj().Pkg(), v.getCSharpTypeName(target))
}

// foreignFunctionName is that name for the type of pkg that C# code calls typeName.
func foreignFunctionName(pkg *types.Package, typeName string) (string, bool) {
	packageClass := convertImportPathToNamespace(pkg.Path(), PackageSuffix)
	packageClass = strings.TrimPrefix(packageClass[strings.LastIndex(packageClass, ".")+1:], "@")

	typeName = strings.TrimPrefix(typeName[strings.LastIndex(typeName, ".")+1:], "@")

	if !strings.HasSuffix(packageClass, PackageSuffix) || typeName == "" || strings.ContainsAny(typeName, "<>[]"+TypeAliasDot) {
		return "", false
	}

	return strings.TrimSuffix(packageClass, PackageSuffix) + TypeAliasDot + typeName, true
}

// typeHoldsUnnamedStruct reports whether an unnamed struct type is written anywhere in t outside a
// named type: t itself, or behind a pointer, slice, array, map, channel or function signature.
func typeHoldsUnnamedStruct(t types.Type) bool {
	return !everyUnnamedStruct(t, func(*types.Struct) bool { return false })
}

// everyUnnamedStruct reports whether holds answers true for each unnamed struct type written so in t. The fields of such a
// struct are not looked at.
func everyUnnamedStruct(t types.Type, holds func(*types.Struct) bool) bool {
	switch typ := types.Unalias(t).(type) {
	case *types.Struct:
		return holds(typ)
	case *types.Pointer:
		return everyUnnamedStruct(typ.Elem(), holds)
	case *types.Slice:
		return everyUnnamedStruct(typ.Elem(), holds)
	case *types.Array:
		return everyUnnamedStruct(typ.Elem(), holds)
	case *types.Chan:
		return everyUnnamedStruct(typ.Elem(), holds)
	case *types.Map:
		return everyUnnamedStruct(typ.Key(), holds) && everyUnnamedStruct(typ.Elem(), holds)
	case *types.Signature:
		for _, tuple := range []*types.Tuple{typ.Params(), typ.Results()} {
			for param := range tuple.Variables() {
				if !everyUnnamedStruct(param.Type(), holds) {
					return false
				}
			}
		}
	}

	return true
}
