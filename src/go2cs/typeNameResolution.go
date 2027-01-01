// typeNameResolution.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns TYPE-NAME RENDERING: given a Go type, produce the string to write into C#.
//
// There are six of these and choosing the wrong one is a silent correctness bug the compiler
// cannot catch, so each name states WHO CONSUMES its output — which is the whole taxonomy:
//
//	getAliasQualifiedTypeName   the workhorse. Go-shaped name (`[]atomic.Int32`, `*Reader`) qualified
//	                            with whatever file-local package alias is in scope. Emitted into a
//	                            converted BODY, where visitFile has supplied the matching `using`.
//	                            Most-called by far, and the base every renderer below builds on.
//	getFullyQualifiedTypeName   the same Go-shaped name in its alias-free form
//	                            (`sync.atomic_package.Int32`). REQUIRED for anything a GENERATOR
//	                            consumes — GoType attribute strings and package_info records live in
//	                            files that carry no `using` directives, so an alias resolves to
//	                            nothing there.
//	getScopeCheckedTypeName     the alias-qualified form when every package it names is actually
//	                            imported by this file, and the fully-qualified form when one is not.
//	                            That check is the difference: it is the only renderer that GUARANTEES
//	                            its output resolves in the file receiving it. Body emission only —
//	                            never generator-consumed strings.
//	getCSharpTypeName           C#-shaped rather than Go-shaped: the Go->C# name mapping applied on
//	                            top of the alias-qualified form (`slice<byte>`, not `[]byte`). Reach
//	                            for it wherever the string lands in a C# TYPE position — a
//	                            declaration, an element type, a generic argument.
//	getExpressionTypeName       convenience over the workhorse: resolve an EXPRESSION to its type,
//	                            then name it.
//	getRefParameterTypeName     the C#-shaped spelling a `ref` parameter position needs — a pointer
//	                            renders as `ref T` rather than as a box.
//
// The rule of thumb: if the string lands in generated C# that a human reads, prefer the alias-
// qualified forms; if it lands in metadata a tool parses, use getFullyQualifiedTypeName.
//
// The alias plumbing (getAliasedTypeName, foreignAliasedTypeName, markImportedTypeAliasUsed) lives
// here too, since it is what makes the short forms legal.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ritchiecarroll/hashset"
)

// genericAliasTarget answers the TARGET of a Go 1.24 generic type alias (`type A[T any] = Box[T]`),
// instantiated or not, and false for every other type. A generic alias renders as its target
// wherever it is named, because C# has no generic alias: a `using` directive cannot declare type
// parameters (`using A<T> = Box<T>;` is CS1002), and a closed `using` alias cannot take type
// arguments at a use site (CS0307). Go's alias IS its target (identity, method set,
// assignability), so the rendering is exact; only the alias NAME is lost, and the declaration
// keeps it as a comment (visitTypeSpec). A PLAIN alias has no type parameters or arguments and
// never reaches here, so it keeps its own name byte for byte, including a plain alias of an
// instantiated generic (`type IntBox = Box[int]`).
// Ruled in docs/phase4/DESIGN-generic-type-aliases.md.
//
// A generic DEFINED type over the empty interface (`type E[T any] interface{}`) renders the same way, as `any`. The
// type without parameters, `type E interface{}`, is a `global using` alias of `any` (interfaceAliasRHS), because no
// primitive or converted struct implements a nested C# interface; with parameters it has no `using` form either, and
// its uses named an `E<T>` that nothing declares (CS0246).
func genericAliasTarget(t types.Type) (types.Type, bool) {
	if named, ok := t.(*types.Named); ok && named.TypeParams().Len() > 0 {
		if iface, isInterface := named.Underlying().(*types.Interface); isInterface && iface.Empty() {
			return types.Universe.Lookup("any").Type(), true
		}

		return nil, false
	}

	alias, ok := t.(*types.Alias)

	if !ok {
		return nil, false
	}

	if (alias.TypeArgs() == nil || alias.TypeArgs().Len() == 0) && (alias.TypeParams() == nil || alias.TypeParams().Len() == 0) && !localAliasCarriesTypeParam(alias) {
		return nil, false
	}

	return types.Unalias(alias), true
}

// localAliasCarriesTypeParam reports whether alias is declared in a generic function and its target is built from the
// function's type parameters: `type alias = key` or `type list = []T` in `func f[T any]()`. Its `global using` would name
// a T that is out of scope there. An alias of an anonymous struct or interface keeps its own form: its target has a name
// only through the lift the declaration makes.
func localAliasCarriesTypeParam(alias *types.Alias) bool {
	obj := alias.Obj()

	if obj.Pkg() == nil || obj.Parent() == nil || obj.Parent() == obj.Pkg().Scope() {
		return false
	}

	switch types.Unalias(alias).(type) {
	case *types.Struct, *types.Interface:
		return false
	}

	return localTypeCarriesTypeParam(alias.Rhs(), obj.Pkg().Scope(), 0)
}

// genericAliasUse is the C# name of an instantiation expression (`E[int]`, `Pair[K, V]`) that names a type which renders
// as its target (genericAliasTarget). A type switch's case converts its type as an expression, and spelled the
// alias's own name there, which nothing declares (CS0246).
func (v *Visitor) genericAliasUse(expr ast.Expr) (string, bool) {
	tv, ok := v.info.Types[expr]

	if !ok || !tv.IsType() {
		return "", false
	}

	if _, isAlias := genericAliasTarget(tv.Type); !isAlias {
		return "", false
	}

	return v.getCSharpTypeName(tv.Type), true
}

// isForeignUnexportedAlias reports whether aliasObj is an unexported alias another package declares. Its package
// publishes exported aliases only, and declares each as a `global using` of its own assembly, so the name resolves
// nowhere else. The package is compared by path: a test variant of the converted package is not another package.
func isForeignUnexportedAlias(aliasObj *types.TypeName, current *types.Package) bool {
	return !aliasObj.Exported() && current != nil && aliasObj.Pkg().Path() != current.Path()
}

// isUnpublishedForeignAlias reports whether t is another package's alias that no `global using` of this package names,
// because this package does not import the alias's.
func isUnpublishedForeignAlias(t types.Type, current *types.Package) bool {
	alias, ok := t.(*types.Alias)

	if !ok || alias.Obj().Pkg() == nil || alias.Obj().Pkg() == current {
		return false
	}

	return !importedTypeAliasPublishedBy(alias.Obj(), alias.Obj().Pkg())
}

// getExpressionTypeName resolves expr to its type and names it with getAliasQualifiedTypeName —
// the convenience spelling for the common "I have an expression, I need its type name" caller.
//
// It carries one side effect the bare renderer cannot: a channel whose ELEMENT is an anonymous
// struct or interface must have that element lifted to a named declaration before anything can
// refer to it, so the lift happens here, once, the first time such a channel type is named.
func (v *Visitor) getExpressionTypeName(expr ast.Expr, underlying bool) string {

	if chanType, ok := expr.(*ast.ChanType); ok {
		// Check if the channel value is an anonymous struct
		if structType, exprType := v.extractStructType(chanType.Value); structType != nil && !v.liftedTypeExists(structType) {
			v.indentLevel++
			v.visitStructType(structType, exprType, "channel", nil, true, nil)
			v.indentLevel--
		}

		// Check if the channel value is an anonymous interface
		if interfaceType, exprType := v.extractInterfaceType(chanType.Value); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
			v.indentLevel++
			v.visitInterfaceType(interfaceType, exprType, "channel", nil, true, nil)
			v.indentLevel--
		}
	}

	return v.getAliasQualifiedTypeName(v.getType(expr, underlying), underlying)
}

// collectTypePackages records the import paths of every foreign (non-current-package) named type
// reachable in t — directly, or as a pointer/slice/array/map/chan element, a generic type argument,
// or a func-signature parameter/result — into referencedForeignPackages, plus the pseudo-path
// "unsafe" for an unsafe.Pointer basic. These are the packages whose short-alias type names
// (`pkg.Type`, `@unsafe.Pointer`) the converter emits, so visitFile can supply the matching
// `using <alias> = <namespace>;`. A named type is recorded by its own package only — its underlying
// fields belong to its own declaration and are not emitted inline, so the walk does not recurse into
// Underlying (which also avoids cycles on recursive struct types).
func (v *Visitor) collectTypePackages(t types.Type, seen map[types.Type]bool) {
	v.walkTypePackages(t, seen, v.referencedForeignPackages.Add)
}

// walkTypePackages is collectTypePackages' walk with its destination passed in, so a pre-pass can ask which
// packages a type reaches without registering them (collectTransitiveUsingAliases).
func (v *Visitor) walkTypePackages(t types.Type, seen map[types.Type]bool, add func(string) bool) {
	if t == nil {
		return
	}

	if seen == nil {
		seen = map[types.Type]bool{}
	}

	if seen[t] {
		return
	}

	seen[t] = true

	switch u := t.(type) {
	case *types.Basic:
		if u.Kind() == types.UnsafePointer {
			add("unsafe")
		}
	case *types.Named:
		if obj := u.Obj(); obj != nil {
			if pkg := obj.Pkg(); pkg != nil && pkg != v.pkg {
				add(pkg.Path())
			}
		}

		if typeArgs := u.TypeArgs(); typeArgs != nil {
			for i := range typeArgs.Len() {
				v.walkTypePackages(typeArgs.At(i), seen, add)
			}
		}
	case *types.Pointer:
		v.walkTypePackages(u.Elem(), seen, add)
	case *types.Slice:
		v.walkTypePackages(u.Elem(), seen, add)
	case *types.Array:
		v.walkTypePackages(u.Elem(), seen, add)
	case *types.Map:
		v.walkTypePackages(u.Key(), seen, add)
		v.walkTypePackages(u.Elem(), seen, add)
	case *types.Chan:
		v.walkTypePackages(u.Elem(), seen, add)
	case *types.Signature:
		if params := u.Params(); params != nil {
			for i := range params.Len() {
				v.walkTypePackages(params.At(i).Type(), seen, add)
			}
		}

		if results := u.Results(); results != nil {
			for i := range results.Len() {
				v.walkTypePackages(results.At(i).Type(), seen, add)
			}
		}
	}
}

// signatureReachesNamedFuncType reports whether any param/result of sig is (or, through
// pointer/slice/array/map/chan wrappers, contains) the named func type target, either directly or
// through the signature of another named func type it names: `type stateFn func(*lexer) stateFn`
// reaches stateFn, and so do `type A func() B` with `type B func() A`. namedFuncTypeForSignature
// uses it: a local declared from a method group needs target's named delegate only where target's
// own signature leads back to target, so that the values reassigned into the local are target's.
// A signature that names some OTHER func type (`type Middleware func(Handler) Handler`) is written
// structurally, `Func<Handler, Handler>`. Struct fields are not descended into (a struct-typed param
// does not make the delegate recursive).
func signatureReachesNamedFuncType(sig *types.Signature, target *types.Named) bool {
	visited := map[*types.Named]bool{}

	var reachesSig func(sig *types.Signature) bool
	var reaches func(t types.Type) bool

	reaches = func(t types.Type) bool {
		switch typ := t.(type) {
		case *types.Named:
			nestedSig, ok := typ.Underlying().(*types.Signature)

			if !ok {
				return false
			}

			if typ.Origin() == target.Origin() {
				return true
			}

			if visited[typ] {
				return false
			}

			visited[typ] = true

			return reachesSig(nestedSig)
		case *types.Pointer:
			return reaches(typ.Elem())
		case *types.Slice:
			return reaches(typ.Elem())
		case *types.Array:
			return reaches(typ.Elem())
		case *types.Map:
			return reaches(typ.Key()) || reaches(typ.Elem())
		case *types.Chan:
			return reaches(typ.Elem())
		}

		return false
	}

	reachesSig = func(sig *types.Signature) bool {
		for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
			if tuple == nil {
				continue
			}

			for i := range tuple.Len() {
				if reaches(tuple.At(i).Type()) {
					return true
				}
			}
		}

		return false
	}

	return reachesSig(sig)
}

