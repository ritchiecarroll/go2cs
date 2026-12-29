// liftedTypeNames.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the naming of LIFTED types — the generated C# names given to Go types that have
// no name of their own (anonymous structs and interfaces) or whose own name cannot be used as-is.
//
// The whole problem is uniqueness under concurrency. A package's files are visited in parallel,
// each may need to lift a type, and two files must never claim the same name for different types
// nor different names for the same one. So a name is CLAIMED (claimLiftedTypeName) under the
// package lock rather than merely generated, and the taken-name check spans the whole package
// rather than the current file.
//
// Deciding a name is separate from RESOLVING a reference to one another file claimed — that is
// dynamicTypeOperations.go's deferred-marker pass.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

func (v *Visitor) typeExists(name string) bool {
	// Look in the package scope
	obj := v.pkg.Scope().Lookup(name)

	if obj != nil && (obj.Type() != nil || obj.Type().Underlying() != nil) {
		return true
	}

	// Or search through all definitions
	for _, obj := range v.info.Defs {
		if obj != nil && obj.Name() == name && (obj.Type() != nil || obj.Type().Underlying() != nil) {
			return true
		}
	}

	return false
}

func getGlobalTempVarName(varPrefix string) string {
	if globalTempVarCount == nil {
		globalTempVarCount = make(map[string]int)
	}

	count := globalTempVarCount[varPrefix]
	count++
	globalTempVarCount[varPrefix] = count

	return fmt.Sprintf("%s%s%d", varPrefix, TempVarMarker, count)
}

func (v *Visitor) getUniqueLiftedTypeName(typeName string) string {
	// Recover the original Go name by stripping BOTH sanitization markers ('@' and the Δ collision
	// rename) so the typeExists check below hits the real package scope (which holds the unsanitized
	// name). The lift is often called with the already-sanitized name (e.g. `Δtrace`).
	//
	// The '@' strip is stripSanitizationMarkers (EVERY marker) rather than the leading-only form,
	// and that is load-bearing: every caller COMPOSES `<enclosing>_<name>` before arriving here, so a
	// keyword-escaped component lands mid-identifier where '@' is illegal C# — it is legal only as an
	// identifier's FIRST character. `visitValueSpec` hands the lift its csIDName (the ESCAPED form,
	// `getSanitizedIdentifier(goIDName)`), so `var params struct{…}` inside `vgetrandomInit` composed
	// `vgetrandomInit_@params` and emitted uncompilable C# (CS1513/CS1514/CS1519). Stripping only the
	// LEADING marker could not see it. Re-sanitizing the stripped result below restores the escape
	// when the WHOLE composed identifier is itself a keyword, which is the only case that needs one.
	//
	// Measured 2026-09-07: 3 occurrences in the Go 1.24.13 emission (runtime/vgetrandom_linux.go,
	// a file absent from 1.23.12) and ZERO in the 1.23.12 corpus — this is latent here and reachable
	// TODAY through -recurse on end-user Go, since `params`, `ref`, `out` and `fixed` are all
	// ordinary Go identifiers. All five lift callers funnel through this one helper, so the fix sits
	// where the class is closed rather than at the composition sites, which are individually blameless.
	originalName := strings.TrimPrefix(stripSanitizationMarkers(typeName), ShadowVarMarker)
	typeName = getSanitizedIdentifier(originalName)
	uniqueTypeName := typeName
	count := 0

	// typeExists looks names up in the Go package scope, which holds UNSANITIZED names. A lifted type
	// named after a global var that is Δ-renamed (e.g. a `var trace struct{…}` whose anon type lifts
	// to `trace`→`Δtrace`) would check the sanitized `Δtrace`, miss the `trace` var, and collide with
	// it (a nested type + a property both named `Δtrace`, CS0102). Also test the original name so the
	// first iteration forces a `ᴛ1` suffix in that case.
	for v.liftedTypeNameTaken(uniqueTypeName) || v.typeExists(uniqueTypeName) || (count == 0 && v.typeExists(originalName)) {
		count++
		uniqueTypeName = fmt.Sprintf("%s%s%d", typeName, TempVarMarker, count)
	}

	v.claimLiftedTypeName(uniqueTypeName)

	return uniqueTypeName
}

// liftedTypeNameTaken reports whether a lifted type name is already claimed. The scope is the whole
// PACKAGE — every lifted type nests in the one `<pkg>_package` class (see packageLiftedTypeNames) —
// plus, on the `-tests` internal variant, the production names that class already declares on disk.
// A hand-owned file's visitor sees only its own per-file claims: its emission lands in a
// non-compiled `.cs.auto` sibling, so it neither collides with nor constrains the real declarations.
func (v *Visitor) liftedTypeNameTaken(name string) bool {
	if v.liftedTypeNames.Contains(name) {
		return true
	}

	if v.manualConversion {
		return false
	}

	packageLock.Lock()
	defer packageLock.Unlock()

	return packageLiftedTypeNames.Contains(name) || productionLiftedTypeNames.Contains(name)
}

