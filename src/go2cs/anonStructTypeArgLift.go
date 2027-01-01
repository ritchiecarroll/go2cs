// anonStructTypeArgLift.go - Gbtc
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
	"slices"
	"strings"

	"golang.org/x/tools/go/types/typeutil"
)

// explicitCallTypeArgs returns the type-argument expressions a call WRITES at its Fun, or nil when
// the call has none. `F[A](x)` parses as *ast.IndexExpr and `F[A, B](x)` as *ast.IndexListExpr, so
// both spellings are peeled; parentheses around the callee are peeled with them.
//
// An ordinary index is the same syntax — `funcs[i](x)` is also an *ast.IndexExpr — so this cannot
// be used to decide that a call IS an instantiation.
//
// ⚠ CORRECTED 2026-09-20, C1's design read (`be9a74470` §5). This comment used to say it was safe
// "because a `struct{…}` syntax node can never be a value in an index position". That sentence is
// true and it does NOT make the claim it was offered for, because the caller does not test for a
// `struct{…}` node: it calls extractStructType, whose typeSyntaxOf step PEELS VALUE FORMS
// (`*ast.CompositeLit → .Type`, `*ast.CallExpr → .Fun`, `*ast.TypeAssertExpr → .Type`). So three
// VALUE spellings in an index position do reach the lift, and C1 planted all three and measured them
// reaching it:
//
//	m[struct{ a int }{1}]()      a composite literal
//	m[struct{ b int }(v)]()      a conversion
//	m[x.(struct{ a int })]()     a type assertion
//
// What is actually true, and is a measurement rather than an argument: **the corpus has none of
// them.** C1's census, calling this very function in process over both trees — 411 index-callee
// calls and 473 indices tested at 1.24, 879 and 941 at 1.25.1 — found the two written type arguments
// in `reflect/all_test.go` and RESIDUAL 0, with the repo's own 1,088 Go sources also 0.
//
// And the residual is benign where it would fire: an anonymous struct written as a map key, a
// conversion target or an assertion type is a real Go type that needs a C# name anyway, so lifting
// and publishing it is the act this file intends rather than a mis-lift. The untested exposure is
// ORDERING — the declaration would be minted at the top of the enclosing call rather than where the
// literal renders — and nothing in the corpus reaches it.
//
// Stated at this length because the sentence it replaces was a FALSE INVARIANT, which is worse than
// no comment: the next reader builds on it.
func explicitCallTypeArgs(fun ast.Expr) []ast.Expr {
	for {
		paren, isParen := fun.(*ast.ParenExpr)

		if !isParen {
			break
		}

		fun = paren.X
	}

	switch indexed := fun.(type) {
	case *ast.IndexExpr:
		return []ast.Expr{indexed.Index}
	case *ast.IndexListExpr:
		return indexed.Indices
	}

	return nil
}

// liftExplicitAnonStructTypeArgs lifts — and PUBLISHES into the package-wide dedup registry — every
// non-empty anonymous struct written as an explicit type argument of this call.
//
// ⚠ WHY THIS EXISTS AT ALL, because the emission looks like the lift is missing and it is not.
// A type-argument position renders through getAliasQualifiedTypeName, whose anonymous-struct arm
// (deferredDynamicTypeName) resolves in FOUR steps:
//
//	1  v.liftedNameFor(t)                  this visitor's liftedTypeMap, THEN productionAliasLiftedTypes
//	2  lookupDynamicTypeName(signature)     the shared PACKAGE registry  <- the route this file opens
//	3  lookupProductionDynamicTypeName(..)  the PRODUCTION registry (the -tests reference model)
//	4  dynamicTypeMarker(signature)         the deferred marker
//
// (⚠ corrected 2026-09-20 from "three steps" on C1's design read, `be9a74470` §3: the original
// collapsed step 3 and half of step 1. Step 3 could never have held this type — the sites are in
// `all_test.go` and production `reflect` carries no such signature — so the diagnosis survives the
// miscount, but the chain is what the next reader uses to decide where a FIFTH route belongs.)
//
// Step 1 is TYPE-IDENTITY keyed and the type reaching it comes from the resolved instance
// (info.Instances), which is not the same *types.Struct the lift recorded for the written syntax
// node — so it misses even for a lift minted moments earlier in the same function. That leaves the
// SIGNATURE-keyed registry as the only route, and visitStructType publishes into it only for a
// package-level lift or one at a call boundary (`!v.inFunction || v.liftAtCallBoundary`). A type
// argument is a position that gate never enumerated, so a function-scoped one minted its lift,
// declared it, and published nothing; the marker then resolved to the raw Go signature, which is
// never valid C#.
//
// ⚠ AND THE TWO-SITE DEDUP RUNS THROUGH A THIRD LINK, which this file does not perform and a reader
// will otherwise look for here (C1 `be9a74470` §2). Publication alone does not stop the second site
// declaring its own type: `visitStructType.go:168-207`'s signature-keyed REUSE block does. Site 1
// publishes; site 2's own lift then finds the name at `:169`, is admissible because `v.inFunction`,
// records it in liftedTypeMap/liftedAnonStructNames and RETURNS WITHOUT EMITTING A DECLARATION. That
// is why the emission shows two sites naming one type and `TestTypeFieldReadOnly_type` with zero
// declarations and zero references. `liftedTypeExists` does not provide it — it is keyed on
// `v.getType(expr)`, and two syntax nodes writing the identical shape are different *types.Struct
// values, so it returns false at site 2 and the second lift genuinely runs.
//
// MEASURED SHAPE (2026-09-20, the H10 pre-staging read of the reflect row at the 1.24.13 version
// tip): `reflect.TypeFor[struct{ f int }]()` at all_test.go:3547 — a NEW assertion inside the
// pre-existing TestAllocations — and at :6921 inside TestTypeFieldReadOnly, one of the release's
// six new reflect tests. The construct appears in no earlier release. It made the whole `reflect`
// row unreadable: `go2cs -tests -test-action all` exits 1 at CONVERT in BOTH build configurations,
// so the row produced zero verdicts rather than a divergence anyone could read.
//
// ⚠ THE TWO SITES SHARE ONE SIGNATURE AND THE RESOLVER WARNS ONCE PER SIGNATURE, so the failure
// named only the first — `1 unresolved dynamic type(s) … all_test.cs(4201)` while all_test.cs(8451)
// carried the same raw text unmentioned. Anything validating this against the reported line alone
// would read green with half the defect standing; the guard's fixture carries two sites for exactly
// that reason.
//
// The lift is named "type", which is the fallback convStructType already passes from this very
// position — so the C# name this publishes is the name the converter was ALREADY minting and
// declaring, and nothing about the emitted declaration moves. Only its publication is new.
//
// Bounds, stated rather than quietly assumed:
//
//   - The EMPTY anonymous struct is excluded by extractStructType and needs no lift: it maps to
//     golib's shared EmptyStruct, which is why `TypeFor[struct{}]()` resolved on the broken
//     converter and is the control that makes this one axis rather than three.
//   - A bare generic INSTANTIATION that is not called (`var f = typeFor[struct{ f int }]`) does not
//     reach here. No corpus source carries that spelling — the stdlib census at 1.24.13 found the
//     shape only in call position — so it is left unhandled rather than covered speculatively.
//   - The anonymous-INTERFACE twin, and a second struct in one argument (`map[struct{…}]struct{…}`), are lifted by
//     liftComposedAnonTypes, which liftWrittenTypeArgAnonStructs calls last.
func (v *Visitor) liftExplicitAnonStructTypeArgs(callExpr *ast.CallExpr) {
	if callExpr == nil || callExpr.Fun == nil {
		return
	}

	v.liftWrittenTypeArgAnonStructs(explicitCallTypeArgs(callExpr.Fun))
}