// getAliasQualifiedTypeName renders t as the Go-shaped type name to write into a converted body,
// qualifying foreign types with the file-local package alias (`atomic.Int32`, `[]time.Duration`).
// It is the base every other renderer in this file builds on, and the most-called of the six.
//
// "Alias-qualified" is a promise about the FORM, not about scope: the alias is emitted whether or
// not this file imports the package, because collectTypePackages records every foreign package
// touched here and visitFile then supplies the matching `using <alias> = <namespace>;`. A caller
// that cannot rely on that plumbing — because it is emitting into a generated file with no usings —
// wants getFullyQualifiedTypeName; a caller that wants the short form only when it is provably
// legal wants getScopeCheckedTypeName.
//
// isUnderlying asks for a named type's underlying representation instead of its own name.
func (v *Visitor) getAliasQualifiedTypeName(t types.Type, isUnderlying bool) string {
	if t == nil {
		return ""
	}

	if target, ok := genericAliasTarget(t); ok {
		return v.getAliasQualifiedTypeName(target, isUnderlying)
	}

	// Register any foreign package whose type is emitted here so visitFile can supply the file-local
	// `using <alias> = <namespace>;` even when the file did not import the package under its canonical
	// name (inferred type, blank/non-canonical alias import) — see the field comment. Walks composites
	// and generics so an element/argument type (`[]time.Duration`, `map[K]abi.Kind`, unsafe.Pointer
	// inside a slice) registers too, since those are emitted through the string path below without
	// recursing into getAliasQualifiedTypeName.
	v.collectTypePackages(t, nil)

	// The SPELLED type is read here, not the type an alias denotes: an alias of a pointer type
	// (`type NodePtr = *Node`) is rendered by its own name below, as Go writes it. Every other
	// pointer-type read in the converter decides what an expression IS and resolves the alias
	// (TestPointerTypeReadsResolveAliases).
	if pointer, ok := t.(*types.Pointer); ok {
		return "*" + v.getAliasQualifiedTypeName(pointer.Elem(), isUnderlying)
	}

	// A type parameter whose constraint type-set is a single non-tilde pointer term (`[P *T]`)
	// is ERASED: the singleton type set makes P definitionally *T at every instantiation, so it
	// renders as the pointer type itself and the whole existing pointer rendering chain applies
	// (its element may itself be another type parameter, which renders by name). Gated on the
	// CURRENT function's identity set (typeParamErased) so a declined declaration's parameter —
	// a generic named type's, a receiver type parameter — keeps its bare name coherently rather
	// than half-erasing. Non-erased type parameters keep the t.String() fallthrough.
	if typeParam, ok := t.(*types.TypeParam); ok {
		if pointer, ok := v.typeParamErased(typeParam); ok {
			return "*" + v.getAliasQualifiedTypeName(pointer.Elem(), isUnderlying)
		}
	}

	// A FOREIGN type ALIAS whose TARGET lives in yet ANOTHER package — `os.FileInfo = fs.FileInfo`
	// (os/types.go, target in io/fs) — is emitted as an assembly-scoped `global using FileInfo =
	// go.io.fs_package.FileInfo;` in ITS OWN package's conversion, NOT as a member of that package's C#
	// class, so a cross-package reference `os_package.FileInfo` does not resolve (CS0426, path/filepath's
	// `os.Lstat` func value). Render the alias's TARGET instead. Gated to a DIFFERENT-package target: an
	// alias to a SAME-package type (`CrossPkgLib.Temperature = Celsius`) already resolves through the
	// existing `ꓸ` global-using alias, so it is left untouched (no churn on that mechanism).
	if alias, ok := t.(*types.Alias); ok {
		if aliasObj := alias.Obj(); aliasObj != nil && aliasObj.Pkg() != nil && aliasObj.Pkg() != v.pkg {
			if targetNamed, ok := types.Unalias(t).(*types.Named); ok {
				if targetObj := targetNamed.Obj(); targetObj != nil && targetObj.Pkg() != nil && targetObj.Pkg() != aliasObj.Pkg() {
					return v.getAliasQualifiedTypeName(targetNamed, isUnderlying)
				}
			}

			// An alias name two same-named imports both publish has no `global using` to render
			// through (see ambiguousImportedTypeAliases), so render its TARGET, which go/types
			// resolved to the right package: `afoo.Alias` renders `afoo.Inner`.
			// Nor has an UNEXPORTED alias of another package, whose name a Go caller never writes but reads as
			// a result type: golang/protobuf's `func MessageName(m Message) messageName`, over `type
			// messageName = string`, declared `proto.messageName name` in ptypes (CS0426).
			if importedTypeAliasIsAmbiguous(aliasObj) || isForeignUnexportedAlias(aliasObj, v.pkg) {
				return v.getAliasQualifiedTypeName(types.Unalias(t), isUnderlying)
			}
		}
	}

	// The SAME rule, one assembly boundary further in: under the WHITE-BOX reference model the
	// production sources are not compiled into the test assembly, so a `global using` the PRODUCTION
	// emission declares is not in scope for a converted `_test.go`. Go says these are one package —
	// `export_test.go`'s `var Atime = atime` names `FileInfo` unqualified — but C# says the alias
	// lives in the referenced assembly and nothing here declares it (CS0246, os's export_test). Render
	// the alias's TARGET, exactly as the foreign arm above does for the same alias reached from
	// another package. An alias DECLARED by a `_test.go` file emits its own `global using` into this
	// assembly and is left alone, and the target is taken through types.Unalias so a non-Named target
	// (`type buf = []byte`) resolves too — the whole alias name, not just a cross-package one, is what
	// the assembly boundary swallows.
	if alias, ok := t.(*types.Alias); ok && v.options.testWhiteboxReference {
		if aliasObj := alias.Obj(); aliasObj != nil && aliasObj.Pkg() == v.pkg && !v.declaredInTestFile(aliasObj) {
			if target := types.Unalias(t); target != t {
				return v.getAliasQualifiedTypeName(target, isUnderlying)
			}
		}
	}

	// The MIRROR of that rule for the alias the arm above deliberately leaves alone. An alias a
	// `_test.go` file DECLARES emits its own `global using` into this assembly — but the assembly has
	// TWO variant classes, and the EXTERNAL one reaches the alias by package qualification, because
	// Go says `netip.AddrDetail` (export_test.go is part of package netip during a test build). A
	// `global using` is a member of no class, so that spelling is CS0426 — `AddrDetail` does not exist
	// in `netip_package`, net/netip's last one-line wall.
	//
	// Render it BARE. The internal half's `global using AddrDetail = …` is compilation-scoped and
	// this emission lands in the SAME compilation, so the bare name is exactly what resolves — and it
	// is the same spelling the internal half's own files use, which keeps one Go name to one C# name
	// across both halves. Rendering the TARGET instead would resolve too, but it would spell one
	// alias two different ways depending on which half named it.
	if name, bare := v.testDeclaredAliasSpelledBare(t); bare {
		return name
	}

	if name, ok := v.liftedNameFor(t); ok {
		return name
	}

	// An array/slice type is rendered structurally — the `[N]`/`[]` marker plus the recursively
	// resolved element — rather than via t.String() below (mirrors getFullyQualifiedTypeName). t.String()
	// yields a path-qualified string (`[]*internal/abi.Type`) whose cross-package last-segment
	// slash-strip eats everything before the slash INCLUDING a pointer marker, so the element's
	// `*` is silently dropped (`slice<abi.Type>` instead of `slice<ж<abi.Type>>` — reflect
	// CS1503 ×16, plus SILENTLY WRONG type asserts that compiled). Recursing on the element also
	// resolves a lifted element and a cross-package generic element through their own arms.
	switch composite := t.(type) {
	case *types.Array:
		return fmt.Sprintf("[%d]%s", composite.Len(), v.getAliasQualifiedTypeName(composite.Elem(), isUnderlying))
	case *types.Slice:
		return "[]" + v.getAliasQualifiedTypeName(composite.Elem(), isUnderlying)
	case *types.Chan:
		// Structural like slices/arrays so a LIFTED element resolves - `make(chan dialResult)`
		// where dialResult is a FUNCTION-LOCAL type (net dialParallel) rendered
		// `channel<dialResult>` while every composite used the lifted name (CS0246).
		elem := v.getAliasQualifiedTypeName(composite.Elem(), isUnderlying)

		switch composite.Dir() {
		case types.RecvOnly:
			return "<-chan " + elem
		case types.SendOnly:
			return "chan<- " + elem
		default:
			return "chan " + elem
		}
	case *types.Map:
		// Structural like slices/chans — the t.String() path renders a PACKAGE-LOCAL value
		// type path-qualified (`map[chan<- os.Signal]*os/signal.handler`), whose cross-package
		// slash-strip eats everything before the slash including the map header (os/signal's
		// handlers.m emitted `map<channel/*<-*/<os.Signal>*handler>, >` — CS1003 cascade ×8).
		return fmt.Sprintf("map[%s]%s", v.getAliasQualifiedTypeName(composite.Key(), isUnderlying), v.getAliasQualifiedTypeName(composite.Elem(), isUnderlying))
	case *types.Signature:
		// Structural like the composites above: t.String() embeds slash-qualified import paths
		// for cross-package elements (`func(...*go/types.Package...)`), which the string-path
		// slash heuristics mis-qualify three different ways (go/importer's gccgo importer field,
		// net/http's TLSNextProto maps, traceviewer's MutatorUtilFunc — CS0234). Rendering each
		// element recursively keeps the file's short import-alias form (see signatureTypeName).
		return v.signatureTypeName(composite, isUnderlying)
	}

	// The internal white-box variant contains production and test declarations in one Go package,
	// but emits them into separate C# classes. Qualify a production-declared type through the
	// referenced production class before the ordinary same-package branch can erase its owner.
	if named, ok := t.(*types.Named); ok {
		if bridgeName, isBridge := v.whiteboxBridgeNamedType(named); isBridge {
			return bridgeName
		}
		if productionName, isProduction := v.whiteboxProductionNamedType(named); isProduction {
			return productionName
		}

		// PARKED (docs/phase4/DESIGN-w3a-wrapper-scaffolding.md's own arc, COORD ruling 2026-08-30) —
		// see the identical note on getFullyQualifiedTypeName's twin arm; this is the SAME question
		// for the alias-qualified renderer (what getCSharpTypeName/parameter and return types
		// actually use), which is why the mgcscavenge_test.cs/mpallocbits_test.cs target case routes
		// through HERE, not the other function alone. Not built on, not banked for this arc.
		if obj := named.Obj(); obj.Pkg() == v.pkg && (named.TypeArgs() == nil || named.TypeArgs().Len() == 0) {
			if renamed := getSanitizedIdentifier(obj.Name()); renamed != obj.Name() {
				return renamed
			}
		}
	}

	// A cross-package INSTANTIATED generic (e.g. `internal/runtime/atomic.Pointer[func(string,
	// string)]`) must be rendered structurally — `pkg.Name() + "." + Name[args…]` with each arg
	// recursively named — rather than from t.String(). The string form keeps the full import path,
	// and the slash-strip that would reduce it is skipped whenever the string contains '(' (to
	// protect func types), so a func-type type-argument leaves the full path AND the pkg.Name()
	// alias gets prepended → a doubled `atomic.@internal.runtime.atomic.Pointer` (CS0426).
	if named, ok := t.(*types.Named); ok {
		obj := named.Obj()

		if typeArgs := named.TypeArgs(); typeArgs != nil && typeArgs.Len() > 0 {
			args := make([]string, 0, typeArgs.Len())

			for i := 0; i < typeArgs.Len(); i++ {
				if shapeWitnessErasedPosition(named.Origin().Obj(), i) {
					continue
				}

				if proxyName, ok := v.constraintProxyArg(named, i); ok {
					args = append(args, proxyName)
				} else {
					args = append(args, v.getAliasQualifiedTypeName(typeArgs.At(i), false))
				}
			}

			// A shape-witness CARRIER names its canonical witness for each selected position after the declared
			// arguments, so the C# identity is the same wherever the Go type is written (shapeWitness.go).
			args = append(args, v.shapeWitnessInstanceArgs(named.Origin().Obj(), typeArgs, shapeWitnessGoAlias)...)

			if pkg := obj.Pkg(); pkg != nil && pkg != v.pkg {
				// Prefer THIS FILE's actual import alias for the type's package over the canonical
				// package NAME — the SAME rule the non-generic arm below already takes, against the
				// same CS0426, and that arm's own reason names the same shape: cryptobyte's asn1.go
				// aliases `encoding/asn1` because a subpackage took the canonical `asn1`. Only that
				// arm ever received the rule, because until go1.24 no file reached THIS one
				// generically. go1.24's `internal/sync` declares `package sync`, so unique/handle.go's
				// `isync "internal/sync"` beside a plain `"sync"` rendered the qualifier from the
				// package NAME, which importQualifier then maps to the Δ-renamed ROOT sync:
				// `Δsync.HashTrieMap<…>` names a type that does not exist (CS0426 ×2 at
				// unique/handle.cs:91,92, all three flavours). Reproduced at the 1.23.12 pin from a
				// four-package synthetic module, so it is a latent defect 1.24 merely reached first
				// rather than hop damage — and it is GENERIC-SPECIFIC: a non-generic type and a
				// function from that same aliased import already resolve correctly through the arm
				// below, which is why the corpus compiles today carrying six such same-name sites.
				//
				// Only EXPLICITLY-aliased imports populate importPathAliases, so an unaliased or
				// Δ-renamed import is absent and keeps the importQualifier fallback byte-for-byte —
				// the no-churn property the non-generic arm has demonstrated corpus-wide since it
				// took this rule, and why the 1.23.12 footprint is zero rather than merely small.
				aliasQualifier := importQualifier(pkg.Name())

				if fileAlias, ok := v.importPathAliases[pkg.Path()]; ok && fileAlias != "" {
					aliasQualifier = fileAlias
				}

				if qualifier, ok := v.dotImportCollisionQualifier(pkg); ok {
					aliasQualifier = qualifier
				}

				// The qualifier names the declaring package's class, so the member is spelled as that package
				// declares it: a name C# reserves or keeps as a keyword takes its sanitized spelling. That holds
				// for every foreign qualifier, not only a rooted one: a direct import of `inner.GetType[int]`
				// otherwise names `inner.GetType<nint>`, which the declaring package emits as `ΔGetType<nint>`
				// (CS0426 in the generated marker of a type built over it).
				member := getCoreSanitizedIdentifier(obj.Name())

				if qualifier, ok := v.transitiveImportCollisionQualifier(pkg); ok {
					aliasQualifier = qualifier
				}

				return fmt.Sprintf("%s.%s[%s]", aliasQualifier, member, strings.Join(args, ", "))
			}

			// A SAME-PACKAGE instantiated generic must ALSO render structurally — each type ARGUMENT
			// recursively named — rather than falling through to the t.String() path. When an argument
			// is itself cross-package, t.String() path-qualifies it (`curve[*repro/sub.Item]`), and the
			// cross-package slash-strip then eats everything before the slash INCLUDING the `curve[`
			// header, dropping the wrapper (crypto/elliptic's `*nistCurve[*nistec.P224Point]` →
			// `ж<nistec.P224Point>>`, a CS1519 cascade). Rendering args via getAliasQualifiedTypeName yields their
			// short, slash-free package-qualified names, so the header survives. getSanitizedIdentifier,
			// not the raw name, for the same reason the non-generic arm above takes it — a same-
			// package generic type can collision-rename too (PARKED, see that arm's note).
			args = append(v.localGenericOuterParams(named), args...)

			return fmt.Sprintf("%s[%s]", v.genericDeclarationName(named), strings.Join(args, ", "))
		}
	}

	var pkgPrefix string
	var plainPkgPrefix string
	var foreignPathPrefix string

	if named, ok := t.(*types.Named); ok {
		obj := named.Obj()
		pkg := obj.Pkg()

		// Handle builtin types with no package
		if pkg != nil && pkg != v.pkg {
			// Prefer THIS FILE's actual import alias for the type's package over the canonical
			// package name — cryptobyte's asn1.go imports `encoding/asn1` as `encoding_asn1`
			// (the vendored `.../cryptobyte/asn1` subpackage took the canonical `asn1`), so a
			// `*asn1.BitString` must render `encoding_asn1.BitString`, not `asn1.BitString` (which
			// resolves to the subpackage — CS0426). Only EXPLICITLY-aliased imports populate the map;
			// unaliased/Δ-renamed imports are absent and keep the importQualifier fallback — no churn.
			aliasQualifier := importQualifier(pkg.Name())

			if fileAlias, ok := v.importPathAliases[pkg.Path()]; ok && fileAlias != "" {
				aliasQualifier = fileAlias
			}

			if qualifier, ok := v.dotImportCollisionQualifier(pkg); ok {
				aliasQualifier = qualifier
			}

			qualifier, transitive := v.transitiveImportCollisionQualifier(pkg)

			if transitive {
				aliasQualifier = qualifier
			}

			// Two same-named imports both publish this type's key (see ambiguousImportedTypeAliases),
			// so no `global using` names it and the short Go name would be the qualified fallback --
			// which must spell the TARGET's member, collision rename included: log/slog's `Level` is
			// `ΔLevel` (it collides with its own method), so `slog.Level` would be CS0426. The
			// qualifier is already this file's own for the package, so the member alone is swapped.
			if named.TypeArgs().Len() == 0 {
				key := getSanitizedIdentifier(pkg.Name()) + "." + getCoreSanitizedIdentifier(obj.Name())

				if target, ok := ambiguousImportedTypeAliasTarget(key, pkg); ok {
					return aliasQualifier + "." + target[strings.LastIndex(target, ".")+1:]
				}

				// An EXPLICITLY-aliased import (`gotime "time"`) qualifies the type with the file's alias, and the
				// alias table is keyed by the DECLARED package name, so a member the package collision-renames kept
				// its Go name: `ж<gotime.Location>` where time declares `ΔLocation` (CS0426, sqlite-cs S10). Swap
				// the member and keep the alias. A member the table does not rename (cryptobyte's
				// `encoding_asn1.BitString`) keeps its spelling.
				if fileAlias, ok := v.importPathAliases[pkg.Path()]; ok && fileAlias != "" && fileAlias != pkg.Name() {
					// A key whose published target is NO member of the package's class (`type Token interface{}`
					// publishes the C# built-in `object`) names no member to swap: the file reaches it through the
					// `global using xmlꓸToken = object;` the import minted, exactly as an unaliased import does
					// (`ixml.Token` rendered `ixml.@object`, CS0426 x5, x/net webdav).
					if explicitAliasTargetIsNoMember(key, pkg) {
						return getAliasedTypeName(key)
					}

					if member, renamed := explicitAliasRenamedTypeMember(key, obj.Name(), pkg); renamed {
						return aliasQualifier + "." + member
					}
				}

				// A type its package emits as a `global using` over the empty interface (`type Token any`),
				// which this file reaches ONLY through another package's alias, with no import of the type's
				// own package, so no alias key was loaded for it: the Go name is no member of that package's
				// class (`lib.Token`, CS0426). Render what it stands for, exactly as any reference to that
				// would be rendered (see foreignUsingAliasOverEmptyInterface). A file that imports the
				// package holds the key and keeps its `pkgꓸName` alias route unchanged.
				if !importedTypeAliasPublished(key) && foreignUsingAliasOverEmptyInterface(obj) {
					return v.getAliasQualifiedTypeName(named.Underlying(), isUnderlying)
				}

				// The rooted qualifier names the declaring package's class, so the member is spelled as that package
				// declares it: `Equals` is `ΔEquals` there (object.Equals is reserved). A rename the declaring package
				// decides for a collision of its own has no record in a file that loads none of its metadata.
				if transitive {
					return aliasQualifier + "." + getCoreSanitizedIdentifier(obj.Name())
				}
			}

			pkgPrefix = aliasQualifier + "."
			plainPkgPrefix = pkg.Name() + "."
			foreignPathPrefix = pkg.Path() + "."
		}
	} else if alias, ok := t.(*types.Alias); ok {
		// Another package's ALIAS reaching here (one whose target is not a foreign defined type: an anonymous
		// struct, a basic type) carries its import PATH too, and the slash-strip below would leave the path's
		// last segment as its qualifier. That is the package NAME only when the two agree: modernc.org/sqlite/lib
		// declares `package sqlite3`, so `lib.Sqlite3_int64` named a package this file never imported (CS0246,
		// sqlite-cs S19). Reduce the path to the name, as the defined-type arm above does; where they agree the
		// result is what the strip produced.
		if pkg := alias.Obj().Pkg(); pkg != nil && pkg != v.pkg {
			plainPkgPrefix = pkg.Name() + "."
			foreignPathPrefix = pkg.Path() + "."
		}
	}

	// A NON-EMPTY anonymous struct/interface reaching this fallback was lifted by its
	// DECLARING file's visitor (this visitor's liftedTypeMap missed above — a cross-file
	// reference, or a same-file use ABOVE the declaration): resolve through the shared
	// package registry, or defer with a marker resolved after the file-visit barrier.
	// The raw t.String() fall-through below is never valid C# for these (B8: bytes'
	// `range compareTests` from bytes_test.go emitted `struct{a <>byte; …}` — CS1526
	// + ~170-error parser cascade).
	if !isUnderlying {
		if name := v.deferredDynamicTypeName(t); name != "" {
			// A marker an import's identical lift can answer now (sqlite-cs W2, forwardImportedStructLift).
			if strings.HasPrefix(name, dynamicTypeMarkerPrefix) {
				if imported := v.forwardImportedStructLift(t); imported != "" {
					return imported
				}
			}

			return name
		}
	}

	if name, ok := predeclaredNamedType(t, v.pkg); ok {
		return name
	}

	typeName := strings.ReplaceAll(t.String(), "..", "")

	// Remove the current package's path prefix from the type name. Use ReplaceAll, not a
	// single replace: a composite type (e.g. map[K]V) can name two current-package types, and
	// stripping only the first leaves a self-qualified one (which then also trips the slash
	// handling below for slash-bearing package paths like internal/platform → CS0246).
	typeName = replacePackagePathQualifier(typeName, v.pkg.Path(), "")

	// A FOREIGN named type's t.String() carries its full import-PATH qualifier; reduce it to the
	// package NAME here, because the generic last-segment slash-strip below assumes the path's
	// last segment IS the package qualifier. When the two differ — a major-version path tail —
	// the strip leaves the version segment behind as a phantom qualifier (`math/rand/v2.Rand` →
	// `v2.Rand`) and the alias prepend below then doubles it into `rand.v2.Rand` (`v2` read as a
	// member of class rand_package — CS0426, sort's test suite). An equal-name path reduces to
	// exactly what the slash-strip produced, so every existing emission is unchanged.
	if len(foreignPathPrefix) > 0 && strings.HasPrefix(typeName, foreignPathPrefix) {
		typeName = plainPkgPrefix + typeName[len(foreignPathPrefix):]
	}

	// The slash-strip below reduces a remaining cross-package import path to its last segment
	// (`internal/platform.Foo` → `platform.Foo`). It must NOT touch a composite type string whose
	// slashes are inside it — e.g. a func type `func(go2cs/x/sub.Record)` would be butchered to
	// `sub.Record)`. Such strings are converted structurally downstream (convertToCSFunc... +
	// convertImportPathToNamespace handle their inner package paths), so skip the strip for them.
	if !strings.HasPrefix(typeName, "func") && !strings.Contains(typeName, "(") {
		slashIndex := strings.LastIndex(typeName, "/")

		if slashIndex != -1 {
			typeName = typeName[slashIndex+1:]
		}
	}

	if len(pkgPrefix) > 0 && !strings.HasPrefix(typeName, pkgPrefix) {
		// A Δ-renamed import alias (importQualifier) diverges from the PLAIN package name that
		// t.String() carries (`sync.Pool` under alias `Δsync`): strip the plain qualifier before
		// prepending the alias, or the name doubles — `Δsync.sync.Pool`, `'sync' does not exist
		// in the type 'sync_package'` (io/syscall CS0426 ×22). When alias == plain name the
		// HasPrefix guard above already short-circuits, so this strip only fires on renames.
		if len(plainPkgPrefix) > 0 && strings.HasPrefix(typeName, plainPkgPrefix) {
			typeName = typeName[len(plainPkgPrefix):]
		}

		return pkgPrefix + typeName
	}

	return typeName
}