// proxyElementName is the element half of a constraint proxy's name: the C# simple name of the element type, which is
// what go2cs-gen reads (`elementType.Name`). A function-local type is lifted under its enclosing function's prefix
// (`type item` in `first` is `first_item`), so its Go name `item` names no proxy the generator emits (CS0246), and two
// functions declaring `item` would claim one proxy name.
func (v *Visitor) proxyElementName(elemNamed *types.Named) string {
	if name, ok := v.liftedNameFor(elemNamed); ok {
		return name
	}

	if origin := elemNamed.Origin(); origin != elemNamed {
		if name, ok := v.liftedNameFor(origin); ok {
			return name
		}
	}

	return v.declaredSimpleName(elemNamed)
}

// declaredSimpleName is the C# simple name of a declared type, which go2cs-gen reads as the symbol's `Name`: the Go name,
// or the one go2cs renamed it to (`type record` is `Δrecord`, time's `Location` is `ΔLocation`). An `@` is no part of it.
func (v *Visitor) declaredSimpleName(named *types.Named) string {
	if named.Obj().Pkg() == nil || named.Obj().Pkg() == v.pkg {
		return strings.TrimPrefix(getSanitizedIdentifier(named.Obj().Name()), "@")
	}

	name := convertToCSFullTypeName(v.getFullyQualifiedTypeName(named.Origin(), false))

	if start := genericArgumentListStart(name); start >= 0 {
		name = name[:start]
	}

	return strings.TrimPrefix(name[strings.LastIndexByte(name, '.')+1:], "@")
}

// liftedNameFor resolves a type to the C# name it was LIFTED under: this visitor's own per-file
// claim first, then the PRODUCTION conversion's package-scope ALIAS lifts.
//
// The second source exists for the `-tests` REFERENCE model alone. `type CorpusEntry =
// struct{Parent string; Path string; …}` (internal/fuzz) is lifted in production to a real nested
// type and reached through a compilation-scoped `global using CorpusEntry = …CorpusEntryᴛ1;`. A
// reference-model test project does not recompile the production sources, so nothing visits that
// declaration and nothing claims the lift — every test-side reference to the alias then fell
// through to `t.String()` and emitted RAW GO SYNTAX into a C# file
// (`Func<struct{Parent string; …}, error>`: CS1031/CS1525/CS1003 cascades in minimize_test.cs and
// worker_test.cs, with all 52 of that package's verdicts behind it). The map is seeded from the
// production package's own PUBLISHED aliases, alongside the `global using` that makes the name
// resolvable in the test compilation — see seedProductionAliasLifts. Empty for a production
// conversion, so this is a pure no-op there.
func (v *Visitor) liftedNameFor(t types.Type) (string, bool) {
	if name, ok := v.liftedTypeMap[t]; ok {
		return name, true
	}

	if name := v.genericStructLiftName(t); name != "" {
		return name, true
	}

	if len(productionAliasLiftedTypes) == 0 {
		return "", false
	}

	packageLock.Lock()
	name, ok := productionAliasLiftedTypes[t]
	packageLock.Unlock()

	return name, ok
}

// nameStructsInside gives the unnamed structs inside t, an unnamed struct that takes the C# type of an equal one met before,
// the names that the earlier one's have. liftedTypeMap is keyed by the type of ONE literal, and visitStructType does not walk
// a literal that takes an earlier lift, so what is inside the second one was not in the map: with
// `var a struct{ Removed struct{ Item struct{ node } } }` before it, the `Item` of
// `var b struct{ Added struct{ Item struct{ node } } }` had no name, and `&b.Added.Item.node` wrote its Go text.
//
// It names what is inside such a literal and nothing else of the same text: with `var x struct{ Hz int }` and a src declared
// below, `x == src()` compares two C# types and has to cast (TestEachNamedUnnamedStructMoveRecordsItsConversion).
//
// pending is set where the lift is that of a package declaration still to come: a struct inside it is then named by a marker
// that is resolved after the files are visited, as t itself is.
func (v *Visitor) nameStructsInside(t types.Type, pending bool) {
	var reach func(t types.Type)

	fields := func(st *types.Struct) {
		for i := range st.NumFields() {
			reach(st.Field(i).Type())
		}
	}

	tuple := func(vars *types.Tuple) {
		for i := range vars.Len() {
			reach(vars.At(i).Type())
		}
	}

	reach = func(t types.Type) {
		switch t := t.(type) {
		case *types.Struct:
			if _, named := v.liftedTypeMap[t]; !named && !isEmptyStructType(t) {
				name := v.liftedAnonStructNames[v.anonStructLiftKey(t)]

				if name == "" {
					name = lookupDynamicTypeName(liftSignature(t))
				}

				if name != "" {
					v.liftedTypeMap[t] = v.liftedUseReference(name, t)
				} else if pending {
					v.liftedTypeMap[t] = dynamicTypeMarker(declaredAnonStructLiftKey(liftSignature(t)))
				}
			}

			fields(t)
		case *types.Pointer:
			reach(t.Elem())
		case *types.Slice:
			reach(t.Elem())
		case *types.Array:
			reach(t.Elem())
		case *types.Chan:
			reach(t.Elem())
		case *types.Map:
			reach(t.Key())
			reach(t.Elem())
		case *types.Signature:
			tuple(t.Params())
			tuple(t.Results())
		}
	}

	if st, ok := t.(*types.Struct); ok {
		fields(st)
	}
}