// liftInferredAnonStructTypeArgs lifts and publishes the anonymous struct a generic function's type argument is INFERRED
// from when the argument is the ADDRESS of a literal: go-github's `addOptions(u, &struct{ … }{…})`, with
// `func addOptions[P structPtr[T], T any](s string, opts P)`. The emission writes such a call's type arguments (P is
// erased, or the callee's result names T), so the struct is named before the literal is visited, and the lift the
// literal makes for itself is not published. The type argument was emitted as raw Go. A literal passed by value is
// lifted by convCallExpr's own argument walk, which does not look through the `&`.
//
// The lift takes the name the literal takes for itself, "type", so the declaration keeps its name.
func (v *Visitor) liftInferredAnonStructTypeArgs(callExpr *ast.CallExpr) {
	if callExpr == nil {
		return
	}

	funIdent := getCallFunIdent(callExpr.Fun)

	if funIdent == nil {
		return
	}

	if instance, isGeneric := v.info.Instances[funIdent]; !isGeneric || instance.TypeArgs == nil {
		return
	}

	for _, arg := range callExpr.Args {
		address, isAddress := ast.Unparen(arg).(*ast.UnaryExpr)

		if !isAddress || address.Op != token.AND {
			continue
		}

		if literal, isLiteral := ast.Unparen(address.X).(*ast.CompositeLit); isLiteral && literal.Type != nil {
			v.liftWrittenTypeArgAnonStructs([]ast.Expr{literal.Type})
		}
	}
}

// liftWrittenTypeArgAnonStructs lifts and publishes the anonymous structs a list of WRITTEN type arguments
// carries: the one each argument reaches by composition (`[]*struct{…}`), and every one inside a func type
// within it (`func(struct{…})`, see funcTypeAnonStructs). A call writes the list at its callee
// (liftExplicitAnonStructTypeArgs); an instantiation that is a VALUE, `fv := two[int, []*struct{ B string }]`,
// writes it at the index expression (liftUncalledInstantiationAnonStructs).
func (v *Visitor) liftWrittenTypeArgAnonStructs(typeArgs []ast.Expr) {
	for _, typeArg := range typeArgs {
		structType, exprType := v.extractStructType(typeArg)

		if structType != nil && !v.liftedTypeExists(structType) {
			// The same toggle the call-ARGUMENT pre-visit uses (convCallExpr's argument classification):
			// a written type argument is externally significant across function scopes in exactly the
			// sense liftAtCallBoundary's doc comment describes, so the lift publishes and two functions
			// writing the identical shape unify on one C# type instead of minting one each.
			v.liftAtCallBoundary = true
			v.indentLevel++
			v.visitStructType(structType, exprType, "type", nil, true, nil)
			v.indentLevel--
			v.liftAtCallBoundary = false
		}

		v.indentLevel++
		v.liftFuncTypeAnonStructs(typeArg, "type", nil)
		v.indentLevel--

		v.liftComposedAnonTypes(typeArg)
	}
}