// getFullyQualifiedTypeName renders t as the Go-shaped type name in its alias-free form
// (`sync.atomic_package.Int32`), so the string resolves inside `namespace go;` with no `using` in
// scope. That is what generator-consumed metadata needs — GoType attribute strings and
// package_info records land in files the converter emits without any import aliases, where an
// alias-qualified name names nothing.
//
// It mirrors getAliasQualifiedTypeName arm for arm (pointers, erased pointer-core type params,
// methodless named func types, lifted anonymous types, array/slice/chan composites); the two must
// flip together, since a shape one renders and the other does not is a name that exists in only
// half the emission.
// foreignAnonAliasTarget returns the lift another package published for its alias of an anonymous struct or interface,
// `<ns>.lib_package.Tindex_constraintᴛ1` below the `go` root for modernc.org/sqlite/lib's `Tindex_constraint`
// (its GoTypeAlias record), when t is that alias. A `global using` RHS cannot name the importer's own
// `libꓸTindex_constraint` alias, and unaliasing reaches a bare struct this package never lifted, which rendered as
// Go text: `type cIndexConstraint = sqlite3.Tsqlite3_index_constraint` emitted
// `go.main_package/struct{FiColumn int32; Fop uint8}` (sqlite-cs S2). The publisher's lift is the type.
func foreignAnonAliasTarget(t types.Type, current *types.Package) (string, bool) {
	alias, ok := t.(*types.Alias)

	if !ok {
		return "", false
	}

	obj := alias.Obj()

	if obj == nil || obj.Pkg() == nil || obj.Pkg() == current {
		return "", false
	}

	switch target := types.Unalias(alias).(type) {
	case *types.Struct:
		if target.NumFields() == 0 {
			return "", false
		}
	case *types.Interface:
		if target.Empty() {
			return "", false
		}
	default:
		return "", false
	}

	key := getSanitizedIdentifier(obj.Pkg().Name()) + "." + getCoreSanitizedIdentifier(obj.Name())

	packageLock.Lock()
	target, exists := importedTypeAliases[key]
	ambiguous := ambiguousImportedTypeAliases.Contains(key)
	packageLock.Unlock()

	unrooted, rooted := strings.CutPrefix(target, RootNamespace+".")

	if !exists || ambiguous || !rooted {
		return "", false
	}

	// The RHS renderer roots every name it is given (renderCSFullTypeName's rootNested mode), so hand it the name
	// below the root, as every other arm does.
	return unrooted, true
}

// typeReachesAnonymousComposite reports whether t reaches a non-empty anonymous struct or interface through a pointer,
// slice, array, map or channel, a func type's parameters and results, or a type argument. A named type ends the walk
// otherwise: its own declaration carries whatever it reaches.
func typeReachesAnonymousComposite(t types.Type) bool {
	switch typ := types.Unalias(t).(type) {
	case *types.Struct:
		return typ.NumFields() > 0
	case *types.Interface:
		return typ.NumMethods() > 0 || typ.NumEmbeddeds() > 0
	case *types.Pointer:
		return typeReachesAnonymousComposite(typ.Elem())
	case *types.Slice:
		return typeReachesAnonymousComposite(typ.Elem())
	case *types.Array:
		return typeReachesAnonymousComposite(typ.Elem())
	case *types.Map:
		return typeReachesAnonymousComposite(typ.Key()) || typeReachesAnonymousComposite(typ.Elem())
	case *types.Chan:
		return typeReachesAnonymousComposite(typ.Elem())
	case *types.Signature:
		for _, tuple := range []*types.Tuple{typ.Params(), typ.Results()} {
			for i := range tuple.Len() {
				if typeReachesAnonymousComposite(tuple.At(i).Type()) {
					return true
				}
			}
		}
	case *types.Named:
		for i := range typ.TypeArgs().Len() {
			if typeReachesAnonymousComposite(typ.TypeArgs().At(i)) {
				return true
			}
		}
	}

	return false
}

// spellsVariadicFunc reports whether the Go text of t holds a func type with a variadic parameter, at any depth.
func spellsVariadicFunc(t types.Type) bool {
	return strings.Contains(t.String(), "...")
}