// anonStructLiftKey keys liftedAnonStructNames: the function being visited, or nothing at package level, and the struct's signature.
func (v *Visitor) anonStructLiftKey(t types.Type) string {
	scope := ""

	if v.inFunction {
		scope = v.currentFuncName
	}

	return scope + "\x00" + liftSignature(t)
}

// genericDeclarationName is the C# name, without its type arguments, of the generic type this package declares
// that named instantiates. A generic type declared in a FUNCTION is lifted like every other local type
// (`main_LS<T>`), and the lift is registered under the declaration: an instantiation is a types.Type of its own,
// which the map never holds, so the name is looked up through the origin. A lift whose registered name already
// carries type arguments binds the enclosing generic function's parameters, which the instantiation's own
// arguments cannot follow; it keeps the declared name.
func (v *Visitor) genericDeclarationName(named *types.Named) string {
	if lifted, ok := v.liftedGenericName(named); ok {
		return lifted
	}

	return getSanitizedIdentifier(named.Obj().Name())
}

// liftedGenericName is genericDeclarationName's lift, for t a generic type declared in a function or an
// instantiation of one.
func (v *Visitor) liftedGenericName(t types.Type) (string, bool) {
	named, ok := t.(*types.Named)

	if !ok || named.TypeParams().Len() == 0 {
		return "", false
	}

	lifted, ok := v.liftedTypeMap[named.Origin()]

	return lifted, ok && !strings.Contains(lifted, "<")
}

// claimLiftedTypeName records a lifted type name against this file and — unless the file is
// hand-owned — against the package (see liftedTypeNameTaken).
func (v *Visitor) claimLiftedTypeName(name string) {
	v.liftedTypeNames.Add(name)

	if v.manualConversion {
		return
	}

	packageLock.Lock()

	if packageLiftedTypeNames == nil {
		packageLiftedTypeNames = hashset.HashSet[string]{}
	}

	packageLiftedTypeNames.Add(name)
	packageLock.Unlock()
}

// qualifyLiftedVariadicElement qualifies a variadic element's alias REFERENT when the element is a
// LIFTED anonymous struct or interface, returning the referent and whether it qualified it. The lift is a
// nested type of the class this file emits into, just as a same-package named type is, and the alias
// sits at namespace scope: `nodes ...interface{ End() int }` lifts to `greatestEnd_nodes`, and the bare
// `using ꓸꓸꓸgreatestEnd_nodes = Span<greatestEnd_nodes>;` is CS0246 (TS readiness C37,
// internal/printer). Only a lift THIS conversion claimed is qualified. A lift a `-tests` variant reuses
// from PRODUCTION lives in the production class, and a production alias lift reached through a
// `global using` (internal/fuzz's CorpusEntry) resolves bare already, so both keep their spelling.
func (v *Visitor) qualifyLiftedVariadicElement(elem types.Type, typeName string) (string, bool) {
	switch typ := elem.(type) {
	case *types.Struct:
		if isEmptyStructType(typ) {
			return typeName, false
		}
	case *types.Interface:
		if typ.Empty() {
			return typeName, false
		}
	default:
		return typeName, false
	}

	if v.emittedClassName == "" || strings.Contains(typeName, ".") || !v.liftedByThisConversion(typeName) {
		return typeName, false
	}

	return v.emittedClassName + "." + typeName, true
}

// liftedByThisConversion reports whether name is a lifted type name this file or, unless the file is
// hand-owned, this package conversion claimed (see claimLiftedTypeName).
func (v *Visitor) liftedByThisConversion(name string) bool {
	if v.liftedTypeNames.Contains(name) {
		return true
	}

	if v.manualConversion {
		return false
	}

	packageLock.Lock()
	defer packageLock.Unlock()

	return packageLiftedTypeNames.Contains(name)
}

func (v *Visitor) liftedTypeExists(expr ast.Expr) bool {
	if expr == nil {
		return false
	}

	exprType := v.getType(expr, false)

	if exprType == nil {
		return false
	}

	if _, ok := v.liftedTypeMap[exprType]; ok {
		return true
	}

	if named, ok := exprType.(*types.Named); ok {
		if _, ok := v.liftedTypeMap[named.Underlying()]; ok {
			return true
		}
	}

	return false
}