// composedAnonTypes returns every non-empty anonymous struct and interface literal written INSIDE a type expression, in
// source order: under a pointer, slice, array, map (key and value), channel or func type, or as a type argument. A
// literal that is the whole type, or the pointee of a pointer that is, is not returned: convStructType and
// convInterfaceType lift those where they render them. One that is returned is not descended into, because its own
// visit lifts what its fields and methods name.
func composedAnonTypes(typeExpr ast.Expr) (literals []ast.Expr) {
	typeExpr = ast.Unparen(typeExpr)

	if pointer, isPointer := typeExpr.(*ast.StarExpr); isPointer {
		typeExpr = ast.Unparen(pointer.X)
	}

	switch typeExpr.(type) {
	case nil, *ast.StructType, *ast.InterfaceType:
		return nil
	}

	ast.Inspect(typeExpr, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.StructType:
			if !isEmptyStruct(node) {
				literals = append(literals, node)
			}

			return false
		case *ast.InterfaceType:
			if !isEmptyInterface(node) {
				literals = append(literals, node)
			}

			return false
		}

		return true
	})

	return literals
}

// unpointed answers typeExpr, or what it points to.
func unpointed(typeExpr ast.Expr) ast.Expr {
	if pointer, isPointer := ast.Unparen(typeExpr).(*ast.StarExpr); isPointer {
		typeExpr = pointer.X
	}

	return ast.Unparen(typeExpr)
}

// liftComposedAnonTypes lifts the literals composedAnonTypes finds in the type of an assertion, a type-switch case or a
// type argument, `x.(map[string]struct{ N int })`. Those types render from their Go text, which names a literal only
// through its lift, so one nothing had lifted was refused as an unresolved dynamic type.
//
// The lift must be the one the value was made with, or the assertion would answer false where Go answers true. An
// interface lift is always published for the package to reuse, and a struct here is because collectSharedAnonTypes has
// recorded it, whichever of the two functions is visited first. A literal over a type parameter has no such lift: each
// generic function declares its own (`gen_type<T>`, `mk_type<T>`), so it stays refused by name.
func (v *Visitor) liftComposedAnonTypes(typeExpr ast.Expr) {
	for _, literal := range composedAnonTypes(typeExpr) {
		if v.liftedTypeExists(literal) || mentionsTypeParam(v.getType(literal, false), map[types.Type]bool{}) {
			continue
		}

		v.indentLevel++

		switch literal := literal.(type) {
		case *ast.StructType:
			v.visitStructType(literal, v.getType(literal, false), "type", nil, true, nil)
		case *ast.InterfaceType:
			v.visitInterfaceType(literal, v.getType(literal, false), "type", nil, true, nil)
		}

		v.indentLevel--
	}
}