// typeReachesSlashedPath reports whether t is, or is composed of, a named type of another package whose import path has a
// slash. A type argument and a function's parameters and results count as parts.
func (v *Visitor) typeReachesSlashedPath(t types.Type) bool {
	switch typ := types.Unalias(t).(type) {
	case *types.Named:
		pkg := typ.Obj().Pkg()
		if pkg != nil && pkg != v.pkg && strings.Contains(pkg.Path(), "/") {
			return true
		}
		for i := range typ.TypeArgs().Len() {
			if v.typeReachesSlashedPath(typ.TypeArgs().At(i)) {
				return true
			}
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{typ.Params(), typ.Results()} {
			for i := range tuple.Len() {
				if v.typeReachesSlashedPath(tuple.At(i).Type()) {
					return true
				}
			}
		}
	case *types.Pointer:
		return v.typeReachesSlashedPath(typ.Elem())
	case *types.Slice:
		return v.typeReachesSlashedPath(typ.Elem())
	case *types.Array:
		return v.typeReachesSlashedPath(typ.Elem())
	case *types.Chan:
		return v.typeReachesSlashedPath(typ.Elem())
	case *types.Map:
		return v.typeReachesSlashedPath(typ.Key()) || v.typeReachesSlashedPath(typ.Elem())
	}

	return false
}

func (v *Visitor) getFullyQualifiedTypeName(t types.Type, isUnderlying bool) string {
	if t == nil {
		return ""
	}

	if target, ok := genericAliasTarget(t); ok {
		return v.getFullyQualifiedTypeName(target, isUnderlying)
	}

	// A `global using` RHS may not name another using alias — C# resolves it with the compilation
	// unit's using directives NOT in effect — so an alias reached while rendering one must be
	// replaced by what it RESOLVES to, at any depth. `type second = first` (with `type first =
	// []Header`) otherwise renders the alias's own name and resolves to nothing.
	if v.inUsingAliasTarget {
		if target, ok := foreignAnonAliasTarget(t, v.pkg); ok {
			return target
		}

		if unaliased := types.Unalias(t); unaliased != t {
			return v.getFullyQualifiedTypeName(unaliased, isUnderlying)
		}

		// A type defined over an interface (`type T any`, `type R io.Reader`) is a using alias as well, not a member of its
		// package's class: open policy agent's `type HashMap = TypedHashMap[T, T]` named `util_package.T` (CS0426). The
		// interface stands there, at any depth, as it does where such a type is the target itself (visitTypeSpec).
		if target := interfaceAliasTarget(t); target != t {
			return v.getFullyQualifiedTypeName(target, isUnderlying)
		} else if iface, ok := t.Underlying().(*types.Interface); ok && iface.Empty() && isNamedType(t) {
			return v.getFullyQualifiedTypeName(types.Universe.Lookup("any").Type(), isUnderlying)
		}

		// A map is rendered structurally here, its key and value each through this function, as the
		// array, slice and channel arms below render their element. The t.String() tail spells a
		// nested alias by its own name (x/tools' `type References = map[PackageName]map[Symbol]bool`
		// over `type PackageName = string` emitted `go.imports_package.PackageName`, a member the
		// package class does not have: CS0426 in the RHS and in every generator file that copies it),
		// and a foreign type by its bare package name (`go.fmt.Stringer`), dropping the map itself
		// when that package's path has a slash (`map[string]http.Header` emitted `go.http.Header`).
		if m, ok := t.(*types.Map); ok {
			return "map[" + v.getFullyQualifiedTypeName(m.Key(), isUnderlying) + "]" + v.getFullyQualifiedTypeName(m.Elem(), isUnderlying)
		}

		// A func type nested in a composite (`map[PackageName]func(PackageName) int`) takes the same
		// structural render, each parameter and result through this function: its t.String() tail spelled
		// the nested alias by its own name, CS0426 like the map's. A top-level func alias is built from its
		// signature by usingAliasDelegateType, which reads its elements through this function too.
		if sig, ok := t.(*types.Signature); ok {
			return signatureText(sig, func(element types.Type) string { return v.getFullyQualifiedTypeName(element, isUnderlying) })
		}
	}

	// An alias of a package this one does not import has no `global using`, and a shape witness can be the first to name
	// it: the interface takes an os.FileInfo, and the package that holds it by a type parameter imports only the
	// interface's. An unnamed struct or interface it stands for takes the lift of the alias's package.
	if v.inShapeWitnessDecl {
		if isUnpublishedForeignAlias(t, v.pkg) {
			return v.shapeWitnessAliasTarget(t, isUnderlying)
		}

		if lift := v.shapeWitnessLift(t); lift != "" {
			return lift
		}
	}

	// getAliasQualifiedTypeName's ambiguous-alias arm, kept in lockstep: an alias name two
	// same-named imports both publish, and an unexported one, has no `global using`, so render its target.
	if alias, ok := t.(*types.Alias); ok {
		if aliasObj := alias.Obj(); aliasObj != nil && aliasObj.Pkg() != nil && aliasObj.Pkg() != v.pkg && (importedTypeAliasIsAmbiguous(aliasObj) || isForeignUnexportedAlias(aliasObj, v.pkg)) {
			return v.getFullyQualifiedTypeName(types.Unalias(t), isUnderlying)
		}
	}

	// The SPELLED type, as in getAliasQualifiedTypeName: an alias of a pointer type keeps its name.
	if pointer, ok := t.(*types.Pointer); ok {
		return "*" + v.getFullyQualifiedTypeName(pointer.Elem(), isUnderlying)
	}

	// An ERASED pointer-core type parameter renders as its pointer type here too, keeping this
	// renderer in lockstep with getAliasQualifiedTypeName (the flip-together invariant: a `P` that no longer
	// exists in the emitted generic parameter list must never leak as a bare dangling name).
	if typeParam, ok := t.(*types.TypeParam); ok {
		if pointer, ok := v.typeParamErased(typeParam); ok {
			return "*" + v.getFullyQualifiedTypeName(pointer.Elem(), isUnderlying)
		}
	}

	if name, ok := v.liftedNameFor(t); ok {
		if v.inUsingAliasTarget {
			if target, imported := importedStructLiftTarget(name); imported {
				return target
			}
		}

		return v.usingAliasTypeQualifier(t) + name
	}

	// An array/slice type is rendered structurally — the `[N]`/`[]` marker plus the recursively
	// resolved element — rather than via t.String() below. t.String() yields a path-qualified string
	// (`[2]internal/runtime/atomic.Pointer[…]`) whose cross-package slash-strip would also strip the
	// leading `[N]` marker, dropping the array wrapper (`atomic.Pointer<…>` instead of
	// `array<atomic.Pointer<…>>`). Recursing on the element also resolves a lifted anonymous
	// struct/interface element (liftedTypeMap is keyed by the element) and a cross-package generic.
	switch composite := t.(type) {
	case *types.Array:
		return fmt.Sprintf("[%d]%s", composite.Len(), v.getFullyQualifiedTypeName(composite.Elem(), isUnderlying))
	case *types.Slice:
		return "[]" + v.getFullyQualifiedTypeName(composite.Elem(), isUnderlying)
	case *types.Chan:
		// Mirrors getAliasQualifiedTypeName's Chan arm (lifted channel elements; net dialParallel).
		elem := v.getFullyQualifiedTypeName(composite.Elem(), isUnderlying)

		switch composite.Dir() {
		case types.RecvOnly:
			return "<-chan " + elem
		case types.SendOnly:
			return "chan<- " + elem
		default:
			return "chan " + elem
		}
	case *types.Map:
		// Structural inside a `global using` target, like the arms above, so a map key or value takes the
		// per-depth qualifier and a lifted local's name: the t.String() fall-through spelled the key and value by
		// their Go names and the production class (`type MA = map[string]O` inside a Test func emitted
		// `go.map<go.@string, go.lat_package.O>` where O is `TestAlias_O` in the internal test class, CS0426).
		// Other contexts keep the fall-through. A map that nests a directional channel takes this arm too: the string
		// renderer keeps a channel's arrow out of the import-path sanitizer and out of the generic bracket count
		// (renderCSFullTypeNameAs), so `map[string][]chan<- T` and `map[string]Box[chan<- T]` render per depth.
		//
		// A map whose key or value reaches an anonymous struct or interface takes it too: the fall-through spells the
		// anonymous type as Go text, which is never C#, where the structural render reads its lift (`type S
		// []map[string]struct{ X int }` marked its element `map<@string, struct{X int}>` beside the lifted Sᴛ1).
		//
		// So does one whose key or value reaches a type of a package with a slash in its path: the fall-through keeps what
		// follows the last slash, and dropped the map with the rest of the path (grpc's `type intermediateBalancerConfig
		// []map[string]json.RawMessage` was marked `[]json.RawMessage`, and ranging it was CS1503).
		//
		// And one that spells a variadic func type, as in the arm below, or that a shape witness declares (inShapeWitnessDecl).
		if v.inUsingAliasTarget || v.inShapeWitnessDecl || typeReachesAnonymousComposite(composite) || v.typeReachesSlashedPath(composite) || spellsVariadicFunc(composite) {
			return fmt.Sprintf("map[%s]%s", v.getFullyQualifiedTypeName(composite.Key(), isUnderlying), v.getFullyQualifiedTypeName(composite.Elem(), isUnderlying))
		}
	case *types.Signature:
		// A func type with a variadic parameter, its own or a nested func type's: the fall-through takes two of the
		// three dots away, and hclog's `type ExcludeFuncs []func(level Level, msg string, args ...interface{}) bool`
		// marked its element `Func<Level, @string, .interface{}, bool>`, which does not parse.
		//
		// So is one that writes an anonymous struct or interface, whose Go text is never C#: `type Fns []func(struct{ F int })
		// int` marked its element `Func<struct{F int}, nint>`.
		//
		// And every func type a shape witness declares (inShapeWitnessDecl).
		if v.inShapeWitnessDecl || typeReachesAnonymousComposite(composite) || spellsVariadicFunc(composite) {
			return signatureText(composite, func(element types.Type) string { return v.getFullyQualifiedTypeName(element, isUnderlying) })
		}
	}

	if named, ok := t.(*types.Named); ok {
		if bridgeName, isBridge := v.whiteboxBridgeNamedType(named); isBridge {
			return bridgeName
		}
		if productionName, isProduction := v.whiteboxProductionNamedType(named); isProduction {
			return productionName
		}

		obj := named.Obj()
		pkg := obj.Pkg()

		// Handle builtin types with no package. Compare package IDENTITY, not NAME: two DIFFERENT
		// packages can share a Go package name (html/template and text/template are both `package
		// template`), and a name-only check (`pkg.Name() != packageName`) then treats the foreign type
		// as same-package — falling through to the t.String() path whose cross-package slash-strip drops
		// both the path segment and the `_package` class (html/template's `type FuncMap = template.FuncMap`
		// emitted a `global using FuncMap = go.template.FuncMap;`, CS0234, instead of
		// `go.text.template_package.FuncMap`). getAliasQualifiedTypeName and collectCrossPackagePaths already key on
		// identity (`pkg != v.pkg`); align this path with them.
		if pkg != nil && pkg != v.pkg {
			baseName := getSanitizedImport(packageClassPath(pkg.Path(), pkg.Name())+PackageSuffix) + "." + getSanitizedImport(obj.Name())

			// Append type arguments for an instantiated cross-package generic type (e.g.
			// atomic.Pointer[Config]). The qualified-name form above omits them, whereas the
			// local fall-through path keeps them via t.String(); without this, a boxed value
			// of such a type emits `new sync.atomic_package.Pointer()` (missing <Config>).
			//
			// Another package's shape-witness CARRIER takes the same two steps as the local arm below: its erased
			// positions drop, and its witnesses follow the declared arguments. Without them the alias client-go's
			// informers declare per resource, `type PodHandlerFuncs = cache.TypedResourceEventHandlerFuncs[*v1.Pod]`,
			// and the GoImplement record of a cast in the importer named the carrier without its witness (CS0305).
			if typeArgs := named.TypeArgs(); typeArgs != nil && typeArgs.Len() > 0 {
				args := make([]string, 0, typeArgs.Len())

				for i := 0; i < typeArgs.Len(); i++ {
					if shapeWitnessErasedPosition(named.Origin().Obj(), i) {
						continue
					}

					if proxyName, ok := v.qualifiedConstraintProxyArg(named, i); ok {
						args = append(args, proxyName)
					} else {
						args = append(args, v.getFullyQualifiedTypeName(typeArgs.At(i), isUnderlying))
					}
				}

				args = append(args, v.shapeWitnessInstanceArgs(named.Origin().Obj(), typeArgs, shapeWitnessGoQualified)...)

				return baseName + "[" + strings.Join(args, ", ") + "]"
			}

			return baseName
		}

		// Empty everywhere except inside a `global using` alias RHS, where a same-package name has
		// to carry the package-class qualifier (see usingAliasTypeQualifier).
		qualifier := v.usingAliasTypeQualifier(t)

		// PARKED (docs/phase4/DESIGN-w3a-wrapper-scaffolding.md's own arc, COORD ruling 2026-08-30):
		// obj.Name() below is getSanitizedIdentifier'd, not raw — this is the SAME-VARIANT named-
		// type fall-through (the whitebox bridge/production arms above already handle cross-
		// variant references), reached whenever a `-tests` internal-bridge file references a TYPE
		// another file in the SAME variant declares — runtime's mgcscavenge_test.go/
		// mpallocbits_test.go naming export_test.go's `PallocBits`. The declaration side
		// (visitTypeSpec.go) already Δ-renames a colliding type name via this exact same helper;
		// this arm named the raw Go identifier instead, so a same-variant cross-file reference to a
		// collision-renamed type named the ORIGINAL (undeclared) name — CS0426. Real fix, but does
		// NOT resolve the target case alone (that reference routes through getAliasQualifiedTypeName,
		// not this function — see its own PARKED note), and its measured blast radius (two seeded
		// -stdlib reconverts diffed against each other) is real: ~25 files across go/types, reflect,
		// hash/maphash, net/http and others, unverified for correctness. Not built on, not banked as
		// a fix for this arc — parked here for the rebank wave that re-baselines those 25 anyway.
		if typeArgs := named.TypeArgs(); typeArgs != nil && typeArgs.Len() > 0 {
			args := make([]string, 0, typeArgs.Len())

			for i := 0; i < typeArgs.Len(); i++ {
				if shapeWitnessErasedPosition(named.Origin().Obj(), i) {
					continue
				}

				if proxyName, ok := v.qualifiedConstraintProxyArg(named, i); ok {
					args = append(args, proxyName)
				} else {
					args = append(args, v.getFullyQualifiedTypeName(typeArgs.At(i), isUnderlying))
				}
			}

			// A shape-witness CARRIER names its witnesses here too (shapeWitness.go), spelled as this function qualifies.
			args = append(args, v.shapeWitnessInstanceArgs(named.Origin().Obj(), typeArgs, shapeWitnessGoQualified)...)

			args = append(v.localGenericOuterParams(named), args...)

			return qualifier + v.genericDeclarationName(named) + "[" + strings.Join(args, ", ") + "]"
		}

		if qualifier != "" {
			// A C type's qualifier is its pseudo-package class (usingAliasTypeQualifier), and its name the bare member.
			if member, isCgo := cgoPseudoPackageNames[obj.Name()]; isCgo {
				return qualifier + member
			}

			return qualifier + getSanitizedIdentifier(obj.Name())
		}
	}

	// Cross-file/forward reference to a lifted anonymous struct/interface: shared-registry
	// name or a deferred marker, never raw Go type text (see the getAliasQualifiedTypeName twin).
	if !isUnderlying {
		if name := v.deferredDynamicTypeName(t); name != "" {
			// A marker an import's identical lift can answer now: another package's type, so this package's
			// qualifier never prefixes it (sqlite-cs W2, forwardImportedStructLift).
			if strings.HasPrefix(name, dynamicTypeMarkerPrefix) {
				if imported := v.forwardImportedStructLift(t); imported != "" {
					if v.inUsingAliasTarget {
						if target, ok := importedStructLiftTarget(imported); ok {
							return target
						}
					}

					return imported
				}
			}

			qualifier := v.usingAliasTypeQualifier(t)

			// A deferred MARKER is replaced by the lift's name only after the file-visit barrier, so the
			// `<pkg>_package/` qualifier's slash, which the rendering below turns into a dot for a name, is
			// never rewritten in front of a marker: a `global using` declared in an EARLIER file than the
			// anonymous struct it names emitted `go.main_package/TAggInfoᴛ1` (sqlite-cs S15). Give a marker
			// the dotted qualifier the slash would have become.
			if qualifier != "" && strings.HasPrefix(name, dynamicTypeMarkerPrefix) {
				qualifier = strings.TrimSuffix(qualifier, "/") + "."
			}

			return qualifier + name
		}
	}

	if name, ok := predeclaredNamedType(t, v.pkg); ok {
		return name
	}

	typeName := strings.ReplaceAll(t.String(), "..", "")

	// Remove the current package's path prefix from the type name (ReplaceAll so a composite
	// type naming two current-package types doesn't keep a self-qualified one — see getAliasQualifiedTypeName).
	//
	// A `global using` alias RHS SUBSTITUTES the package class for that path rather than dropping
	// it, because the alias resolves where a bare same-package name resolves to nothing. This tail
	// is where the shapes the structural arms above do not decompose land — a map's key/value, a
	// func type's parameters and results — so `type m = map[string]Header` needs it to reach
	// `go.map<go.@string, go.main_package.Header>` (see usingAliasTypeQualifier).
	packagePathReplacement := ""

	if qualifier := v.usingAliasTypeQualifier(t); qualifier != "" {
		packagePathReplacement = strings.TrimSuffix(qualifier, "/") + "."
	}

	typeName = replacePackagePathQualifier(typeName, v.pkg.Path(), packagePathReplacement)

	// Another package's alias carries its import PATH; reduce it to the package NAME before the strip below, which
	// would keep the path's last segment (`lib.Tdb` for modernc.org/sqlite/lib's `package sqlite3`, sqlite-cs S19;
	// see the getAliasQualifiedTypeName twin). Where the two agree the result is what the strip produced.
	if alias, ok := t.(*types.Alias); ok {
		if pkg := alias.Obj().Pkg(); pkg != nil && pkg != v.pkg && strings.HasPrefix(typeName, pkg.Path()+".") {
			typeName = pkg.Name() + "." + typeName[len(pkg.Path())+1:]
		}
	}

	// Skip the cross-package last-segment strip for composite/func type strings whose slashes are
	// internal (e.g. `func(go2cs/x/sub.Record)`); they are converted structurally downstream.
	if !strings.HasPrefix(typeName, "func") && !strings.Contains(typeName, "(") {
		slashIndex := strings.LastIndex(typeName, "/")

		if slashIndex != -1 {
			typeName = typeName[slashIndex+1:]
		}
	}

	return typeName
}

// keepingChanArrows applies sanitize, an identifier or import-path sanitizer that maps `-` to `_`, to text that may
// still carry a channel arrow `<-` (`chan<- `, `<-chan `, or the `/*<-*/` comment of a rendered channel), holding
// each arrow out of it. `<-` cannot occur in an identifier or an import path, so nothing else is held.
func keepingChanArrows(text string, sanitize func(string) string) string {
	const arrowMask = "<\x00"

	if !strings.Contains(text, "<-") {
		return sanitize(text)
	}

	return strings.ReplaceAll(sanitize(strings.ReplaceAll(text, "<-", arrowMask)), arrowMask, "<-")
}

// usingAliasTypeQualifier returns the `<ns>.<pkg>_package/` prefix a SAME-PACKAGE type name needs
// while a `global using` alias RHS is being rendered, and "" in every other context.
//
// A using alias resolves at COMPILATION scope — outside `namespace go` and outside the emitted
// `<pkg>_package` class — so a same-package type is `go.<pkg>_package.T` there, never a bare `T`.
// It applies at EVERY depth: to the alias target itself (which is why visitTypeSpec no longer
// computes a prefix of its own) and to every type the target nests — a slice element, a map
// key/value, a channel element, a generic argument (`global using hdrs = go.slice<Header>;` was
// CS0246 on `Header`). A cross-package name is excluded because it already qualifies itself.
//
// The `/` terminator is not decoration: convertToCSFullTypeName treats what precedes it as an
// import PATH, which is what carries `<pkg>_package/T` through to `go.<pkg>_package.T`.
func (v *Visitor) usingAliasTypeQualifier(t types.Type) string {
	if !v.inUsingAliasTarget {
		return ""
	}

	if named, ok := t.(*types.Named); ok {
		obj := named.Obj()

		if obj == nil || obj.Pkg() == nil || obj.Pkg() != v.pkg {
			return ""
		} else if _, isCgo := cgoPseudoPackageNames[obj.Name()]; isCgo {
			return cgoPseudoPackageQualifier()
		}

		// A type declared in a _test.go file lives in the test variant's class, not the production one
		// (spf13/cast's TestAlias: `global using TestAlias_A = …cast_package.TestAlias_O` was CS0426).
		return samePackageTypeQualifierIn(v.packageScopeClassName(obj))
	}

	return samePackageTypeQualifier()
}

// collectCrossPackagePaths gathers the import paths of every cross-package named type referenced
// (recursively) by t — through pointers, arrays/slices, maps, channels and generic type arguments.
// Used by getScopeCheckedTypeName to decide whether the file-local package aliases for those packages
// are all in scope.
func (v *Visitor) collectCrossPackagePaths(t types.Type, paths hashset.HashSet[string]) {
	switch tt := t.(type) {
	case *types.Pointer:
		v.collectCrossPackagePaths(tt.Elem(), paths)
	case *types.Array:
		v.collectCrossPackagePaths(tt.Elem(), paths)
	case *types.Slice:
		v.collectCrossPackagePaths(tt.Elem(), paths)
	case *types.Chan:
		v.collectCrossPackagePaths(tt.Elem(), paths)
	case *types.Map:
		v.collectCrossPackagePaths(tt.Key(), paths)
		v.collectCrossPackagePaths(tt.Elem(), paths)
	case *types.Named:
		if pkg := tt.Obj().Pkg(); pkg != nil && pkg != v.pkg {
			paths.Add(pkg.Path())
		}

		if typeArgs := tt.TypeArgs(); typeArgs != nil {
			for i := 0; i < typeArgs.Len(); i++ {
				v.collectCrossPackagePaths(typeArgs.At(i), paths)
			}
		}
	}
}

// getScopeCheckedTypeName resolves a type name for emission into the CURRENT source file's body,
// preferring the readable file-local package alias (`atomic.Int32`, via getAliasQualifiedTypeName)
// over the fully-qualified form (`sync.atomic_package.Int32`, via getFullyQualifiedTypeName) — but
// ONLY when every cross-package type it references is imported in this file, so the alias is
// guaranteed in scope. That check is the "scope-checked" in the name, and it is what separates this
// renderer from its two siblings: it is the one that guarantees its output resolves where it lands.
//
// When a referenced package is not imported here (e.g. a file indexing an atomic-typed array field
// without ever naming the element type → no `using atomic`), it falls back to the fully-qualified
// form, which resolves inside `namespace go;` without an alias. This keeps the converted C#
// visually close to the Go source while staying compilable. NOT for GoType attribute strings or
// other generator-consumed strings, which live in alias-less generated files and must always use
// getFullyQualifiedTypeName.
//
// Unlike its two siblings this takes no isUnderlying flag. Every caller wants the type AS DECLARED
// — the name a reader of the Go source would recognize; asking for a named type's underlying
// representation here would defeat the whole point of the function.
func (v *Visitor) getScopeCheckedTypeName(t types.Type) string {
	// A foreign renamed type resolves to the recorded imported-type alias (see
	// foreignAliasedTypeName). Doing it at this layer and not in getAliasQualifiedTypeName leaves
	// promoted-member naming, which reads the Go-shaped name, untouched.
	if aliased, ok := v.foreignAliasedTypeName(t); ok {
		return aliased
	}

	paths := hashset.HashSet[string]{}
	v.collectCrossPackagePaths(t, paths)

	for _, path := range paths.Keys() {
		if !v.importQueue.Contains(path) {
			return v.getFullyQualifiedTypeName(t, false)
		}
	}

	return v.getAliasQualifiedTypeName(t, false)
}

// scopeCheckedCSTypeName is getScopeCheckedTypeName as C# text, with each fully-qualified name rooted where a
// using alias of this file captures its leading segment (qualifyPackageReferences).
func (v *Visitor) scopeCheckedCSTypeName(t types.Type) string {
	return v.qualifyPackageReferences(convertToCSTypeName(v.getScopeCheckedTypeName(t)))
}

// markImportedTypeAliasUsed records that an emitted reference resolved through an imported type
// alias, which is what qualifies its `global using` for emission (see usedImportedTypeAliases).
func markImportedTypeAliasUsed(alias string) {
	packageLock.Lock()
	defer packageLock.Unlock()

	usedImportedTypeAliases.Add(alias)
}

func getAliasedTypeName(typeName string) string {
	packageLock.Lock()

	// An expression writes a package qualifier that is one of csReservedTypeNames with '@' (convIdent), `record.A{…}` as
	// `@record.A`. The alias of another package's `type A = …` is recorded and declared under the bare name, `recordꓸA`,
	// as a type position reads it.
	if bare, escaped := strings.CutPrefix(typeName, "@"); escaped {
		if qualifier, _, _ := strings.Cut(bare, "."); csReservedTypeNames.Contains(qualifier) {
			if _, published := importedTypeAliases[bare]; published && !constImportedTypeAliases.Contains(bare) {
				typeName = bare
			}
		}
	} else if qualifier, member, found := strings.Cut(typeName, "."); found {
		// The other way round, a package named by a C# keyword (netinet/in) is recorded and declared under the escaped
		// name, `@inꓸA`, and a type position reads it from the Go type, `in.A` (CS0426).
		if escaped := getSanitizedIdentifier(qualifier); escaped == "@"+qualifier {
			if _, published := importedTypeAliases[escaped+"."+member]; published {
				typeName = escaped + "." + member
			}
		}
	}

	alias, exists := importedTypeAliases[typeName]
	isConst := constImportedTypeAliases.Contains(typeName)
	isQualified := qualifiedImportedTypeAliases.Contains(typeName)
	isAmbiguous := ambiguousImportedTypeAliases.Contains(typeName)
	packageLock.Unlock()

	// Two same-named packages publish this key, and a short name alone cannot say which one is
	// meant. A reference that knows its package resolved it before reaching here
	// (ambiguousImportedTypeAliasTarget); this one is left unresolved rather than bound to
	// whichever package loaded last.
	if isAmbiguous {
		return typeName
	}

	if exists {
		// A key whose `global using` NAME the seeded production metadata already binds to a
		// different target declares no alias of its own, so the reference renders through the
		// FULLY-QUALIFIED target the map holds — which resolves with no declaration at all, leaving
		// production's binding of that name untouched. See qualifiedImportedTypeAliases; the writer
		// skips exactly the same keys.
		if isQualified {
			return globalQualifyRooted(alias)
		}

		if isConst {
			parts := strings.Split(typeName, ".")

			if len(parts) == 1 {
				return alias
			}

			qualifier := strings.Join(parts[:len(parts)-1], ".")

			// A CONST entry keeps the member qualified through the package, so the qualifier must
			// be the file-local using ALIAS — which is Δ-renamed when a same-named child namespace
			// is visible (importAliasOperations.go). The raw package name was carried through
			// unchanged, so a Δ-shadowed import emitted the collision-renamed member against the
			// UNRENAMED qualifier: `time.ΔNanosecond` where the file declares
			// `using Δtime = time_package;` and bare `time` binds the go.time CHILD namespace
			// (CS0234 ×44 in time's own external test files, whose blank import of time/tzdata is
			// what puts that namespace in the assembly). Single-segment only — an already
			// `_package`- or `global::`-qualified spelling is not an import alias and is left alone.
			if len(parts) == 2 {
				qualifier = importQualifier(qualifier)
			}

			return fmt.Sprintf("%s.%s", qualifier, alias)
		}

		// This reference resolves through the alias, so the entry has earned its `global using`
		// declaration in this package's package_info.cs (see usedImportedTypeAliases).
		markImportedTypeAliasUsed(typeName)

		return strings.ReplaceAll(typeName, ".", TypeAliasDot)
	}

	// The file-local using for this qualifier may be COLLISION-RENAMED (`using Δio =
	// io_package;` — `io` collides with the go.io CHILD NAMESPACE once io/fs is in the
	// reference closure): rewrite the qualifier so the type reference binds the renamed
	// alias (mime's `CharsetReader Func<@string, io.Reader, …>` field, CS0234 ×6).
	//
	// Only a name written `<alias>.<Member>` starts with an alias. A member written through its
	// package class (`math.bits_package.Len64`, the spelling a holder uses where one of its methods
	// carries the import's name) starts with a NAMESPACE, which no using renames: there `math` is
	// go.math, and `Δmath` would be the alias of package math's class.
	if qualifier, rest, found := strings.Cut(typeName, "."); found && !strings.Contains(strings.SplitN(rest, "<", 2)[0], ".") {
		if renamed, ok := packageImportAliasRenames[qualifier]; ok {
			// No recursion: a foreign type WITH its own rename already hit the alias map
			// above under the raw key; this qualifier rewrite is the final form.
			return renamed + "." + rest
		}
	}

	// A `_package`-QUALIFIED member (a same-package method/func name shadows the import's
	// using alias, so convIdent qualifies the package ident through its static class — the
	// compress/flate CS0119 fallback) must still consult the alias map by the PLAIN package
	// name: time Δ-renames const `Second` (const-vs-method collision with `Time.Second()`),
	// so the composed `time_package.Second` missed the `time.Second` entry and bound the
	// `Second(this Time)` extension method group instead (CS0019 ×2, crypto/tls's
	// `Config.time` method). On a CONST hit, keep the `_package` qualifier — only the
	// member is Δ-renamed inside the package class. Gated to consts: the const entries
	// exist only for collision-renamed members, while the TYPE entries cover every exported
	// type, whose raw `_package`-qualified renders already bind correctly.
	if lastDot := strings.LastIndex(typeName, "."); lastDot > 0 {
		qualifier, member := typeName[:lastDot], typeName[lastDot+1:]
		pkgSegment := qualifier[strings.LastIndex(qualifier, ".")+1:]

		if rootPackageName, isPkgQualified := strings.CutSuffix(pkgSegment, PackageSuffix); isPkgQualified {
			plainKey := rootPackageName + "." + member

			packageLock.Lock()
			alias, exists := importedTypeAliases[plainKey]
			isConst := constImportedTypeAliases.Contains(plainKey)
			packageLock.Unlock()

			if exists && isConst {
				return qualifier + "." + alias
			}
		}
	}

	// A Δ-renamed IMPORT qualifier (gif's `color` import arrives shadow-renamed `Δcolor`)
	// must consult the alias map by the RAW package name — the global-using alias
	// (`colorꓸRGBA = go.image.color_package.ΔRGBA`) resolves namespace-wide regardless of
	// the file-local rename; the composed `Δcolor.RGBA` missed the map and kept the RAW
	// foreign type name, which is Δ-renamed in image/color (CS0426 ×4, image/gif). A type
	// the map does NOT rename (Δcolor.Palette) keeps the renamed-import qualifier.
	if strings.Contains(typeName, ".") {
		parts := strings.SplitN(typeName, ".", 2)

		if raw, wasShadow := strings.CutPrefix(parts[0], ShadowVarMarker); wasShadow {
			if resolved := getAliasedTypeName(raw + "." + parts[1]); resolved != raw+"."+parts[1] {
				return resolved
			}
		}
	}

	return foreignRenamedTypeName(typeName)
}

// foreignRenamedTypeName gives typeName, `lib.not<nint>`, the name the declaring package writes where that package renames the
// type for C# and publishes no alias of it: an UNEXPORTED type named by a contextual keyword (csReservedTypeNames) or a word the
// emitter writes itself (emitterSpelledTypeNames), which another package reaches through an exported alias (`type Not[T any] =
// not[T]`) or a result, `lib.Δnot<nint>`. An exported type is never so named.
func foreignRenamedTypeName(typeName string) string {
	head := typeName

	if start := genericArgumentListStart(typeName); start >= 0 {
		head = typeName[:start]
	}

	dot := strings.LastIndex(head, ".")

	if dot < 0 || head[:dot] == RootNamespace {
		return typeName
	}

	// A name that came through its package's import path has the '@' of a namespace element by now (`lib_package.@not`).
	member := strings.TrimPrefix(head[dot+1:], "@")

	if !csReservedTypeNames.Contains(member) && !emitterSpelledTypeNames[member] {
		return typeName
	}

	return typeName[:dot+1] + ShadowVarMarker + strings.TrimPrefix(typeName[dot+1:], "@")
}

// explicitAliasRenamedTypeMember returns the C# member name a published TYPE alias entry gives the
// foreign type behind key (`time.Location` -> `ΔLocation`) when that name differs from the Go name, and
// only when the entry came from pkg (see aliasSourceMatchesPackage). A const entry, an unpublished key
// or an unrenamed member answers false.
func explicitAliasRenamedTypeMember(key, goName string, pkg *types.Package) (string, bool) {
	packageLock.Lock()
	target, published := importedTypeAliases[key]
	isConst := constImportedTypeAliases.Contains(key)
	packageLock.Unlock()

	if !published || isConst || !aliasSourceMatchesPackage(key, pkg) {
		return "", false
	}

	member := target[strings.LastIndex(target, ".")+1:]

	if member == getCoreSanitizedIdentifier(goName) || member == getSanitizedIdentifier(goName) {
		return "", false
	}

	return member, true
}

// explicitAliasTargetIsNoMember reports whether the published TYPE alias entry behind key, from pkg, targets a type
// that is not a member of the declaring package's class: a C# built-in (`object` from `type Token any`) or a rooted
// BCL type, which the import loader keeps unqualified (loadImportedTypeAliases), or a CLOSED generic instantiation
// (`TypedLimiter<object>` from client-go workqueue's `type RateLimiter TypedRateLimiter[any]`), whose last dotted
// segment is a type expression and not a member name: `lib.RateLimiter` rendered `lib.TypedRateLimiter<@object>`
// (CS0246).
func explicitAliasTargetIsNoMember(key string, pkg *types.Package) bool {
	packageLock.Lock()
	target, published := importedTypeAliases[key]
	isConst := constImportedTypeAliases.Contains(key)
	packageLock.Unlock()

	if !published || isConst || !aliasSourceMatchesPackage(key, pkg) {
		return false
	}

	return isCSharpBuiltinTypeName(target) || isRootedAliasTarget(target) || strings.Contains(target, "<")
}

// isRootedAliasTarget reports whether the target of a published alias is written from a root, so that no package qualifies it:
// a framework type (`System.Func<nint>`), or any name in full, as a package that declares a type System writes that one
// (`global::System.Func<nint>`, systemNamespace).
func isRootedAliasTarget(target string) bool {
	return strings.HasPrefix(target, systemNamespaceName+".") || strings.HasPrefix(target, rootEscapePrefix)
}

// getRefParameterTypeName renders t as the C#-shaped spelling a `ref` parameter position needs.
// A Go pointer parameter that the converter passes by reference is `ref T`, not the `ж<T>` box the
// ordinary C# rendering would produce — the box is the heap-allocated form, while a `ref` param is
// the caller's own storage.
func (v *Visitor) getRefParameterTypeName(t types.Type) string {
	// A receiver written through an alias of the pointer type (`type NodePtr = *Node`,
	// `func (p NodePtr) M()`) has no alias spelling by reference: `ref` names the element, so the
	// pointer is read through the alias (`this ref Node p`).
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer
	}

	typeName := v.getAliasQualifiedTypeName(t, false)

	if strings.HasPrefix(typeName, "*") {
		return fmt.Sprintf("ref %s", convertToCSTypeName(typeName[1:]))
	}

	return convertToCSTypeName(typeName)
}