// collectSharedAnonTypes records, before any file of this conversion is visited, the signature of every anonymous struct
// and interface liftComposedAnonTypes will lift, those inside it included. visitStructType publishes a function-local
// lift of a struct recorded here, which it otherwise keeps to its function: `func load() any { return []struct{ N int
// }{{1}} }` and the `x.([]struct{ N int })` in its caller are one Go type and must be one C# type.
//
// A type that an exported declaration names as well (`func Load() []struct{ N int }`, `var Rows []struct{ N int }`) is
// recorded as public. Whichever site is visited first declares the one lift, and an internal one in the public member's
// type is CS0050 or CS0052. It runs after collectPublicizedTypes, which knows the exported signatures' types.
//
// A type that names a function's own type is not recorded. The record is the type's text, and the `type args struct`
// of two functions, or of a function and its package, print one text for two types. Only that function can write such a
// type, so its own lift serves every use.
func collectSharedAnonTypes(files []FileEntry, info *types.Info, pkg *types.Package) {
	shared := map[string]bool{}

	record := func(typeExpr ast.Expr, besides ...ast.Expr) {
		if tv, ok := info.Types[typeExpr]; !ok || !tv.IsType() {
			return
		}

		literals := composedAnonTypes(typeExpr)

		// An unnamed type that is a whole type argument, `Box[struct{ N int }]`, or beside another one in a map: the
		// literal that a function writes for it is the same type.
		literals = append(literals, besides...)

		// An assertion to a struct literal itself carries its fields across (GoReflect.CopyAnonymousStruct), which it
		// cannot do for a slice or a pointer over a type that has another lift: the types inside the fields are shared.
		if whole, isStruct := unpointed(typeExpr).(*ast.StructType); isStruct {
			// A pointer to one is the pointer it was made as, `x.(*struct{ N int })`: no copy of the fields is that.
			if _, isPointer := ast.Unparen(typeExpr).(*ast.StarExpr); isPointer {
				literals = append(literals, whole)
			}

			for _, field := range whole.Fields.List {
				literals = append(literals, field.Type)
			}
		}

		for _, literal := range literals {
			ast.Inspect(literal, func(node ast.Node) bool {
				switch node := node.(type) {
				case *ast.StructType:
					if isEmptyStruct(node) {
						return true
					}
				case *ast.InterfaceType:
					if isEmptyInterface(node) {
						return true
					}
				default:
					return true
				}

				t := info.TypeOf(node.(ast.Expr))

				if !mentionsTypeParam(t, map[types.Type]bool{}) && !mentionsLocalType(t) {
					shared[liftSignature(t)] = false
				}

				return true
			})
		}
	}

	// The unnamed types of a func that a map, slice, array or channel holds, `type FN map[string]func(int) struct{ Y int }`:
	// the func literal that goes into it writes them again.
	recordFuncElement := func(element ast.Expr) {
		if funcType, isFunc := ast.Unparen(element).(*ast.FuncType); isFunc {
			record(funcType)
		}
	}

	// The unnamed types of a func type in a constraint, `[F ~func(struct{ N int }) int]`: the func literal that is passed for F writes
	// them again. Nothing else lifts the constraint's own.
	var recordFuncTerm func(term ast.Expr)

	recordFuncTerm = func(term ast.Expr) {
		switch term := ast.Unparen(term).(type) {
		case *ast.FuncType:
			record(term)
		case *ast.UnaryExpr:
			recordFuncTerm(term.X)
		case *ast.BinaryExpr:
			recordFuncTerm(term.X)
			recordFuncTerm(term.Y)
		}
	}

	recordFuncTerms := func(fields *ast.FieldList) {
		if fields == nil {
			return
		}

		for _, field := range fields.List {
			recordFuncTerm(field.Type)
		}
	}

	var asserted []types.Type

	assert := func(typeExpr ast.Expr) {
		record(typeExpr)

		for _, literal := range composedAnonTypes(typeExpr) {
			asserted = append(asserted, info.TypeOf(literal))
		}
	}

	for _, entry := range files {
		if entry.file == nil {
			continue
		}

		ast.Inspect(entry.file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.TypeAssertExpr:
				if node.Type != nil {
					assert(node.Type)
				}
			case *ast.FuncDecl:
				recordFuncTerms(node.Type.TypeParams)
			case *ast.TypeSpec:
				recordFuncTerms(node.TypeParams)
			case *ast.InterfaceType:
				for _, element := range node.Methods.List {
					if len(element.Names) == 0 {
						recordFuncTerm(element.Type)
					}
				}
			case *ast.TypeSwitchStmt:
				for _, stmt := range node.Body.List {
					if clause, ok := stmt.(*ast.CaseClause); ok {
						for _, caseType := range clause.List {
							assert(caseType)
						}
					}
				}
			case *ast.IndexExpr:
				record(node.Index, node.Index)
			case *ast.IndexListExpr:
				for _, index := range node.Indices {
					record(index, index)
				}
			case *ast.MapType:
				if literals := composedAnonTypes(node); len(literals) > 1 {
					record(node)
				}

				recordFuncElement(node.Value)
			case *ast.ArrayType:
				recordFuncElement(node.Elt)
			case *ast.ChanType:
				recordFuncElement(node.Value)
			}

			return true
		})
	}

	if len(shared) > 0 {
		for _, name := range pkg.Scope().Names() {
			switch obj := pkg.Scope().Lookup(name).(type) {
			case *types.Var:
				if obj.Exported() {
					publicizeSharedAnonTypes(obj.Type(), pkg, shared)
				}
			case *types.TypeName:
				publicizeDeclaredSharedAnonTypes(obj, pkg, shared)
			}
		}

		for t := range packagePublicizedLiftedTypes {
			if _, isShared := shared[liftSignature(t)]; isShared {
				shared[liftSignature(t)] = true
			}
		}
	}

	packageLock.Lock()
	packageSharedAnonTypes = shared
	packageAssertedAnonTypes = asserted
	packageLock.Unlock()
}

// publicizeDeclaredSharedAnonTypes publicizes the shared anonymous types a declared type's exported fields, exported
// methods or, for an exported type, its own composition reach: `type Gen[E any] struct { Rows []struct{ N int } }`. The
// member lifts under its own exported name, which cannot take an internal lift an earlier function declared, and a
// second lift of one Go type makes a type-switch case miss. A struct that a function's lift defers to
// (collectPendingPackageAnonStructLifts) has one lift already.
func publicizeDeclaredSharedAnonTypes(obj *types.TypeName, pkg *types.Package, shared map[string]bool) {
	switch underlying := obj.Type().Underlying().(type) {
	case *types.Struct, *types.Interface:
		publicizeMemberAnonTypes(underlying, pkg, shared)
	default:
		if obj.Exported() {
			publicizeSharedAnonTypes(underlying, pkg, shared)
		}
	}
}

// publicizeMemberAnonTypes publicizes the shared anonymous types the exported fields or methods of t reach.
func publicizeMemberAnonTypes(t types.Type, pkg *types.Package, shared map[string]bool) {
	switch t := t.(type) {
	case *types.Struct:
		for i := range t.NumFields() {
			if field := t.Field(i); field.Exported() {
				publicizeSharedAnonTypes(field.Type(), pkg, shared)
			}
		}
	case *types.Interface:
		for i := range t.NumExplicitMethods() {
			if method := t.ExplicitMethod(i); method.Exported() {
				publicizeSharedAnonTypes(method.Type(), pkg, shared)
			}
		}
	}
}