// dotImportCollisionQualifier is the qualifier for a type of a package THIS FILE dot-imports when
// another import of the file binds the same package name to a DIFFERENT target. A dot-imported
// package has no alias of its own, so its types render through importQualifier(pkg.Name()), and that
// name then resolves to the OTHER import: crypto/mlkem's external test dot-imports crypto/mlkem and
// imports crypto/internal/fips140/mlkem, so `*DecapsulationKey768` rendered `ж<Δmlkem.…>`, fips140's
// type (CS1503 ×12). The dot-import's own `using static` target names the right class; it is rooted
// with global:: so no enclosing namespace can occlude it. A package imported both dot and named
// (path's `. "path"` beside `"path"`) binds the name to the same target and keeps the short form.
func (v *Visitor) dotImportCollisionQualifier(pkg *types.Package) (string, bool) {
	target, dotImported := v.dotImportTargets[pkg.Path()]

	if !dotImported {
		return "", false
	}

	bound, taken := v.importAliasTargets[getSanitizedImport(importQualifier(pkg.Name()))]

	if taken && bound == target {
		return "", false
	}

	// With no import that binds the name, the short form takes the using visitFile supplies for it, ahead of a
	// package of that name this file only reaches (transitiveImportCollisionQualifier).
	if !taken && v.claimSuppliedAlias(pkg.Name(), target) {
		return "", false
	}

	return globalQualifyForcingTarget(target), true
}

// transitiveImportCollisionQualifier is the qualifier for a type of a package THIS FILE does not import at all --
// a type it reaches only through another package's declaration -- when an import of the file binds that package's
// NAME to a DIFFERENT target. With no import there is no alias of its own, so the type renders through
// importQualifier(pkg.Name()), and that name resolves to the import: a fork named like the standard package it builds
// on (k8s.io/apimachinery's third_party/forked/golang/reflect is `package reflect`) declares `type Equalities
// map[reflect.Type]reflect.Value` over the standard reflect, and an importer's `reflect.Equalities{}` spelled the map
// `map<reflect.Type, reflect.Value>` against `using reflect = <fork>;` (CS0426). The package's namespace names the right
// class; it is rooted with global:: as the dot-import arm roots its target. A file that imports the package, under any
// name, never reaches here, and a name no import binds keeps the short form the supplied using answers.
func (v *Visitor) transitiveImportCollisionQualifier(pkg *types.Package) (string, bool) {
	if v.canonicalAliasImported.Contains(pkg.Path()) || v.canonicalAliasImported.Contains(resolveGorootVendoredPath(pkg.Path())) {
		return "", false
	}

	if _, imported := v.importPathAliases[pkg.Path()]; imported {
		return "", false
	}

	if _, dotImported := v.dotImportTargets[pkg.Path()]; dotImported {
		return "", false
	}

	target := rootQualifyIfAmbiguous(convertImportPathToNamespace(pkg.Path(), PackageSuffix))
	bound, taken := v.importAliasTargets[getSanitizedImport(importQualifier(pkg.Name()))]

	if taken && bound == target {
		return "", false
	}

	// A DOT import binds no name, so it leaves the name unbound here, yet the package it brings in shares the name:
	// the using that would answer the short form is one name for two reached packages, and visitFile supplies neither.
	if !taken && !v.dotImportsOtherPackageNamed(pkg) && v.claimSuppliedAlias(pkg.Name(), target) {
		return "", false
	}

	return globalQualifyForcingTarget(target), true
}

// claimSuppliedAlias reports whether target holds the using visitFile supplies for name, a package name no import of
// this file binds. The first package the file names a type of takes it, and a second one of the same name is spelled
// through its namespace, since one using cannot name both: grpc's stats/opentelemetry e2e_test.go imports neither
// google.golang.org/grpc/stats nor .../experimental/stats and names types of both (CS0234, `stats.MetricsRecorder`).
func (v *Visitor) claimSuppliedAlias(name string, target string) bool {
	alias := emittedImportQualifier(name)
	holder, claimed := v.suppliedAliasTargets[alias]

	if !claimed {
		if v.suppliedAliasTargets == nil {
			v.suppliedAliasTargets = map[string]string{}
		}

		v.suppliedAliasTargets[alias] = target

		return true
	}

	return holder == target
}

// dotImportsOtherPackageNamed reports whether this file dot-imports a package other than pkg that has pkg's name.
func (v *Visitor) dotImportsOtherPackageNamed(pkg *types.Package) bool {
	for _, imported := range v.pkg.Imports() {
		if imported.Path() == pkg.Path() || imported.Name() != pkg.Name() {
			continue
		}

		if _, dotImported := v.dotImportTargets[imported.Path()]; dotImported {
			return true
		}

		if _, dotImported := v.dotImportTargets[resolveGorootVendoredPath(imported.Path())]; dotImported {
			return true
		}
	}

	return false
}

// wrapperValueMember names the underlying-value property of the named non-struct wrapper t (slice, map, chan,
// array, numeric): `Value`, or NamedWrapperValue when the wrapper's own type is named Value, since a C# member may
// not share its type's name (CS0542; `type Value []byte`, go-json-experiment/json's jsontext.Value). A local
// Value type the converter collision-renames (`ΔValue`, nameCollisions) keeps the plain `Value`, exactly as
// go2cs-gen's Common.WrapperValueMember decides from the declared C# name; keep the two in sync. It reads no
// state that registers anything, so every other type's emission is unchanged by construction.
func (v *Visitor) wrapperValueMember(t types.Type) string {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok || named.Obj().Name() != "Value" {
		return "Value"
	}

	if named.Obj().Pkg() == v.pkg && nameCollisions["Value"] {
		return "Value"
	}

	return NamedWrapperValue
}

// pointerWrapperMember names a box member the emitter spells on a pointer operand of type t -- Value, ValueSlot, of or
// at -- as t declares it. A named POINTER type is go2cs-gen's wrapper struct rather than the box, and when the type's own
// name is that member, the wrapper declares it as NamedWrapperValue (Value) or Δ + the member (the rest), since a C#
// member may not share its type's name (CS0542; behavioral NamedChanMapNumericShadow). go2cs-gen's
// Common.PointerWrapperMember decides the same from the declared C# name, so a type whose name is reserved (ValueSlot,
// declared ΔValueSlot) leaves the member its name, and the collision-renamed carve-out matches
// wrapperValueMember's; keep the two in sync. Every other operand -- a ж<T> box, a named pointer named otherwise --
// keeps the member's own name, so their emission is unchanged by construction.
func (v *Visitor) pointerWrapperMember(t types.Type, member string) string {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok || named.Obj().Name() != member {
		return member
	}

	if _, isPointer := named.Underlying().(*types.Pointer); !isPointer {
		return member
	}

	if reserved.Contains(member) || named.Obj().Pkg() == v.pkg && nameCollisions[member] {
		return member
	}

	if member == "Value" {
		return NamedWrapperValue
	}

	return ShadowVarMarker + member
}

// getCSharpTypeName renders t C#-shaped rather than Go-shaped: the alias-qualified Go name mapped
// through convertToCSTypeName, so `[]byte` arrives as `slice<byte>` and `*T` as `ж<T>`. Reach for
// it wherever the string lands in a C# TYPE position — a declaration, an element type, a generic
// argument — and for its siblings above wherever the string is Go-shaped text or tool-read metadata.
//
// Func types do NOT take the string path; they are built structurally from the signature, for the
// reasons the two guards below give.
func (v *Visitor) getCSharpTypeName(t types.Type) string {
	// Render a func type structurally as an Action/Func delegate. The string-based path mangles
	// func types whose parameter/result types carry slash-bearing package paths (the slash-strip in
	// getAliasQualifiedTypeName chops `func(*math/rand.Rand)` to `*math/rand.Rand)`), and emits Go field order for
	// a named multi-result tuple. iifeDelegateType builds it from the signature using getCSharpTypeName
	// per element (correct qualification; nameless tuple results). Simple func types render
	// identically to the old path, so this is zero-churn for them.
	// An ANONYMOUS func type (t itself is the signature) is expanded here; a NAMED func type WITH
	// methods (or generic / self-referential) keeps its distinct delegate name via the normal path.
	if sig, ok := t.(*types.Signature); ok {
		return v.iifeDelegateType(sig)
	}

	if aliased, ok := v.foreignAliasedTypeName(t); ok {
		return aliased
	}

	return convertToCSTypeName(v.getAliasQualifiedTypeName(t, false))
}

// isForeignAliasOfNamed reports whether t is an alias declared in ANOTHER package whose target is a defined type
// (modernc.org/libc's `stdio.FILE`, `type FILE = X_iobuf`, sqlite-cs S12). Such an alias is a name for a
// defined type, spelled through the importer's alias table, so the paths that keep a defined type's spelling and
// lift every other struct by expression must not treat it as anonymous: lifted, it was written by its raw Go name
// (`.at<stdio.FILE>`, CS0426). A same-package alias resolves through its own `global using` and keeps its form.
func (v *Visitor) isForeignAliasOfNamed(t types.Type) bool {
	alias, ok := t.(*types.Alias)

	if !ok || alias.Obj().Pkg() == nil || alias.Obj().Pkg() == v.pkg {
		return false
	}

	_, isNamed := types.Unalias(alias).(*types.Named)

	return isNamed
}

// isPublishedForeignAnonStructAlias reports whether t is another package's alias of a non-empty ANONYMOUS struct
// whose lift that package published (foreignAnonAliasTarget): libc's real `stdio.FILE` is `type FILE =
// X_iobuf` with `type X_iobuf = struct{...}` (ccgo), so isForeignAliasOfNamed's defined-type test misses it
// (sqlite-cs W5a). Its declarations already spell it `stdioꓸFILE`; an unpublished one keeps its path.
func (v *Visitor) isPublishedForeignAnonStructAlias(t types.Type) bool {
	if _, isStruct := types.Unalias(t).(*types.Struct); !isStruct {
		return false
	}

	_, ok := foreignAnonAliasTarget(t, v.pkg)

	return ok
}

// foreignAliasedTypeName resolves a cross-package type that is RENAMED (or Go-aliased) inside
// its own package — syscall declares `ΔHandle` for its type-vs-method-colliding `Handle` — to
// the recorded imported-type alias (`syscallꓸHandle` = `go.syscall_package.ΔHandle`): the raw
// qualified render (`Δsyscall.Handle`) names a type that does not exist (CS0426 ×21,
// internal/poll's signatures, fields, conversion targets, and local declarations). This lives
// at the C#-NAME layers ONLY (getCSharpTypeName / getScopeCheckedTypeName / conversion targets), never
// in getAliasQualifiedTypeName: the Go-shaped name also feeds promoted-embed MEMBER naming, where the alias
// substitution renamed and rescoped the generated accessors (reflect CS8799 ×3 regression on
// the first cut). A type without a registered alias, and every generic instantiation, keeps
// the plain render (no churn).
func (v *Visitor) foreignAliasedTypeName(t types.Type) (string, bool) {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok || (named.TypeArgs() != nil && named.TypeArgs().Len() > 0) {
		return "", false
	}

	pkg := named.Obj().Pkg()

	if pkg == nil || pkg == v.pkg {
		return "", false
	}

	plainKey := fmt.Sprintf("%s.%s", getSanitizedIdentifier(pkg.Name()), getCoreSanitizedIdentifier(named.Obj().Name()))

	if target, ok := ambiguousImportedTypeAliasTarget(plainKey, pkg); ok {
		return globalQualifyRooted(target), true
	}

	packageLock.Lock()
	_, aliasExists := importedTypeAliases[plainKey]
	packageLock.Unlock()

	if !aliasExists {
		return "", false
	}

	return getAliasedTypeName(plainKey), true
}

// stateFuncLocalType returns the named func type that a `:=` local declared from a bare function or method reference
// takes in C#, or nil where the local keeps the unnamed type Go gives it. The classic state machine, `state :=
// lexText` and then `state = state(l)` with `type stateFn func(*lexer) stateFn`, reassigns the local values of the
// named type, and C# converts one delegate type to another only through a new delegate. A local that is only called,
// assigned and compared with nil cannot show which of the two types it has, so it is declared `stateFn state` and the
// loop reads as Go's does. Any other use, `any(state)` above all, can show it, and that local takes Go's type.
func (v *Visitor) stateFuncLocalType(ident *ast.Ident, sig *types.Signature) *types.Named {
	obj := v.info.Defs[ident]
	named := v.namedFuncTypeForSignature(sig)

	if obj == nil || named == nil || !v.onlyCalledAndAssigned(obj) {
		return nil
	}

	if v.stateFuncLocals == nil {
		v.stateFuncLocals = make(map[types.Object]*types.Named)
	}

	v.stateFuncLocals[obj] = named

	return named
}

// onlyCalledAndAssigned reports whether each use of a func variable calls it, assigns it, compares it with nil or
// discards it (`_ = state`).
func (v *Visitor) onlyCalledAndAssigned(obj types.Object) bool {
	allowed := map[*ast.Ident]bool{}
	result := true

	allow := func(exprs ...ast.Expr) {
		for _, expr := range exprs {
			if ident, ok := ast.Unparen(expr).(*ast.Ident); ok {
				allowed[ident] = true
			}
		}
	}

	// A node is visited before the identifiers in it.
	ast.Inspect(v.astFile, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.CallExpr:
			allow(n.Fun)
		case *ast.AssignStmt:
			allow(n.Lhs...)

			for i, lhs := range n.Lhs {
				if isBlank(lhs) && len(n.Lhs) == len(n.Rhs) {
					allow(n.Rhs[i])
				}
			}
		case *ast.BinaryExpr:
			allow(n.X, n.Y)
		case *ast.Ident:
			if v.info.Uses[n] == obj && !allowed[n] {
				result = false
			}
		}

		return result
	})

	return result
}

// assignedType is the Go type whose C# type an assignment's left side has: its own, or the named func type of a local
// that stateFuncLocalType declared.
func (v *Visitor) assignedType(lhs ast.Expr) types.Type {
	if ident, ok := ast.Unparen(lhs).(*ast.Ident); ok {
		if named := v.stateFuncLocals[v.info.ObjectOf(ident)]; named != nil {
			return named
		}
	}

	return v.info.TypeOf(lhs)
}

// namedFuncTypeForSignature returns the package-level named func type whose underlying signature is identical to sig
// and leads back to the type itself, or nil if there is none.
func (v *Visitor) namedFuncTypeForSignature(sig *types.Signature) *types.Named {
	if sig == nil || v.pkg == nil {
		return nil
	}

	// A generic signature (type params or receiver) is never a plain named func type match.
	if sig.TypeParams() != nil || sig.RecvTypeParams() != nil || sig.Recv() != nil {
		return nil
	}

	scope := v.pkg.Scope()

	if scope == nil {
		return nil
	}

	for _, name := range scope.Names() {
		obj := scope.Lookup(name)

		typeName, ok := obj.(*types.TypeName)

		if !ok {
			continue
		}

		named, ok := typeName.Type().(*types.Named)

		if !ok || named.TypeParams() != nil {
			continue
		}

		underlyingSig, ok := named.Underlying().(*types.Signature)

		if !ok {
			continue
		}

		// A named func type whose signature does not lead back to itself is not a candidate, with
		// methods or without, and whatever other func types it names: the structural delegate
		// expresses that signature (`Func<Handler, Handler>` for `type Middleware func(Handler)
		// Handler`), and Go types the local with the UNNAMED signature, so naming it would give the
		// local the wrong identity. The recovery is for a signature that leads back to the type
		// itself (the self-referential stateFn), whose reassignments yield the named type.
		//
		// The test used to read `named.NumMethods() == 0 && ...`, left from when only a func type
		// with methods declared a delegate of its own (every defined func type does since
		// 41d8ea67c9). With it, `tg := c.Get` beside `type NF func() int` and a method on NF was
		// declared `NF tg`: %T and a type switch saw NF, and `var f func() int = tg`,
		// `[]func() int{tg}` and `NF(tg).Peek()` did not compile (CS0029, CS1503). Guarded by
		// DefinedFuncTypeIdentity/methodvalue.go and TestMethodValueLocalTakesTheUnnamedDelegate.
		// The test after it read "names ANY func type" until the Middleware shape (P3 154944Z)
		// showed the same defect for a signature that names another func type.
		if !signatureReachesNamedFuncType(underlyingSig, named) {
			continue
		}

		if types.Identical(underlyingSig, sig) {
			return named
		}
	}

	return nil
}

// exprIsMethodGroup reports whether expr is a bare reference to a function or method value (a C#
// method group), i.e. an identifier or selector whose resolved object is a *types.Func and which is
// not itself the call in a call expression. Such a value has no inferable delegate type under `var`.
//
// An EXPLICIT instantiation of a generic function — `equal[int]`, `cmp.Compare[int]`,
// `Equal[Slice]` — is still a method group: writing the type arguments fixes the group's SHAPE, not
// its C#-inference status. Peeling the index form matters most to callHasMethodGroupArg, where the
// omission was eight of slices' seventeen compile errors (`EqualFunc(s1, s2, equal[int])`,
// `CompareFunc(s1, s2, cmp.Compare[int])`, `CompactFunc(s, equal[int])`, `equalToCmp(equal[int])` —
// every one CS0411): the predicate met an *ast.IndexExpr, which matched neither case, answered "not
// a method group", and the enclosing generic call kept its uninferable bare form. Indexing a
// function VALUE is not legal Go, so peeling can never reclassify an ordinary map/slice index.
func (v *Visitor) exprIsMethodGroup(expr ast.Expr) bool {
	var ident *ast.Ident

	switch e := expr.(type) {
	case *ast.Ident:
		ident = e
	case *ast.SelectorExpr:
		ident = e.Sel
	case *ast.ParenExpr:
		return v.exprIsMethodGroup(e.X)
	case *ast.IndexExpr:
		return v.exprIsMethodGroup(e.X)
	case *ast.IndexListExpr:
		return v.exprIsMethodGroup(e.X)
	default:
		return false
	}

	if ident == nil {
		return false
	}

	_, isFunc := v.info.ObjectOf(ident).(*types.Func)

	return isFunc
}

// discardTargetTypeName returns the C# delegate type a blank-identifier DISCARD must name for a
// func-typed right-hand side that has no C# type of its own, or "" when the RHS types itself. A
// discard infers its type from its RHS, and two forms cannot supply one: a METHOD GROUP
// (`_ = net.ResolveIPAddr`, debug/elf's file_test.go, which Go writes to force dynamic linkage)
// and a LAMBDA — a func literal, or the method VALUE that converts to one. Both are CS8183.
//
// A package named func type whose underlying signature matches is preferred over the structural
// `Func<…>`/`Action<…>` render, so the reader sees the Go type's own name; for a discard either is
// sound, since nothing downstream observes the value. This is the discard analogue of the `:=`
// path's stateFuncLocalType branch, which faces the same typeless RHS one statement
// form over — but there the type must be DECLARED, and here it must not be (see visitAssignStmt's
// isDiscarded).
func (v *Visitor) discardTargetTypeName(expr ast.Expr) string {
	expr = ast.Unparen(expr)

	switch expr.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
		// A bare func/method reference, or an explicit instantiation of a generic one
		// (`_ = isComparable[K]`, client-go's cache_go118.go, which Go writes to check that K is
		// comparable): fixing the type arguments still leaves a method group. A func-typed
		// VARIABLE, or an index of a map or slice of funcs, reaching here is already a
		// delegate-typed C# expression and needs no cast.
		if !v.exprIsMethodGroup(expr) {
			return ""
		}
	case *ast.FuncLit:
	default:
		return ""
	}

	sig, ok := v.getExprType(expr).(*types.Signature)

	if !ok {
		return ""
	}

	if named := v.namedFuncTypeForSignature(sig); named != nil {
		return getSanitizedIdentifier(named.Obj().Name())
	}

	return v.iifeDelegateType(sig)
}