// publicizeSharedAnonTypes publicizes the shared anonymous types t reaches by composition, with the types their
// exported fields name (collectPublicizedLiftedType).
func publicizeSharedAnonTypes(t types.Type, pkg *types.Package, shared map[string]bool) {
	switch t := types.Unalias(t).(type) {
	case *types.Struct, *types.Interface:
		if _, isShared := shared[liftSignature(t)]; isShared && !pendingPackageAnonStructLift(liftSignature(t)) {
			collectPublicizedLiftedType(t, pkg)
		}

		publicizeMemberAnonTypes(t, pkg, shared)
	case *types.Named:
		for i := range t.TypeArgs().Len() {
			publicizeSharedAnonTypes(t.TypeArgs().At(i), pkg, shared)
		}
	case *types.Pointer:
		publicizeSharedAnonTypes(t.Elem(), pkg, shared)
	case *types.Slice:
		publicizeSharedAnonTypes(t.Elem(), pkg, shared)
	case *types.Array:
		publicizeSharedAnonTypes(t.Elem(), pkg, shared)
	case *types.Chan:
		publicizeSharedAnonTypes(t.Elem(), pkg, shared)
	case *types.Map:
		publicizeSharedAnonTypes(t.Key(), pkg, shared)
		publicizeSharedAnonTypes(t.Elem(), pkg, shared)
	case *types.Signature:
		for _, tuple := range []*types.Tuple{t.Params(), t.Results()} {
			for i := range tuple.Len() {
				publicizeSharedAnonTypes(tuple.At(i).Type(), pkg, shared)
			}
		}
	}
}

// collectPublicMemberAnonTypes records every anonymous struct and interface that a public member of the package names, by type
// identity: liftSignature would record the spelling met here as the type's first. A struct over type parameters goes under
// its text and its shape, by which the lifts of functions and of generic structs' fields are shared. The first site that lifts such a type declares it for the whole package, and that may be an unexported
// variable (`var gan struct{ N int }`) or a call's argument inside a function. Its own access is internal, and then the
// exported `func (w Wan) Get() struct{ N int }`, or the field of an exported struct, is CS0050 to CS0052 over it
// (publicMemberLiftAccess). It runs after collectPublicizedTypes, which knows the unexported types that are public. A
// `_test.go` file's declarations are left out: production is converted without them.
func collectPublicMemberAnonTypes(pkg *types.Package, fset *token.FileSet) {
	public, generic := publicMemberAnonTypes(pkg, func(obj types.Object) bool { return !isTestFileObject(fset, obj) })

	packageLock.Lock()
	packagePublicMemberAnonTypes, packagePublicMemberGenericStructs = public, generic
	packageLock.Unlock()
}

// publicMemberAnonTypes returns the types collectPublicMemberAnonTypes records, for the declarations that include takes.
func publicMemberAnonTypes(pkg *types.Package, include func(types.Object) bool) (*typeutil.Map, map[string]bool) {
	public := new(typeutil.Map)
	generic := map[string]bool{}
	seen := map[types.Type]bool{}
	embeds := map[*types.Named]bool{}

	var visit func(t types.Type)

	visitMethods := func(t *types.Named) {
		for i := range t.NumMethods() {
			if method := t.Method(i); method.Exported() {
				visit(method.Type())
			}
		}
	}

	visit = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		// The members of a public struct or interface: C# makes every interface member public, whatever its case. A struct
		// has the members of the types it embeds too, also of an unexported one.
		var visitMembers func(t types.Type)

		visitMembers = func(t types.Type) {
			switch t := t.(type) {
			case *types.Struct:
				for i := range t.NumFields() {
					field := t.Field(i)

					if field.Exported() {
						visit(field.Type())
					} else if field.Embedded() {
						embedded := types.Unalias(field.Type())

						if pointer, ok := embedded.(*types.Pointer); ok {
							embedded = types.Unalias(pointer.Elem())
						}

						if named, ok := embedded.(*types.Named); ok && named.Obj().Pkg() == pkg && !embeds[named] {
							embeds[named] = true
							visitMethods(named)
							visitMembers(named.Underlying())
						}
					}
				}
			case *types.Interface:
				for i := range t.NumExplicitMethods() {
					visit(t.ExplicitMethod(i).Type())
				}
			}
		}

		switch t := types.Unalias(t).(type) {
		case *types.Struct, *types.Interface:
			if structType, ok := t.(*types.Struct); ok && mentionsTypeParam(t, map[types.Type]bool{}) {
				shape, _ := genericStructShape(structType)
				generic[liftText(t)], generic[shape] = true, true
			} else if !mentionsTypeParam(t, map[types.Type]bool{}) && !mentionsLocalType(t) {
				known, _ := public.At(t).([]types.Type)
				public.Set(t, append(known, t))
			}

			visitMembers(t)
		case *types.Named:
			for i := range t.TypeArgs().Len() {
				visit(t.TypeArgs().At(i))
			}

			obj := t.Obj()

			if obj.Pkg() != pkg || t.Origin() != t || !obj.Exported() && !packagePublicizedTypes[obj] {
				return
			}

			switch underlying := t.Underlying().(type) {
			case *types.Struct, *types.Interface:
				visitMembers(underlying)
			default:
				visit(underlying)
			}

			visitMethods(t)
		case *types.Pointer:
			visit(t.Elem())
		case *types.Slice:
			visit(t.Elem())
		case *types.Array:
			visit(t.Elem())
		case *types.Chan:
			visit(t.Elem())
		case *types.Map:
			visit(t.Key())
			visit(t.Elem())
		case *types.Signature:
			for _, tuple := range []*types.Tuple{t.Params(), t.Results()} {
				for i := range tuple.Len() {
					visit(tuple.At(i).Type())
				}
			}
		}
	}

	for _, name := range pkg.Scope().Names() {
		obj := pkg.Scope().Lookup(name)

		if (obj.Exported() || packagePublicizedTypes[obj]) && include(obj) {
			visit(obj.Type())
		}
	}

	return public, generic
}

// publicMemberLiftAccess returns the access of the lift liftName, which declares the anonymous type t for the whole
// package: access, or "public " where the lift would be internal and a public member names t
// (collectPublicMemberAnonTypes).
func publicMemberLiftAccess(t types.Type, liftName string, access string) string {
	if t == nil || access == "public " || access == "" && generatedTypeScope(liftName) == "public" {
		return access
	}

	if publicMemberNames(t) {
		return "public "
	}

	return access
}

// noPublicMemberNames reports that the package has no public member that names the anonymous type t, so a lift of t may be
// internal wherever it is used: the exported field of an unexported struct is no more visible than the struct
// (go-openapi/spec writes one unnamed struct in such a field of two structs, in two files). False where that is not known:
// in a test conversion, which does not collect the public members, and for a type that they are not recorded for.
func noPublicMemberNames(t types.Type) bool {
	return packagePublicMemberAnonTypes != nil && !mentionsTypeParam(t, map[types.Type]bool{}) && !mentionsLocalType(t) && !publicMemberNames(t)
}

// publicMemberNames reports whether a public member of the package names the anonymous type t (collectPublicMemberAnonTypes).
func publicMemberNames(t types.Type) bool {
	packageLock.Lock()
	defer packageLock.Unlock()

	if packagePublicMemberGenericStructs[liftText(t)] {
		return true
	}

	known, _ := packagePublicMemberAnonTypes.At(t).([]types.Type)
	return slices.ContainsFunc(known, func(of types.Type) bool { return sameEmbeds(of, t) })
}

// publicMemberGenericLiftAccess is publicMemberLiftAccess for the lift of a generic struct's field, which any struct of its
// shape shares: `type queue[T any] struct{ Items []struct{ V T } }` and `func Hold[E any](v E) struct{ V E }`.
func publicMemberGenericLiftAccess(lift *genericStructLift, liftName string, access string) string {
	packageLock.Lock()
	defer packageLock.Unlock()

	if access == "" && generatedTypeScope(liftName) != "public" && packagePublicMemberGenericStructs[lift.shape] {
		return "public "
	}

	return access
}

// isSharedAnonType reports whether t is an anonymous struct or interface collectSharedAnonTypes or collectHomedAnonTypes recorded. A type that
// names a function's own type is none, though the record can hold its text from the package type of the same name.
func isSharedAnonType(t types.Type) bool {
	if t == nil {
		return false
	}

	signature := liftSignature(t) // takes packageLock itself

	packageLock.Lock()
	defer packageLock.Unlock()

	_, shared := packageSharedAnonTypes[signature]
	_, homed := packageHomedAnonTypes[signature]
	return (shared || homed) && !mentionsLocalType(t)
}

// mentionsLocalType reports whether t names a type declared inside a function.
func mentionsLocalType(t types.Type) bool {
	return len(localTypesIn(t)) > 0
}

// localTypesIn returns the function-local named types t mentions, in the order it mentions them, each once.
func localTypesIn(t types.Type) []*types.Named {
	var found []*types.Named

	visitTypesIn(t, func(t types.Type) {
		if named, ok := t.(*types.Named); ok && functionLocalNamed(named) {
			found = append(found, named)
		}
	})

	return found
}

// erasedTypeParamsIn returns the type parameters t mentions that are erased to their pointer (pointerCoreConstraint), in
// the order it mentions them.
func erasedTypeParamsIn(t types.Type) []*types.TypeParam {
	var found []*types.TypeParam

	visitTypesIn(t, func(t types.Type) {
		if typeParam, ok := t.(*types.TypeParam); ok {
			if _, erased := pointerCoreConstraint(typeParam); erased {
				found = append(found, typeParam)
			}
		}
	})

	return found
}

// localAliasesIn returns the aliases declared in a function that t is written with, in the order it is written with them.
func localAliasesIn(t types.Type) []*types.Alias {
	var found []*types.Alias

	visitTypesIn(t, func(t types.Type) {
		if alias, ok := t.(*types.Alias); ok && alias.Obj().Pkg() != nil && alias.Obj().Parent() != alias.Obj().Pkg().Scope() {
			found = append(found, alias)
		}
	})

	return found
}

// visitTypesIn calls found with every type written in t, t itself included, once each: an alias, then the type it stands
// for. A named type is visited with its type arguments and not entered.
func visitTypesIn(t types.Type, found func(t types.Type)) {
	seen := map[types.Type]bool{}

	var visit func(t types.Type)

	visit = func(t types.Type) {
		if t == nil || seen[t] {
			return
		}

		seen[t] = true

		if alias, ok := t.(*types.Alias); ok {
			found(alias)
		}

		found(types.Unalias(t))

		switch typ := types.Unalias(t).(type) {
		case *types.Named:
			for i := range typ.TypeArgs().Len() {
				visit(typ.TypeArgs().At(i))
			}
		case *types.Pointer:
			visit(typ.Elem())
		case *types.Slice:
			visit(typ.Elem())
		case *types.Array:
			visit(typ.Elem())
		case *types.Chan:
			visit(typ.Elem())
		case *types.Map:
			visit(typ.Key())
			visit(typ.Elem())
		case *types.Signature:
			for _, tuple := range []*types.Tuple{typ.Params(), typ.Results()} {
				for i := range tuple.Len() {
					visit(tuple.At(i).Type())
				}
			}
		case *types.Struct:
			for i := range typ.NumFields() {
				visit(typ.Field(i).Type())
			}
		case *types.Interface:
			for i := range typ.NumMethods() {
				visit(typ.Method(i).Type())
			}
		}
	}

	visit(t)
}