func convertToCSTypeName(typeName string) string {
	return renderCSTypeName(typeName, false)
}

// renderCSTypeName is convertToCSTypeName with the ROOTED-NESTING switch the `global using`
// alias RHS needs (see renderCSFullTypeName). With rootNested set the root namespace is KEPT
// rather than elided, so a nested name renders in its fully qualified form.
func renderCSTypeName(typeName string, rootNested bool) string {
	fullTypeName := renderCSFullTypeName(typeName, rootNested)

	if rootNested {
		return fullTypeName
	}

	// If full type name starts with root namespace, remove it
	if strings.HasPrefix(fullTypeName, RootNamespace+".") {
		return fullTypeName[len(RootNamespace)+1:]
	}

	return fullTypeName
}

// importPathStart returns the index at which the package IMPORT PATH begins inside a rendered type
// string whose leading type CONSTRUCTOR has not been peeled off yet: 7 for
// `<-chan go.mongodb.org/…`, 1 for `*io/fs`, 2 for `[]io/fs`, 0 for a bare `io/fs`.
//
// convertToCSFullTypeName rewrites an import path to its C# namespace BEFORE the branches that peel
// `<-chan `/`chan `/`*`/`[]` run, and it used to hand convertImportPathToNamespace everything from
// index 0 — constructor included. That sanitizer maps a HYPHEN to an underscore, because a Go path
// element may legally contain one (mongo-driver, go-isatty), so it rewrote the `-` of `<-chan` as
// well: `<-chan go.mongodb.org/mongo-driver/mongo/description_package.Topology` came back as
// `<_chan go.mongodb.org.mongo_driver.…`. No channel branch recognizes `<_chan`, so the string fell
// into the ARRAY branch, whose `]` was nowhere to be found — and that branch then re-entered on the
// unchanged string forever (issue #33's `fatal error: stack overflow`). Rewriting only the path
// leaves `<-chan ` intact for its own branch, which recurses on the bare qualified element exactly
// as it always has for a single-segment path — `<-chan time_package.Time` never reached this code
// at all, having no slash to trigger it, which is why the whole standard library renders such a
// field correctly and only a MODULE dependency's multi-segment path could expose this.
//
// The scan runs BACKWARD from the end of the candidate region and stops at the first byte no import
// path may contain. `-` cannot serve as that delimiter (mongo-driver would split mid-path), but
// every constructor this renderer emits ends in one that can: a space (`<-chan `, `chan `,
// `chan<- `), `*`, `]` (`[]`, `[2]`, `map[K]`) or `(` (`func(`).
func importPathStart(typeName string) int {
	for i := len(typeName) - 1; i >= 0; i-- {
		if !isImportPathByte(typeName[i]) {
			return i + 1
		}
	}

	return 0
}

// isImportPathByte reports whether c can be part of a package path or the qualified type name that
// follows it — letters, digits and the `-._~+/` set Go allows in a path element, the `@` of an
// escaped keyword segment, and any NON-ASCII byte.
//
// The non-ASCII case is the one worth stating. Every delimiter this predicate exists to find is a
// type CONSTRUCTOR character, and all of those are ASCII; meanwhile the converter's own synthetic
// markers are not (`ᴛ` of a lifted `entryᴛ1`, `ж`, `Ꮡ`, `ꓸ`, `Δ` — see symbols.go). Treating a
// multi-byte rune as a delimiter stops the backward scan INSIDE the type name, freezing the package
// path in front of it verbatim, and a rendered lifted type comes back with its separator unconverted
// (`go.main_package/entryᴛ1` for `go.main_package.entryᴛ1`, CS1002). Caught by CNR on the
// PublicizedInterfaceAnonAlias and NestedAliasUser goldens, which is exactly what those anonymous-
// alias guards are for.
func isImportPathByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c >= 0x80:
		return true
	}

	return strings.IndexByte("-._~+/@", c) >= 0
}

func convertToCSFullTypeName(typeName string) string {
	return renderCSFullTypeName(typeName, false)
}

// renderCSFullTypeName is convertToCSFullTypeName plus the ROOTED-NESTING switch.
//
// Every rendering in this file roots only the OUTERMOST name and elides the root namespace from
// each nested one (`go.slice<@string>`), because every code-body rendering lands inside
// `namespace go;` where the elision is both legal and what makes the emitted C# read like Go.
// A `global using` alias RHS is the one context where that is wrong: C# resolves a using-alias
// target as if the compilation unit had NO using directives, so it resolves at COMPILATION scope
// — outside `namespace go` and outside the package class — where a nested `@string`, `slice`,
// `error`, `Header` or `io_package.Reader` names nothing at all (CS0246 ×17 on a nine-alias
// program). With rootNested set every nested name keeps its full qualification, so the whole RHS
// resolves from the global namespace.
//
// Two families are deliberately NOT rooted, both because they are not members of `go` to begin
// with: the golib csproj-level `<Using Alias=…>` names (`uint64`, `float64`, `any`, …), which
// resolve to a C# keyword or BCL type and are mapped straight to it here — the same substitution
// getUsingAliasSafeTypeName applies to the outermost name, for the same reason; and the BCL
// `Action`/`Func` delegates, which root to `System.` rather than to `go.` (the golib variadic
// FAMILY `Actionꓸꓸꓸ`/`Funcꓸꓸꓸ` does live in `go`, and is rooted there).
func renderCSFullTypeName(typeName string, rootNested bool) string {
	return renderCSFullTypeNameAs(typeName, rootNested, false)
}

// genericArgumentListStart is the index where typeName's generic argument list opens, or -1. The renderer re-enters on
// each argument after rewriting the outer list to `<`/`>`, so an argument's own list opens with either bracket; a
// channel arrow `<-` opens none. Found by `[` alone, the list of a nested argument was missed, the scan for the package
// path ran into it, and the path was left unconverted: `lib.Pair[int, lib.Box[*pod]]` rendered
// `go.a.lib_package.Pair<nint, go.a/lib_package.Box<…>>`, a syntax error (CS1003; TestRenderNestedForeignGenericArguments).
func genericArgumentListStart(typeName string) int {
	for i := 0; i < len(typeName); i++ {
		switch typeName[i] {
		case '[':
			return i
		case '<':
			if i+1 < len(typeName) && typeName[i+1] == '-' {
				continue
			}

			return i
		}
	}

	return -1
}

// convertToCSDeclaredTypeName renders the name of a type the Go source DECLARES (a package-level or
// function-local TypeName, never a Universe one). Such a name can share a spelling with a basic type
// the switch below maps (`int`, `string`), or with a C# type keyword it maps (`float`), and it must
// still name the user's type: modernc.org/mathutil's `type float struct{…}` built as `float{n: n}`
// emitted `new float64(…)` (CS1739). The caller decides from the go/types object, not the spelling.
func convertToCSDeclaredTypeName(typeName string) string {
	return strings.TrimPrefix(renderCSFullTypeNameAs(typeName, false, true), RootNamespace+".")
}

// renderCSFullTypeNameAs is renderCSFullTypeName; declared skips the basic-type spellings (see
// convertToCSDeclaredTypeName).
func renderCSFullTypeNameAs(typeName string, rootNested bool, declared bool) string {
	typeName = strings.TrimPrefix(typeName, "~")

	// Every type name is rendered here, so this is where the invalid-type gate sees go/types' placeholder reach the
	// emission, whichever path wrote it (invalidTypeGate.go).
	if strings.Contains(typeName, invalidTypePlaceholder) {
		recordInvalidTypeRender()
	}

	if strings.HasPrefix(typeName, "untyped ") {
		typeName = strings.TrimPrefix(typeName, "untyped ")

		if strings.HasPrefix(typeName, "int") || strings.HasPrefix(typeName, "uint") || typeName == "rune" || typeName == "byte" {
			return "UntypedInt"
		}

		if strings.HasPrefix(typeName, "float") {
			return "UntypedFloat"
		}

		if strings.HasPrefix(typeName, "complex") {
			return "UntypedComplex"
		}
	}

	if strings.Contains(typeName, "/") {
		// A package-qualified TYPE string carries a subpackage PATH plus a trailing `.TypeName` —
		// `io/fs.DirEntry`, `internal/abi.Type` (a func-type param rendered from t.String(), whose
		// import alias was lost). Converting the WHOLE thing as one import path drops the package CLASS
		// suffix and dots the type straight into the namespace (`io.fs.DirEntry`, CS0234 — `fs` is not a
		// namespace of `go.io`; the type lives in class `fs_package`). Split the trailing type off: the
		// package path ends at the first `.` AFTER the last path `/`, so `io/fs` → `io.fs_package` and
		// the `.DirEntry` (plus any `[…]` generic args) re-appends. Falls back to the whole-path form
		// when there is no trailing type (a bare import path).
		genericStart := genericArgumentListStart(typeName)
		scanEnd := len(typeName)

		if genericStart != -1 {
			scanEnd = genericStart
		}

		lastSlash := strings.LastIndex(typeName[:scanEnd], "/")
		dotAfterSlash := -1

		if lastSlash != -1 {
			dotAfterSlash = strings.IndexByte(typeName[lastSlash:scanEnd], '.')
		}

		if dotAfterSlash != -1 {
			splitAt := lastSlash + dotAfterSlash

			// The path starts where the TYPE CONSTRUCTOR in front of it ends — a `<-chan `, `*`,
			// `[]` or `map[K]` that the branches below have not peeled yet is NOT part of the
			// package path and must survive this rewrite untouched (see importPathStart).
			pathStart := importPathStart(typeName[:splitAt])
			pkgPath := typeName[pathStart:splitAt]

			// Some callers hand a path whose last segment ALREADY carries the class suffix
			// (`sync/atomic_package.Uint32`, from a recorded `[GoType]` underlying); others hand the
			// raw path (`io/fs.DirEntry`, from a signature's t.String()). Only append the suffix when
			// it is not already present, or it doubles (`atomic_package_package`).
			suffix := PackageSuffix

			if strings.HasSuffix(pkgPath[strings.LastIndexByte(pkgPath, '/')+1:], PackageSuffix) {
				suffix = ""
			}

			typeName = typeName[:pathStart] + convertImportPathToNamespace(pkgPath, suffix) + typeName[splitAt:]
		} else {
			// A composite whose ELEMENT is the qualified type reaches here too, not only a bare path:
			// the `[` of a leading `[]`/`[N]` constructor is read as the start of a generic argument
			// list above, truncating scanEnd in front of every slash. The constructor is still not
			// part of the path, and skipping it is what keeps `<-chan []description.Topology` from
			// being sanitized into `<_chan <>…` — the same mangling, one nesting level down.
			//
			// The scan is bounded by scanEnd, not by the whole string: past it lie the generic
			// ARGUMENTS, whose `,`/space/`]` are not constructor text and would strand the scan at
			// the tail of the string, leaving the path in front of them unconverted.
			//
			// When the scan region is empty (a leading `[]`/`[N]`, or a generic argument list right after the type
			// name), the converted text still holds constructors, and a directional channel's arrow among them must
			// not reach the sanitizer, which maps the `-` of `chan<-`/`<-chan` to `_` like a path hyphen
			// (`[]chan<- T` emitted `go.slice<go.chan<_ T>`). `<-` cannot occur inside an import path.
			pathStart := importPathStart(typeName[:scanEnd])

			// A word that begins after the last slash is no path: it is the result of a func type whose parameters
			// name a type of the package itself (`func(*example.com.main_package/Document, int) bool`). Converted as
			// a path segment, `bool` became `@bool`, which names nothing. The func branch below renders each piece.
			if lastSlash == -1 || pathStart < lastSlash {
				typeName = typeName[:pathStart] + keepingChanArrows(typeName[pathStart:], func(text string) string {
					return convertImportPathToNamespace(text, "")
				})
			}
		}
	}

	// Replace all `[` and `]` with `<` and `>` to handle generic types
	typeName = strings.ReplaceAll(typeName, "[", "<")
	typeName = strings.ReplaceAll(typeName, "]", ">")

	if strings.HasPrefix(typeName, "<>") {
		return fmt.Sprintf("%s.slice<%s>", RootNamespace, renderCSTypeName(typeName[2:], rootNested))
	}

	if strings.HasPrefix(typeName, "chan ") {
		return fmt.Sprintf("%s.channel<%s>", RootNamespace, renderCSTypeName(typeName[5:], rootNested))
	}

	if strings.HasPrefix(typeName, "chan<- ") {
		return fmt.Sprintf("%s.channel/*<-*/<%s>", RootNamespace, renderCSTypeName(typeName[7:], rootNested))
	}

	if strings.HasPrefix(typeName, "<-chan ") {
		return fmt.Sprintf("%s./*<-*/channel<%s>", RootNamespace, renderCSTypeName(typeName[7:], rootNested))
	}

	// Handle array types — the leading `<` is the `[` of `[N]`, so its `>` closes the length.
	//
	// With NO `>` anywhere the string is not an array, and `Index` returning -1 made the slice
	// `typeName[0:]` — a recursion on the IDENTICAL string that can never terminate. That is not a
	// survivable defect: a Go stack overflow is a FATAL error, not a panic, so the per-file recover
	// in the conversion driver cannot catch it and ONE unrenderable type takes the entire run down
	// (issue #33, `-recurse` dying at package 1456 of 1726). Every other branch here consumes at
	// least one byte before recursing, so bounding this one bounds the whole renderer.
	//
	// Falling through is deliberate: the remaining branches are finite and end at the default
	// name render, so the package still converts and the reader gets a named diagnostic plus a
	// C# name that fails visibly at compile time, rather than a dead run with no output at all.
	if strings.HasPrefix(typeName, "<") {
		if closeIndex := strings.IndexByte(typeName, '>'); closeIndex != -1 {
			return fmt.Sprintf("%s.array<%s>", RootNamespace, renderCSTypeName(typeName[closeIndex+1:], rootNested))
		}

		showWarning("Cannot render a C# type name for the unrecognized type expression \"%s\" - emitting it as a name", typeName)
	}

	if strings.HasPrefix(typeName, "map<") {
		innerType := typeName[4:]
		keyType, valueType := splitMapKeyValue(innerType)
		return fmt.Sprintf("%s.map<%s, %s>", RootNamespace, renderCSTypeName(keyType, rootNested), renderCSTypeName(valueType, rootNested))
	}

	if typeName == "func()" {
		return delegateTypeName(rootNested, "Action", "", 0)
	}

	if strings.HasPrefix(typeName, "func(") {
		// Find the matching closing parenthesis for the parameter list
		depth := 0
		closingParenIndex := -1

		for i := 5; i < len(typeName); i++ {
			if typeName[i] == '(' {
				depth++
			} else if typeName[i] == ')' {
				depth--
				if depth == -1 {
					closingParenIndex = i
					break
				}
			}
		}

		if closingParenIndex == -1 {
			return delegateTypeName(rootNested, "Action", "", 0) // Malformed input (unexpected)
		}

		// Extract parameter types, handling nested functions
		paramString := typeName[5:closingParenIndex]
		paramTypes := extractTypes(paramString, rootNested)

		// extractTypes already renders each parameter in C# form (a NAMED param has its type
		// converted after the name is stripped; the bare-type case is converted in place), so use
		// its output directly. Re-running convertToCSTypeName here DOUBLE-converts an already-C#
		// param — an emitted `map<@string, ж<Object>>` re-fed through the `map<` arm's
		// splitMapKeyValue mis-parses to `map<@string, ж<Object>, >` (spurious trailing empty type
		// arg → CS1031), as in go/ast's `type Importer func(imports map[string]*Object, …)`.
		csTypeNames := paramTypes

		// A VARIADIC tail (marked by extractTypes) hoists into the golib delegate FAMILY —
		// `Actionꓸꓸꓸ<…>`/`Funcꓸꓸꓸ<…>` with the variadic ELEMENT type as the last parameter
		// type argument, matching iifeDelegateType's structural lowering exactly.
		family := ""

		if count := len(csTypeNames); count > 0 {
			if elem, ok := strings.CutPrefix(csTypeNames[count-1], EllipsisOperator); ok {
				family = EllipsisOperator
				csTypeNames[count-1] = elem
			}
		}

		// Check for return type after the closing parenthesis
		remainingType := strings.TrimSpace(typeName[closingParenIndex+1:])

		if len(remainingType) > 0 {
			// Has explicit return type. A PARENTHESIZED result list may carry Go NAMED
			// results (`(importPath string, ok bool)` — go/doc/comment's LookupPackage
			// func field): split the elements, strip the Go-ordered names, and rebuild —
			// ONE result unwraps to its bare type (a C# 1-tuple is CS8124), several yield
			// the C#-ordered named tuple `(@string importPath, bool ok)`.
			csReturnType := convertToCSResultList(remainingType, rootNested)

			if len(csTypeNames) > 0 {
				return fmt.Sprintf("%s<%s, %s>", delegateTypeName(rootNested, "Func", family, len(csTypeNames)+1), strings.Join(csTypeNames, ", "), csReturnType)
			}

			return fmt.Sprintf("%s<%s>", delegateTypeName(rootNested, "Func", "", 1), csReturnType)
		}

		// No return type, use Action
		if len(csTypeNames) > 0 {
			return fmt.Sprintf("%s<%s>", delegateTypeName(rootNested, "Action", family, len(csTypeNames)), strings.Join(csTypeNames, ", "))
		}

		return delegateTypeName(rootNested, "Action", "", 0)
	}

	// Handle pointer types
	if strings.HasPrefix(typeName, "*") {
		return fmt.Sprintf("%s.%s<%s>", RootNamespace, PointerPrefix, renderCSTypeName(typeName[1:], rootNested))
	}

	// The generic-argument pass runs AFTER the func-type and pointer branches, never before them.
	// Both of those branches RE-RENDER their pieces (the pointer's element, each func parameter and
	// result) through this function, so a pass that had already rewritten the arguments in place
	// handed the recursion C# text where it expects Go text. Most arms are idempotent on their own
	// output; the `map<` arm is not: splitMapKeyValue splits `@string, @string>` at its first
	// top-level `>`, keeping the whole argument list as the KEY and an empty VALUE, so every extra
	// pass added a dangling `, ` (`ж<Expected<map<@string, @string, >>>` from
	// `*Expected[map[string]string]`, CS1031 in a GoImplement record; `**` added two). A pointer or
	// func type now reaches this pass only inside its recursion, once per piece.
	// Find all types inside '<T1, T2>' type expressions and recurse into them for conversion
	if start := strings.Index(typeName, "<"); start != -1 {
		// Locate the matching closing '>' by bracket depth rather than the first '>' — the latter
		// mis-handles nested generics (e.g. Pointer<node<K, V>> would stop at the inner '>',
		// extract the unbalanced "node<K, V", and recurse into "node<K", slicing out of range).
		depth := 0
		end := -1

		for i := start; i < len(typeName); i++ {
			if typeName[i] == '<' {
				// A channel arrow's '<' (`chan<-`, `<-chan`, `/*<-*/`) is not a bracket, as in splitMapKeyValue;
				// counting it left `Box<chan<- T>` unbalanced, so the arguments were never rendered.
				if i+1 < len(typeName) && typeName[i+1] == '-' {
					continue
				}

				depth++
			} else if typeName[i] == '>' {
				depth--

				if depth == 0 {
					end = i
					break
				}
			}
		}

		// Only split when a matching '>' exists; otherwise the '<' is not a generic bracket (e.g.
		// the '<-' of a directional channel) and the name falls through to the default render.
		if end != -1 {
			subTypes := splitTopLevelTypes(typeName[start+1 : end])

			for i := range subTypes {
				// Trim BEFORE converting: splitTopLevelTypes keeps the ", " separator's space, so
				// later args arrive as " string". The conversion switch matches the type name
				// exactly (`case "string"`), so a leading space would miss it and fall through to
				// the default named-type path — emitting C# `string` (System.String) instead of
				// golib `@string`. That violates the generic `new()` constraint the converter adds
				// (CS0310) and breaks string-literal assignment (CS0029).
				subTypes[i] = renderCSTypeName(strings.TrimSpace(subTypes[i]), rootNested)
			}

			base := typeName[:start]

			// The type-vs-method collision Δ-rename keys on the BARE type name; a generic
			// instantiation reaches the default sanitize with its `<args>` attached
			// (`indirect<K, V>`), missing the map — internal/concurrent's `type indirect[K, V]`
			// vs `func (n *node[K, V]) indirect()` renamed the DECLARATION `Δindirect<K, V>`
			// while every use kept the raw name (CS0246 ×33, leaking into net/netip). Rename
			// the bare base at reassembly; a dotted (package-qualified) base never matches the
			// per-package map and keeps its exported-alias route.
			if nameCollisions[base] {
				base = getCollisionAvoidanceIdentifier(base)
			}

			base = foreignPredeclaredTypeName(base)

			// A generic type of the package that the current method's holder cannot name bare
			// (holderHiddenTypes) is named through its declaring class, as the leaf below names a
			// type without arguments.
			if !rootNested {
				if hidden := holderHiddenTypeName(base); hidden != "" {
					base = RootNamespace + "." + hidden
				}
			}

			typeName = fmt.Sprintf("%s<%s>%s", base, strings.Join(subTypes, ", "), typeName[end+1:])
		}
	}

	// A golib csproj-level `<Using Alias=…>` name is not a member of `go` and cannot be rooted:
	// it stands for a C# keyword or BCL type, and a using-alias RHS cannot see another alias.
	// Substitute the target directly so the rooted rendering is self-contained rather than
	// depending on getUsingAliasSafeTypeName's later sweep of the assembled string (which the
	// outermost name still takes, harmlessly — the substitution is idempotent).
	if rootNested {
		if safeName, isAlias := golibAliasSafeNames[typeName]; isAlias {
			return safeName
		}
	}

	// An ALREADY-ROOTED name is rooted: the default arm below prefixes the root namespace
	// unconditionally, and a white-box test conversion hands this renderer names the test-alias
	// qualifiers built with an explicit `global::` (testAliasShadowOperations) — so a `global using`
	// RHS came out as `go.global::go.<pkg>_package.T`, which is CS7000 "unexpected use of an aliased
	// name" (net/netip's export_test.go `type Uint128 = uint128`, and every same-shaped test alias
	// to a production type). Rooting is idempotent by intent, so say so here rather than at the one
	// caller: `global::` is the root, and prefixing it can only ever produce a name that is not one.
	if strings.HasPrefix(typeName, "global::") {
		return typeName
	}

	builtinSpelling := typeName

	if declared {
		builtinSpelling = ""
	}

	typeName = foreignPredeclaredTypeName(typeName)

	switch builtinSpelling {
	case "int":
		return "nint"
	case "uint":
		return "nuint"
	case "bool":
		return "bool"
	case "byte":
		return "byte"
	case "float":
		return "float64"
	case "complex64":
		return RootNamespace + ".complex64"
	case "string":
		return RootNamespace + ".@string"
	case "interface{}":
		return "any"
	case "struct{}":
		return RootNamespace + ".EmptyStruct"
	default:
		if strings.Contains(typeName, PackageSuffix) {
			parts := strings.Split(typeName, ".")
			count := len(parts)

			if count > 1 {
				sourcePkg := strings.TrimSuffix(parts[count-2], PackageSuffix)
				targetType := parts[count-1]
				alias := fmt.Sprintf("%s.%s", sourcePkg, targetType)

				packageLock.Lock()
				aliasType, exists := importedTypeAliases[alias]
				packageLock.Unlock()

				// The key is a package NAME plus a member, and two packages can share the name:
				// logrus' hooks/slog is `package slog` and declares `Handler`, log/slog publishes
				// `slog.Handler` -> ΔHandler, and taking that alias rendered hooks/slog's *Handler as
				// log/slog's interface -- an interface conversion of it then read as an identity
				// (`~h`, CS1503). The namespace in front of the class still says which package this
				// type is: take the alias only from the package that published it under that name.
				if exists {
					target, decided := importedTypeAliasForNamespace(alias, strings.Join(parts[:count-1], "."))

					if !decided {
						return aliasType
					}

					if target != "" {
						return target
					}
				}
			}
		}

		// A type of the package that the current method's holder cannot name bare (holderHiddenTypes)
		// is named through its declaring class.
		if !rootNested {
			if hidden := holderHiddenTypeName(typeName); hidden != "" {
				return RootNamespace + "." + hidden
			}
		}

		// A bare predeclared name is Go's type, whatever the package declares (predeclaredTypeNames).
		if !declared && predeclaredTypeNames[typeName] && nameCollisions[typeName] {
			return fmt.Sprintf("%s.%s", RootNamespace, getCoreSanitizedIdentifier(typeName))
		}

		// A generic name reaches here with its arguments already rendered, and a directional channel argument
		// carries its arrow in the `/*<-*/` comment, which the sanitizer would turn into `/*<_*/`.
		return fmt.Sprintf("%s.%s", RootNamespace, keepingChanArrows(getAliasedTypeName(typeName), getSanitizedIdentifier))
	}
}