// sharedAnonTypeIsPublic reports whether t is one whose lift has to be public.
func sharedAnonTypeIsPublic(t types.Type) bool {
	if t == nil || mentionsLocalType(t) {
		return false
	}

	signature := liftSignature(t) // takes packageLock itself

	packageLock.Lock()
	defer packageLock.Unlock()

	_, homed := packageHomedAnonTypes[signature]
	return homed || packageSharedAnonTypes[signature]
}

// liftUncalledInstantiationAnonStructs lifts the written type arguments of a generic FUNCTION instantiation
// used as a value rather than called, `fv := two[int, []*struct{ B string }]`. A called instantiation is
// lifted by convCallExpr before its callee renders; a value instantiation renders through convIndexExpr or
// convIndexListExpr and was never lifted, so the raw Go `struct{…}` text reached the C# type argument. A
// call's own callee reaches here too when convCallExpr renders it, and then every struct is already lifted
// (liftedTypeExists), so nothing is minted twice. A generic TYPE instantiation (`pair[int, *struct{…}]{}`)
// is not this function's: its composite type lifts on its own path, unchanged.
func (v *Visitor) liftUncalledInstantiationAnonStructs(base ast.Expr, typeArgs []ast.Expr) {
	var ident *ast.Ident

	switch typed := ast.Unparen(base).(type) {
	case *ast.Ident:
		ident = typed
	case *ast.SelectorExpr:
		ident = typed.Sel
	default:
		return
	}

	instance, isInstance := v.info.Instances[ident]

	if !isInstance {
		return
	}

	if _, isFunc := instance.Type.(*types.Signature); !isFunc {
		return
	}

	v.liftWrittenTypeArgAnonStructs(typeArgs)
}

// liftConversionTargetAnonStruct lifts -- and publishes, as liftExplicitAnonStructTypeArgs does -- a non-empty
// anonymous struct written in a CONVERSION's type, `q := (*struct{ Name string })(e)`, under the name a composite
// literal in the same position takes: the assigned variable's (visitAssignStmt passes it) or "type". A shape already
// lifted anywhere in the package is reused by signature (visitStructType's reuse block), so two conversions to one
// shape share one C# type.
//
// Without it the pointee had no lift at all: the conversion's emission named it through the deferred dynamic-type
// marker, which resolved to nothing and fell back to the raw Go signature, `Reinterpret<Employee, struct{Name
// string; Age int}>()`, which is not C# (the PointerConversionAnonymousTarget guard).
func (v *Visitor) liftConversionTargetAnonStruct(callExpr *ast.CallExpr, name string) {
	if callExpr == nil || callExpr.Fun == nil {
		return
	}

	if tv, isType := v.info.Types[callExpr.Fun]; !isType || !tv.IsType() {
		return
	}

	structType, exprType := v.extractStructType(callExpr.Fun)

	if structType == nil || v.liftedTypeExists(structType) {
		return
	}

	v.liftAtCallBoundary = true
	v.indentLevel++
	v.visitStructType(structType, exprType, name, nil, true, nil)
	v.indentLevel--
	v.liftAtCallBoundary = false
}

// liftDeclaredAnonStructTypeArgs lifts -- and publishes, as liftExplicitAnonStructTypeArgs does -- every non-empty
// anonymous struct written as a TYPE ARGUMENT of a var declaration's type, `var seen Set[struct{ name string }]`,
// under the var's name, the name a struct written as the declared type itself takes.
//
// The declared-type lifts in visitValueSpec find an anonymous struct through extractStructType, which walks type
// COMPOSITION (pointer, slice, array, map, channel) but not instantiation, so a type argument was never lifted: the
// declaration rendered through the deferred dynamic-type marker, which resolved to nothing and fell back to the raw
// Go signature, `Set<struct{name string; kind int32}> seen = default;`, which is not C#. The identical struct in a
// composite literal beside it was lifted, but function-scoped and unpublished, so nothing joined the two.
//
// Publishing (liftAtCallBoundary) is what makes the two one type: Go treats identical struct types as the same type,
// so `seen.AddIfAbsent(key)` with `key := struct{ name string }{…}` must find ONE C# type at both sites, and
// visitStructType's signature-keyed reuse block gives the composite literal the name this lift publishes.
//
// Bounds, stated: struct fields, parameters, results and composite-literal types written as `G[struct{…}]` are not
// handled here. A census of Go 1.26.10's standard library (production and tests, cmd and testdata excluded) finds the
// shape only as a called instantiation (liftExplicitAnonStructTypeArgs' six sites) and in no declaration, field or
// literal type, so those positions are left to the first measurement that needs them.
func (v *Visitor) liftDeclaredAnonStructTypeArgs(typeExpr ast.Expr, name string) {
	for _, typeArg := range declaredTypeArgs(typeExpr) {
		structType, exprType := v.extractStructType(typeArg)

		if structType != nil && !v.liftedTypeExists(structType) {
			savedBoundary := v.liftAtCallBoundary
			v.liftAtCallBoundary = true
			v.visitStructType(structType, exprType, name, nil, true, nil)
			v.liftAtCallBoundary = savedBoundary
		}

		v.liftComposedAnonTypes(typeArg)
	}
}