// renderedPackageNamespace returns the namespace-and-class prefix renderCSFullTypeName gives the types
// of the package at pkgPath (`log.slog_package`, `sloghandler.lib.slog_package`). It renders a member
// of the package exactly as getFullyQualifiedTypeName spells a foreign named type, so the prefix is the
// one the renderer itself will see for that package; see importedTypeAliasTargetsByNamespace.
func renderedPackageNamespace(pkgPath string, pkgName string) string {
	const member = "go2csNamespaceProbe"

	rendered := convertToCSFullTypeName(getSanitizedImport(packageClassPath(pkgPath, pkgName)+PackageSuffix) + "." + member)
	rendered = strings.TrimPrefix(rendered, RootNamespace+".")

	if !strings.HasSuffix(rendered, "."+member) {
		return ""
	}

	return normalizedAliasNamespace(strings.TrimSuffix(rendered, "."+member))
}

// normalizedAliasNamespace drops the escapes a namespace segment can carry (`Δnet`, where the segment
// would be shadowed in the current compilation, and a keyword's `@`). Both depend on the compilation
// doing the rendering, not on the package, so the same package reads `Δnet.http_package` in one
// rendering and `net.http_package` in another; the comparison is of the package, so neither counts.
func normalizedAliasNamespace(namespace string) string {
	segments := strings.Split(namespace, ".")

	for i, segment := range segments {
		segments[i] = strings.TrimPrefix(strings.TrimPrefix(segment, ShadowVarMarker), "@")
	}

	return strings.Join(segments, ".")
}

// importedTypeAliasForNamespace returns the target the package rendered under namespace published for
// key. decided is false when the namespace cannot tell (a publisher of key not known by namespace, or a
// SHORT form -- `http_package` -- that ends a publisher's `net.http_package`): the alias renders as it
// always has. A decided empty target means the namespace is spelled in full and is no publisher's, so
// the type is not the alias's and renders under its own name.
func importedTypeAliasForNamespace(key string, namespaces ...string) (target string, decided bool) {
	packageLock.Lock()
	defer packageLock.Unlock()

	if !importedTypeAliasNamespacedKeys[key] {
		return "", false
	}

	var candidates []string

	for _, namespace := range namespaces {
		namespace = normalizedAliasNamespace(namespace)
		candidates = append(candidates, namespace)

		// A caller may hand the name already rooted (`go.log.slog_package.Handler`).
		if rooted, ok := strings.CutPrefix(namespace, RootNamespace+"."); ok {
			candidates = append(candidates, rooted)
		}
	}

	for _, candidate := range candidates {
		if target, ok := importedTypeAliasTargetsByNamespace[candidate+"\x00"+key]; ok {
			return target, true
		}
	}

	for _, publisher := range importedTypeAliasPublisherNamespaces[key] {
		for _, candidate := range candidates {
			if strings.HasSuffix(publisher, "."+candidate) {
				return "", false
			}
		}
	}

	return "", true
}

// implicitConvStructTypeName renders the C# name a GoImplicitConv attribute can carry for a
// struct-underlying type: a NAMED type's converted name, or the lifted dynamic-type name for a
// package-level anonymous struct. A lifted name whose declaring file has not been visited yet
// records the DEFERRED MARKER, resolved after the file-visit barrier when the package_info
// lines are emitted (raw Go `struct{…}` text is never attribute-safe C#).
func (v *Visitor) implicitConvStructTypeName(t types.Type) string {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return v.getCSharpTypeName(named)
	}

	// This visitor's lifted name is type-identity-keyed — precise even when two anonymous
	// structs share a structural signature (Process_data vs main_data); the shared registry
	// and the deferred marker are the cross-file fallbacks.
	if name, ok := v.liftedNameFor(t); ok {
		return name
	}

	signature := liftSignature(t)

	if name := lookupDynamicTypeName(signature); name != "" {
		return name
	}

	return dynamicTypeMarker(signature)
}

// resolveImplicitConvTypeName resolves a possibly-deferred implicit-conversion type name after
// the file-visit barrier (the dynamic-type registry is complete). Returns ok=false when the
// marker cannot resolve — a genuinely unlifted anonymous struct has no attribute-safe name and
// its record is dropped.
func resolveImplicitConvTypeName(name string) (string, bool) {
	if strings.HasPrefix(name, dynamicTypeMarkerPrefix) && strings.HasSuffix(name, dynamicTypeMarkerSuffix) {
		payload := name[len(dynamicTypeMarkerPrefix) : len(name)-len(dynamicTypeMarkerSuffix)]
		signature, decoded := dynamicTypeMarkerSignature(payload)

		if !decoded {
			// Dropping the record stays the right outcome — there is still no attribute-safe name
			// — but this is a corrupted marker rather than the ordinary "never lifted" case, and
			// the two want opposite responses: one is a converter bug, the other is expected. Only
			// a report tells them apart, since the drop itself looks identical.
			showWarning("Undecodable dynamic-type marker payload \"%s\" in an implicit-conversion record", payload)
			return "", false
		}

		if resolved := lookupDynamicTypeName(signature); resolved != "" {
			return resolved, true
		}

		// A function-local slot that adopted a package-level declaration's field lift carries the declared-lift key
		// (declaredAnonStructLiftKey), which the shared registry does not hold. The move into that slot still needs
		// its record: the value can come from another lift of the same signature (a call-boundary result).
		if resolved := lookupDeclaredAnonStructLift(signature); resolved != "" {
			return resolved, true
		}

		return "", false
	}

	// A generic lift's name carries the marker with type arguments after it, in an interface's name (`«…»<nint>`) or a
	// definition's (`typeof(«…»<>)`).
	if strings.Contains(name, dynamicTypeMarkerPrefix) {
		resolved, unresolved := resolvedDynamicTypeText(name)

		return resolved, len(unresolved) == 0
	}

	return name, true
}

// replacePackagePathQualifier replaces the qualifier a package's import path puts on a type name (`path.`), only
// where the path begins there. A bare strings.ReplaceAll also cut the end of a longer path: in module `tp`,
// `net/http.Request` became `net/htRequest` (CS0426), and in module `ast`, `go/ast.Node` became `go/Node`.
func replacePackagePathQualifier(typeName, pkgPath, replacement string) string {
	qualifier := pkgPath + "."

	var out strings.Builder
	written := 0

	for from := 0; ; {
		index := strings.Index(typeName[from:], qualifier)

		if index == -1 {
			out.WriteString(typeName[written:])
			return out.String()
		}

		index += from

		if endsInsideImportPath(typeName[:index]) {
			from = index + 1
			continue
		}

		out.WriteString(typeName[written:index])
		out.WriteString(replacement)

		written = index + len(qualifier)
		from = written
	}
}

// endsInsideImportPath reports whether text stops part way through an import path, so that what follows it is the
// tail of that path. A path's own '.' and '~' follow a name; the '.' a variadic's "..." leaves here does not.
func endsInsideImportPath(text string) bool {
	last, size := utf8.DecodeLastRuneInString(text)

	if last == '.' || last == '~' {
		last, _ = utf8.DecodeLastRuneInString(text[:len(text)-size])
	}

	return unicode.IsLetter(last) || unicode.IsDigit(last) || strings.ContainsRune("_-+/", last)
}