// declaredTypeArgs returns the type arguments of every instantiation a declared type expression reaches, through
// composition (`*G[A]`, `[]G[A]`, `map[K]G[A]`) and nesting (`G[H[A]]` yields `H[A]` and then `A`), in source order.
// In a type position an index expression is always an instantiation: an array type parses as *ast.ArrayType.
func declaredTypeArgs(typeExpr ast.Expr) []ast.Expr {
	var typeArgs []ast.Expr
	var walk func(ast.Expr)

	walk = func(expr ast.Expr) {
		var indices []ast.Expr

		switch typed := expr.(type) {
		case *ast.IndexExpr:
			indices = []ast.Expr{typed.Index}
		case *ast.IndexListExpr:
			indices = typed.Indices
		default:
			for _, operand := range composedTypeOperands(expr) {
				walk(operand)
			}

			return
		}

		for _, index := range indices {
			typeArgs = append(typeArgs, index)
			walk(index)
		}
	}

	if typeExpr != nil {
		walk(typeExpr)
	}

	return typeArgs
}

// funcTypeAnonStructs returns every non-empty anonymous struct literal written inside a FUNC TYPE that a declared
// type expression reaches, in source order: `var f func(struct{ X int }) int`, a struct field `f func(struct{…})`,
// an alias `type A = func(struct{…})`, a func type nested in a declared signature `func takes(cb func(struct{…}))`,
// and every composition around and under the func type (`chan func(struct{…})`, `func(*struct{…},
// map[K]struct{…})`). A type argument is walked too, so `Set[func(struct{…})]` and `func(Set[struct{…}])` are found.
//
// The declared-type lifts each site already makes (extractStructType, declaredTypeArgs) walk composition and
// instantiation but stop at a func type, and a func declaration or func literal lifts only its OWN parameter and
// result structs (liftSignatureDynamicTypes), so a struct one func type further down had no lift: the declaration
// rendered the raw Go `struct{…}` text and the run was refused by name as an unresolved dynamic type (the
// NestedAnonStructLift guard). A struct reached by composition alone, outside any func type, is not returned:
// those lifts already exist and are left exactly as they are.
//
// A struct found here is not descended into: lifting it visits its fields, and a field's own func type is lifted
// at the struct-field site, which calls this walker as well.
func funcTypeAnonStructs(typeExpr ast.Expr) []*ast.StructType {
	var found []*ast.StructType
	var walk func(expr ast.Expr, underFunc bool)

	walk = func(expr ast.Expr, underFunc bool) {
		switch typed := expr.(type) {
		case nil:
			return
		case *ast.StructType:
			if underFunc && !isEmptyStruct(typed) {
				found = append(found, typed)
			}
		case *ast.FuncType:
			for _, fields := range []*ast.FieldList{typed.Params, typed.Results} {
				if fields == nil {
					continue
				}

				for _, field := range fields.List {
					walk(field.Type, true)
				}
			}
		case *ast.IndexExpr:
			walk(typed.Index, underFunc)
		case *ast.IndexListExpr:
			for _, index := range typed.Indices {
				walk(index, underFunc)
			}
		default:
			for _, operand := range composedTypeOperands(expr) {
				walk(operand, underFunc)
			}
		}
	}

	walk(typeExpr, false)

	return found
}

// liftFuncTypeAnonStructs lifts -- and publishes, as liftDeclaredAnonStructTypeArgs does -- every anonymous struct
// funcTypeAnonStructs finds in a declared type, under the name a struct written as the declared type itself takes.
// target is the builder the site's own struct lift writes to (nil for the current output), so each lift lands
// beside the declaration's other lifts, and it reports whether any struct was lifted. Publishing is what lets the func literal assigned to the declaration, which
// spells the same struct in its own signature, name the same C# type.
func (v *Visitor) liftFuncTypeAnonStructs(typeExpr ast.Expr, name string, target *strings.Builder) (lifted bool) {
	for _, structType := range funcTypeAnonStructs(typeExpr) {
		if v.liftFuncTypeAnonStruct(structType, name, target) {
			lifted = true
		}
	}

	return lifted
}

// liftFuncTypeAnonStruct lifts and publishes one struct that funcTypeAnonStructs found, and reports whether it had no lift yet.
func (v *Visitor) liftFuncTypeAnonStruct(structType *ast.StructType, name string, target *strings.Builder) bool {
	if v.liftedTypeExists(structType) {
		return false
	}

	savedBoundary := v.liftAtCallBoundary
	v.liftAtCallBoundary = true
	v.visitStructType(structType, v.getType(structType, false), name, nil, true, target)
	v.liftAtCallBoundary = savedBoundary

	return true
}

// liftCallTypeOperandAnonStructs lifts and publishes every anonymous struct inside a func type that a call writes in a
// TYPE position: a builtin's type operand (`make(chan func(struct{ I int }) int, 1)`, `new(func(struct{…}))`) or a
// conversion's target (`(func(struct{…}))(f)`). It runs first in convCallExpr, ahead of every arm that renders a type,
// because the make and new arms return early. A struct such a type reaches by composition alone is not this
// function's: those positions lift on their own paths, unchanged.
func (v *Visitor) liftCallTypeOperandAnonStructs(callExpr *ast.CallExpr) {
	operands := append([]ast.Expr{callExpr.Fun}, callExpr.Args...)

	for _, operand := range operands {
		if tv, ok := v.info.Types[operand]; !ok || !tv.IsType() {
			continue
		}

		v.indentLevel++
		v.liftFuncTypeAnonStructs(operand, "type", nil)
		v.indentLevel--
	}
}
