// visitFuncDecl.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ritchiecarroll/hashset"
)

const FunctionPrefixMarker = ">>MARKER:FUNC_%s_PREFIX<<"
const FunctionAccessMarker = ">>MARKER:FUNC_%s_ACCESS<<"
const FunctionUnsafeMarker = ">>MARKER:FUNC_%s_UNSAFE<<"
const FunctionPartialMarker = ">>MARKER:FUNC_%s_PARTIAL<<"
const FunctionAttributeMarker = ">>MARKER:FUNC_%s_RECEIVER<<"
const FunctionParametersMarker = ">>MARKER:FUNC_%s_PARAMETERS<<"
const FunctionExecContextMarker = ">>MARKER:FUNC_%s_EXEC_CONTEXT<<"
const FunctionBlockPrefixMarker = ">>MARKER:FUNC_%s_BLOCK_PREFIX<<"

// FunctionGoNamesMarker opens the span of a function's own text (signature, preamble, body and frame)
// in which a pointer parameter with no deref alias takes its Go name back (renameUnaliasedPointerParams).
const FunctionGoNamesMarker = ">>MARKER:FUNC_%s_GO_NAMES<<"

// hasDuplicateBlankParams reports whether a parameter list has two or more blank (`_`) or unnamed
// parameters. Go permits repeated blank params, but C# forbids duplicate parameter names (CS0100), so
// such a list needs synthetic placeholder names. A LONE blank/unnamed param stays `_` (valid C# and
// visually closer to the Go source).
func hasDuplicateBlankParams(parameters *types.Tuple) bool {
	if parameters == nil {
		return false
	}

	count := 0

	for i := 0; i < parameters.Len(); i++ {
		if name := parameters.At(i).Name(); name == "" || name == "_" {
			count++

			if count >= 2 {
				return true
			}
		}
	}

	return false
}

// bodyUsesBlankDiscard reports whether the function's body emits a bare C# `_` discard: a
// `_ = …` assignment (single or tuple position), or a select case that receives and drops the
// value (`case <-ch:`, emitted `selᴛN.ꟷᐳ(out _)`). A LONE blank param normally keeps the
// literal `_` name (visually Go-like), but a parameter named `_` HIJACKS the body's C# discards —
// encoding/binary's bounds-check hints (`_ = b[7]`) assigned a byte to the blank
// littleEndian receiver (CS0029 ×12), and net/http's transport_dial_test closure
// `func(_ context.Context, …)` bound `out _` to that Context (CS1503) — so such functions
// synthesize blank names instead. The walk includes nested function literals, which are
// emitted inside the function and see its parameters.
func bodyUsesBlankDiscard(funcDecl *ast.FuncDecl) bool {
	if funcDecl == nil || funcDecl.Body == nil {
		return false
	}

	found := false

	ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				if ident, ok := lhs.(*ast.Ident); ok && ident.Name == "_" {
					found = true
					return false
				}
			}
		case *ast.CommClause:
			if exprStmt, ok := node.Comm.(*ast.ExprStmt); ok {
				if unaryExpr, ok := ast.Unparen(exprStmt.X).(*ast.UnaryExpr); ok && unaryExpr.Op == token.ARROW {
					found = true
					return false
				}
			}
		}

		return !found
	})

	return found
}

// variadicElementType returns the C# element type name for a variadic parameter, the ellipsis alias
// identifier that stands for `Span<element>` in a signature, and whether the parameter must instead be
// emitted inline as `Span<T>`. Both the alias and the inline form sit at namespace scope, so a
// SAME-PACKAGE named element type must be qualified with the package class — a bare nested name like
// `statDep` does not resolve there (CS0246). Only the alias NAME is constrained to a plain identifier
// though; its REFERENT may be qualified freely, so the readable form survives qualification by keying
// the identifier off the element's GO-facing name (`ꓸꓸꓸShape` = `Span<main_package.Shape>`,
// `ꓸꓸꓸunsafeꓸPointer` = `Span<unsafe_package.Pointer>`). A POINTER transliterates through go2cs's own
// `ж` notation (`ꓸꓸꓸжbox`); only a type parameter or a constructed element with no such rendering
// (`map<@string, any>`, `slice<byte>`, `Action<…>`) has nothing to key on and stays inline.
func (v *Visitor) variadicElementType(elem types.Type) (typeName string, aliasName string, inline bool) {
	typeName, identBody, inline := v.variadicElementParts(elem)

	if inline {
		return typeName, "", true
	}

	return typeName, EllipsisOperator + identBody, false
}

// variadicElementParts is variadicElementType's recursive core, returning the alias identifier BODY
// (no ellipsis prefix) so a pointer element can compose its pointee's.
func (v *Visitor) variadicElementParts(elem types.Type) (typeName string, identBody string, inline bool) {
	typeName = v.getCSharpTypeName(elem)

	// A type parameter is not in scope at namespace scope, so it can be neither an alias referent nor
	// an alias name — `First<T>(params Span<T> valsʗp)` has no readable form.
	if _, isTypeParam := elem.(*types.TypeParam); isTypeParam {
		return typeName, "", true
	}

	// A POINTER is the one CONSTRUCTED form with an identifier-safe rendering: go2cs already writes
	// `*T` as `ж<T>`, so the identifier transliterates to `жT` and still reads like the Go source
	// (`bs ...*box` → `params ꓸꓸꓸжbox bsʗp`). The pointee resolves through this same routine because
	// it needs the identical namespace-scope qualification — the alias referent must say
	// `ж<main_package.box>` where the INLINE form can say bare `ж<box>`, since only the inline form
	// sits inside the package class. A pointee with no alias form of its own (a type parameter, a
	// constructed pointee such as `*[]byte`) takes the whole element inline with it.
	if pointer, ok := types.Unalias(elem).(*types.Pointer); ok {
		if typeName != fmt.Sprintf("%s<%s>", PointerPrefix, v.getCSharpTypeName(pointer.Elem())) {
			// getCSharpTypeName rendered this pointer some other way (an erased pointer-core type
			// parameter, a lifted type) — do not guess at its structure.
			return typeName, "", true
		}

		pointeeType, pointeeIdent, pointeeInline := v.variadicElementParts(pointer.Elem())

		if pointeeInline {
			return typeName, "", true
		}

		return fmt.Sprintf("%s<%s>", PointerPrefix, pointeeType), PointerPrefix + pointeeIdent, false
	}

	// Every other constructed type carries '<'/'>', which a using-alias identifier cannot contain and
	// for which there is no established transliteration (`Action<ж<options>>`, `map<@string, any>`,
	// `slice<byte>`).
	if strings.ContainsAny(typeName, "<>") {
		return typeName, "", true
	}

	// Derived BEFORE the referent is qualified/rewritten below — the identifier tracks the Go source,
	// the referent tracks what C# can resolve, and the two deliberately diverge.
	aliasIdent := v.variadicAliasIdent(elem, typeName)
	typeName, selfQualified := v.qualifyLiftedVariadicElement(elem, typeName)

	if named, ok := elem.(*types.Named); ok {
		// A DEFINED type over an interface that visitTypeSpec emits as a `global using` alias -- the
		// types that get a descriptor carrier, by the same predicate (`type DecodeHookFunc
		// interface{}` -> `global using DecodeHookFunc = object;`): the bare alias name is the referent
		// (mapstructure's `Span<mapstructure_package.DecodeHookFunc>` was CS0426).
		if v.descriptorCarrierFor(elem) == "" {
			if obj := named.Obj(); obj != nil && obj.Pkg() == v.pkg && !strings.Contains(typeName, ".") {
				// packageScopeClassName (W3b), not a bare packageName+PackageSuffix concatenation:
				// Go sees ONE package for obj.Pkg() == v.pkg regardless of which file declares elem,
				// but under the whitebox-reference test model that one Go package emits into TWO C#
				// classes — a TEST-file-declared type (export_test.go's `AddrRange`) lives in the
				// bridge class, not the production one, and unconditionally qualifying to production
				// names a class that never declares it (CS0426). packageScopeClassName already makes
				// exactly this same-package-two-classes distinction for bare-identifier qualification
				// elsewhere; this is the identical question for a variadic alias's referent.
				typeName = fmt.Sprintf("%s.%s", v.packageScopeClassName(obj), typeName)
				selfQualified = true
			}
		}
	}

	// C# resolves a using-alias REFERENT with the compilation unit's own using directives NOT in
	// effect, so the referent may only name what resolves without them: a bare name (a golib type in
	// `namespace go`, or a GLOBAL-using alias from package_info.cs — `osꓸSignal`/`CorpusEntry` DO
	// carry over, which is why those two already ship as aliases), or a namespace-qualified class.
	// A cross-package SHORT form (`@unsafe.Pointer`, `ast.Expr`) leads with a FILE-LOCAL alias, so it
	// must be rewritten to that alias's own target — which is using-independent by construction,
	// being what the `using <alias> = <target>;` line itself resolves. Left as-is it fails CS0246
	// here, and go2cs-gen (which copies the using into its generated file) cannot resolve the symbol
	// either and falls back to unescaped text, `Span<unsafe.Pointer>`, whose bare keyword cascades
	// to CS8956.
	if !selfQualified {
		if head, member, qualified := strings.Cut(typeName, "."); qualified {
			switch {
			case v.importAliasTargets[head] != "":
				typeName = v.importAliasTargets[head] + "." + member
			case strings.HasSuffix(head, PackageSuffix):
				// Already a package CLASS (`io_package.Writer`), not an alias — a member of the
				// root `go` namespace, so it resolves from any converted file's namespace.
			default:
				// An alias this file has not bound yet — visitFile synthesizes canonical aliases for
				// inference-only foreign references AFTER the declarations are visited, so the target
				// is genuinely unknown here. Degrade to the inline form, which never needs one.
				return typeName, "", true
			}
		}
	}

	return typeName, aliasIdent, false
}

// variadicAliasIdent renders the body of a variadic element's ellipsis alias identifier so the
// signature reads like the Go source it came from: a qualifier is KEPT but joined with TypeAliasDot
// (`...unsafe.Pointer` → `params ꓸꓸꓸunsafeꓸPointer`), the same `pkgꓸType` convention package_info.cs
// already uses for its global usings — which is why os/signal's long-standing `ꓸꓸꓸosꓸSignal` and
// text/template's `ꓸꓸꓸreflectꓸValue` come out byte-identical through this path.
//
// The GO names are preferred over the emitted C# ones: they need no '@' keyword-escape stripping ('@'
// is legal only at identifier START, so `ꓸꓸꓸ@string` is a lex error, CS1002/CS0116), they carry no
// `_package` class suffix, and they undo a Δ collision-rename so go/types' `...Type` reads `ꓸꓸꓸType`
// rather than `ꓸꓸꓸΔType`. Any Go identifier is a legal C# one, and the ellipsis
// prefix means even a C# keyword (`...event`) cannot collide. Types with no such name — a basic type
// (`unsafe.Pointer`), a universe type (`error`), a lifted anonymous struct (internal/fuzz's
// `CorpusEntry`) — fall back to transliterating the emitted C# name.
func (v *Visitor) variadicAliasIdent(elem types.Type, typeName string) string {
	if named, ok := elem.(*types.Named); ok {
		if obj := named.Obj(); obj != nil && obj.Pkg() != nil {
			if obj.Pkg() == v.pkg {
				return obj.Name()
			}

			return obj.Pkg().Name() + TypeAliasDot + obj.Name()
		}
	}

	head, member, qualified := strings.Cut(typeName, ".")

	if !qualified {
		return strings.TrimPrefix(typeName, "@")
	}

	return strings.TrimSuffix(strings.TrimPrefix(head, "@"), PackageSuffix) + TypeAliasDot + member
}

// variadicParamType renders a variadic parameter's C# type, registering the file-local
// `using ꓸꓸꓸT = variadic<…>;` alias whenever one applies. The alias is what keeps a variadic signature
// reading like its Go original (`shapes ...Shape` → `params ꓸꓸꓸShape shapesʗp`); it already backs
// os/signal's `Notify(…, params ꓸꓸꓸosꓸSignal sigʗp)` and internal/fuzz's `ꓸꓸꓸCorpusEntry`.
//
// The pack type is golib's `variadic<T>` (variadicPack.cs), not `Span<T>`: it carries the caller's
// slice when the call spreads one (`f(s...)`), so the callee's `xs` IS that slice, as Go specifies,
// and element writes through it reach the caller. A `Span<T>` tail lost the header and the heap
// prologue's copy dropped those writes (sqlite's TestPreUpdateHook, convertAssign(&dest[i])).
func (v *Visitor) variadicParamType(elem types.Type) string {
	typeName, aliasName, inline := v.variadicElementType(elem)
	spanType := fmt.Sprintf("variadic<%s>", typeName)

	if inline {
		return spanType
	}

	// Two element types transliterating to ONE identifier in a single file would bind it twice
	// (CS1537). Keeping the qualifier makes that rare — a same-package `Shape` and an imported
	// `pkg.Shape` land on distinct `ꓸꓸꓸShape`/`ꓸꓸꓸpkgꓸShape` — but same-NAMED packages still collide
	// (`math/rand` and `crypto/rand` both yield `randꓸRand`). The first claim wins; the loser falls
	// back to the inline form, which is always correct if less readable.
	requiredUsing := fmt.Sprintf("%s = %s", aliasName, spanType)
	aliasPrefix := aliasName + " = "

	for _, existing := range v.requiredUsings.Keys() {
		if existing != requiredUsing && strings.HasPrefix(existing, aliasPrefix) {
			return spanType
		}
	}

	v.addRequiredUsing(requiredUsing)

	return aliasName
}

// callsSkipCountedRuntimeCaller reports whether body calls runtime.Caller or runtime.Callers —
// both take a skip argument the converted implementation satisfies by counting Go-source frames
// on a System.Diagnostics.StackTrace (runtime/managed_impl.cs's captureCallers). That machinery's
// own two frames are hand-marked [MethodImpl(NoInlining)] already (its header names the exact
// risk), but nothing protects the CALLER's side of the chain: a thin one-line forwarder — the
// shape flag.Set's call to its own unexported set is — is exactly what a fully-tiered/Release JIT
// inlines, which silently shifts the frame count by one and the skip-counted call resolves the
// wrong frame (or none: ok=false, the "?:0" shape). Tier-0 (no inlining at all) never triggers
// this, which is why it surfaced only under the tiering A/B's Release+TieredCompilation=0 sweep —
// see docs/phase4/MAILBOX.md, i9, 2026-08-30. FuncForPC itself takes a *pc*, not a skip count, so
// it is not part of this family; nothing else in the runtime frame-walking surface takes a literal
// skip argument the way Caller/Callers do.
func callsSkipCountedRuntimeCaller(info *types.Info, body *ast.BlockStmt) bool {
	if body == nil || info == nil {
		return false
	}

	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if found {
			return false
		}
		sel, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		used, ok := info.Uses[sel.Sel].(*types.Func)
		if !ok || used.Pkg() == nil || used.Pkg().Path() != "runtime" {
			return true
		}
		switch used.Name() {
		case "Caller", "Callers":
			found = true
			return false
		}
		return true
	})
	return found
}

// noInliningPrefix returns the [MethodImpl(NoInlining)] attribute text (with its trailing space,
// ready to prepend to whatever else functionAttributeMarker resolves to) when fnObj is a member
// of v.needsNoInlining — the package-wide closure computeNoInliningClosure computed before any
// file in this package was visited, covering both direct runtime.Caller/Callers callers and the
// thin-forwarder chains that reach them (see callerInliningAnalysis.go; a per-function direct-call
// check alone is NOT sufficient — flag.Set needs the attribute despite never mentioning
// runtime.Caller itself, confirmed by hand-testing before this closure existed). Composes with —
// never replaces — [GoInit]/[GoRecv]: a receiver method that also needs this needs both
// attributes, not one or the other. Registers the attribute's namespace the same way
// visitStructType's InteropServices marker does, only when the file actually emits one.
func (v *Visitor) noInliningPrefix(fnObj types.Object) string {
	if fnObj != nil && v.needsNoInlining[fnObj] {
		v.addRequiredUsing("System.Runtime.CompilerServices")
		return "[MethodImpl(MethodImplOptions.NoInlining)] "
	}
	return ""
}

// litNoInliningPrefix is noInliningPrefix's func-literal counterpart: a closure has no
// types.Object, so it cannot live in v.needsNoInlining and is instead judged directly against its
// own body (literalCallsSkipCountedRuntimeCaller) and, for a closure that itself thinly forwards
// to an already-marked package function, against the same forwarder shape thinForwarderTarget
// already recognizes for declarations — both in callerInliningAnalysis.go — and a closure whose own
// body executes a `go` keeps its frame as that goroutine's creator (executesGoStatement). Every convFuncLit emission
// site writes it through litAttributePrefix (funcLitGoNames.go), in one attribute list with the literal's [GoFunc]
// name, which C#'s lambda-attribute grammar places before everything else, an explicit return type included.
func (v *Visitor) litNoInliningPrefix(funcLit *ast.FuncLit) string {
	needsIt := literalCallsSkipCountedRuntimeCaller(v.info, funcLit) ||
		(funcLit.Body != nil && callsSkipCountedWalker(v.info, funcLit.Body)) ||
		executesGoStatement(funcLit.Body) ||
		// A literal ending in a call through a function value whose target observes its caller (`func(t *testing.T) {
		// check(t, x) }` where check is a t.Helper closure) keeps its frame against the tail call, as a declaration
		// does (markTailCalledObservingValues; the tail-call seat's lever B).
		tailCallsObservingValue(v.info, funcLit.Body, v.needsNoInlining)

	if !needsIt {
		if target := thinForwarderTargetIn(v.info, v.pkg, funcLit.Body, true); target != nil {
			needsIt = v.needsNoInlining[target]
		}
	}

	if needsIt {
		v.addRequiredUsing("System.Runtime.CompilerServices")
		return "[MethodImpl(MethodImplOptions.NoInlining)] "
	}

	return ""
}

// liftSignatureDynamicTypes lifts every anonymous struct or interface type a declaration's results
// and parameters carry, as its own named type in the file, and registers each for the package's
// GoDynamicTypeLift records. The lifted declarations go to v.currentFuncPrefix, which the caller
// places ahead of the function.
func (v *Visitor) liftSignatureDynamicTypes(funcDecl *ast.FuncDecl) {
	// A parameter/result's own anonymous-struct or -interface type is externally significant
	// across function scopes (see liftAtCallBoundary's doc comment) — set for both loops below.
	v.liftAtCallBoundary = true

	// An INLINE constraint carrying methods (`func Show[T interface{ Name() string }]`) lifts like
	// an anonymous parameter interface, before anything in the signature can name it.
	v.indentLevel++
	v.liftTypeParamConstraints(funcDecl.Type.TypeParams, "", nil, funcDecl.Name.Name)
	v.indentLevel--

	// Loop through function results to check if any are structs
	if funcDecl.Type.Results != nil {
		for index, field := range funcDecl.Type.Results.List {
			var fieldName string

			if field.Names == nil {
				fieldName = fmt.Sprintf("R%d", index)
			} else {
				fieldName = field.Names[0].Name
			}

			// Check if the return type is a struct or pointer to a struct
			if structType, exprType := v.extractStructType(field.Type); structType != nil && !v.liftedTypeExists(structType) {
				v.indentLevel++
				v.visitStructType(structType, exprType, fieldName, field.Comment, true, nil)
				v.indentLevel--
			}

			// Check if the return type is an anonymous interface
			if interfaceType, exprType := v.extractInterfaceType(field.Type); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
				v.indentLevel++
				v.visitInterfaceType(interfaceType, exprType, fieldName, field.Comment, true, nil)
				v.indentLevel--
			}

			// A struct inside a FUNC type of the result, `func ret() func() struct{…}` (see liftFuncTypeAnonStructs).
			v.indentLevel++
			v.liftFuncTypeAnonStructs(field.Type, fieldName, nil)
			v.indentLevel--
		}
	}

	// Loop through function parameters to check if any are structs
	if funcDecl.Type.Params != nil {
		for index, field := range funcDecl.Type.Params.List {
			for _, name := range field.Names {
				// Check if the parameter type is a struct or pointer to a struct
				if structType, exprType := v.extractStructType(field.Type); structType != nil && !v.liftedTypeExists(structType) {
					v.indentLevel++
					v.visitStructType(structType, exprType, name.Name, field.Comment, true, nil)
					v.indentLevel--
				}

				// Check if the parameter type is an anonymous interface
				if interfaceType, exprType := v.extractInterfaceType(field.Type); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
					v.indentLevel++
					v.visitInterfaceType(interfaceType, exprType, name.Name, field.Comment, true, nil)
					v.indentLevel--
				}
			}

			// A struct inside a FUNC type of the parameter, `func takes(cb func(struct{…}))` (see
			// liftFuncTypeAnonStructs). Once per field, not per name: the names share one type. An unnamed
			// parameter takes its position, as an unnamed result does.
			paramName := fmt.Sprintf("P%d", index)

			if len(field.Names) > 0 {
				paramName = field.Names[0].Name
			}

			v.indentLevel++
			v.liftFuncTypeAnonStructs(field.Type, paramName, nil)
			v.indentLevel--
		}
	}

	v.liftAtCallBoundary = false
}

// liftTypeParamConstraints lifts each ANONYMOUS inline constraint that carries methods in a type
// parameter list — `[T interface{ Name() string }]`, `[T interface{ ~int; String() string }]` — to a
// named interface, exactly as an anonymous parameter interface is lifted (visitInterfaceType), named
// `<declaration>_<parameter>`. Before this, getGenericDefinition named such a constraint by its Go
// text, and `where T : interface{Name() string}` is a C# syntax cascade that takes the whole package
// down; a NAMED constraint takes the same arms with a name, so lifting is what gives the inline form
// every arm the named form already has. A constraint naming the declaration's own parameters
// (`[T interface{ Less(T) bool }]`) lifts generic over the ones it captures (liftCapturedTypeParams).
// Operator-only type sets (`interface{ ~int | ~string }`) carry no methods and are not lifted: their
// arm lifts operator constraints instead and never names the interface.
//
// owner names a generic TYPE (`Box` for `type Box[T interface{…}]`), which lifts at package level,
// outside any function; a function's lifts are prefixed with its name by visitInterfaceType. A type's
// lift is also registered by DECLARATION (registerConstraintLift): each of its methods reaches the
// constraint as the receiver's own copy, a different object, and a lift that captures a parameter is
// never registered by signature (its `T` means something else in every declaration). A lift that
// captures a parameter is PUBLISHED by declaration instead, under goOwner, the declaration's Go name
// (publishInlineConstraintLift), so another package instantiating it can name the lift too.
func (v *Visitor) liftTypeParamConstraints(typeParams *ast.FieldList, owner string, ownerType *types.Named, goOwner string) {
	if typeParams == nil || len(typeParams.List) == 0 {
		return
	}

	index := 0

	for _, field := range typeParams.List {
		first := index
		index += len(field.Names)
		interfaceType, ok := ast.Unparen(field.Type).(*ast.InterfaceType)

		if !ok || len(field.Names) == 0 || v.liftedTypeExists(interfaceType) {
			continue
		}

		iface, ok := v.info.TypeOf(interfaceType).(*types.Interface)

		if !ok || iface.NumMethods() == 0 {
			continue
		}

		// A constraint equal to another declaration's takes that one's lift (equalInlineConstraints.go).
		if liftName, ok := equalInlineConstraintLift(iface); ok {
			for i := first; i < index; i++ {
				publishInlineConstraintLift(goOwner, i, liftName)
			}

			continue
		}

		// `[A, B interface{…}]` shares one constraint expression, so it lifts once, under the first.
		name := field.Names[0].Name

		if len(owner) > 0 {
			name = owner + "_" + name
		}

		v.pendingConstraintLift = true
		liftName := v.visitInterfaceType(interfaceType, iface, name, nil, true, nil)
		v.confirmShapeWitnessInlineLift(iface, liftName)

		// Every instantiation reads this declared constraint object (inlineConstraintNamed).
		registerConstraintLift(inlineConstraintKey(iface), liftName)

		if ownerType != nil {
			for i := first; i < index; i++ {
				registerConstraintLift(constraintLiftKey(ownerType, i), liftName)
			}
		}

		for i := first; i < index; i++ {
			publishInlineConstraintLift(goOwner, i, liftName)
		}
	}
}

// manualSignatureLiftPrefix answers the lifted-type declarations a MANUAL declaration's signature
// needs, ready to write ahead of its placeholder. A hand-owned body still has Go's signature, and
// the hand-own names an anonymous parameter or result type by the name the converted declaration
// would have lifted it under (`ifaceHash(i interface{ F() })` -> ifaceHash_i). The lift and its
// GoDynamicTypeLift record are what other files and a -tests conversion resolve the type through,
// so returning before them left an unresolved dynamic type wherever the signature was named. The
// function context is set exactly as visitFuncDecl sets it for a converted declaration, so the
// names are the same ones.
func (v *Visitor) manualSignatureLiftPrefix(funcDecl *ast.FuncDecl) string {
	v.inFunction = true
	v.currentFuncDecl = funcDecl
	v.currentFuncName = v.declaredFunctionName(funcDecl)
	v.currentFuncPrefix = &strings.Builder{}

	if fn, ok := v.info.ObjectOf(funcDecl.Name).(*types.Func); ok {
		v.currentFuncSignature = fn.Signature()
	}

	v.liftSignatureDynamicTypes(funcDecl)

	v.inFunction = false
	v.leaveFuncDecl()

	if v.currentFuncPrefix.Len() == 0 {
		return ""
	}

	return v.currentFuncPrefix.String() + v.newline
}

// funcPlaceholderFormat is the ONE definition of the line the converter writes where a
// manualConversionFuncs registration displaces a func body. It is a WITNESS two other places read,
// which is why it lives here beside its emission rather than being spelled three times: the
// registry's source-side guard (manualConversionDestination_test.go) uses it to prove every
// registration displaces something, and layout L3's merge uses it to learn which TARGETS a
// displacement actually happened on — which is what routes a scope-restricted hand-own to the
// folders it belongs in (platformHandOwn.go).
const funcPlaceholderFormat = "// go2cs generated this placeholder — func %s is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])"

// funcPlaceholderLead is the format's fixed prefix, for the readers that scan for the line rather
// than render it. Kept as its own constant rather than derived, and pinned to the format by
// TestFuncPlaceholderLeadMatchesTheFormat so the two cannot drift apart silently.
const funcPlaceholderLead = "// go2cs generated this placeholder — func "

// leaveFuncDecl ends the function context visitFuncDecl opened: nothing converted after the declaration
// is inside it.
func (v *Visitor) leaveFuncDecl() {
	v.currentFuncDecl = nil
	v.currentFuncSignature = nil
	v.funcSignatureIsLiteralSeed = false
}

// declaredFunctionName is the C# name funcDecl is declared under. A method of a func type takes its receiver
// into account (see getMethodName); every other declaration has the name its Go name gives it.
func (v *Visitor) declaredFunctionName(funcDecl *ast.FuncDecl) string {
	fn, _ := v.info.ObjectOf(funcDecl.Name).(*types.Func)

	return getMethodName(fn, funcDecl.Name.Name)
}

// visitFuncDecl emits a function into a builder of its own and then appends it to the file's. The markers
// of a function are filled in once its body is known, and each replacement rewrites the builder it is in:
// in the file's builder, a file of thousands of functions would be copied several times for each of them.
func (v *Visitor) visitFuncDecl(funcDecl *ast.FuncDecl) {
	enclosing := v.outputBuilder
	v.outputBuilder = &strings.Builder{}

	v.emitFuncDecl(funcDecl)

	text := v.outputBuilder.String()
	v.recordUnsizedZeros(funcDecl, text)

	enclosing.WriteString(text)
	v.outputBuilder = enclosing
}

func (v *Visitor) emitFuncDecl(funcDecl *ast.FuncDecl) {
	// A declaration owned by a manual conversion (see manualTypeOperations.go) emits only a
	// marker comment — the package's *_impl.cs supplies the implementation.
	//
	// The comment sink still has to be served, because this return skips BOTH places a converted
	// declaration drains it: the writeDoc below, which flushes the free-floating comments standing
	// AHEAD of the declaration, and the body visit, which flushes the ones INSIDE it. Unserved,
	// neither set is dropped — both are misplaced, since the drain is positional and the next
	// declaration's own writeDoc takes everything positioned before it. So the preceding comments
	// are written here exactly as they would be above a converted declaration, and the ones inside
	// the displaced span are retired: they document a body this file does not contain.
	if v.isManualFuncDecl(funcDecl) {
		// A registered sstring twin must be emitted: a hand-owned body cannot be twinned by the
		// converter, and the published record would promise a canonical delegate nothing declares.
		if fn, ok := v.info.ObjectOf(funcDecl.Name).(*types.Func); ok && len(sstringTwinIndices(fn)) > 0 {
			panic(fmt.Sprintf("@visitFuncDecl - the sstring twin %s is refused: it is hand-owned (DESIGN-sstring-twin-pilot.md §3.1)", sstringTwinKey(fn)))
		}

		// The hand-written method stands in its holder as declared (`partial class <pkg>ᴛ<T>`), which only
		// package_info.cs declares static; the holder is declared as for a converted method, with no forwarder.
		v.suffixMethodHolder(funcDecl)

		v.outputBuilder.WriteString(v.newline)
		v.outputBuilder.WriteString(v.placeFuncDecl(funcDecl, v.manualSignatureLiftPrefix(funcDecl), ""))
		v.writeDoc(nil, funcDecl.Pos())
		v.writeOutput(funcPlaceholderFormat, funcDecl.Name.Name)
		v.outputBuilder.WriteString(v.newline)
		v.discardStandAloneComments(funcDecl.Pos(), funcDecl.End())
		return
	}

	v.inFunction = true
	v.capturedVarCount = nil
	v.tempVarCount = nil
	v.bindingTempNames = nil
	v.tempVarNamesInScope = nil
	v.useUnsafeFunc = false
	v.loopCopyBackStack = nil
	v.continueTargetStack = nil

	// The declarations golibCall consults for this function: a Go name declared anywhere in it that
	// matches a golib intrinsic the body calls gets that call qualified `builtin.<name>`.
	v.setGolibCallScope(funcDecl)

	// Plan which repeated `string(x)` sstring conversions to lift to a single function-scope temp
	// (loop-invariant / repeated-conversion hoisting — see planSStringHoists). Runs after tempVarCount
	// is reset so the temp names are function-scoped, and before the body is emitted so visitBlockStmt
	// and convCallExpr can consult the plan.
	v.planSStringHoists(funcDecl)

	goFunctionName := funcDecl.Name.Name
	csFunctionName := v.declaredFunctionName(funcDecl)

	// A Go function named `_` (blank) is a compile-time-only construct — it is never callable, and
	// a package may declare several. Emitting it literally as a method `_` makes a `_ = expr`
	// discard in its body bind to the method group (CS1656). Give it a unique generated name so
	// `_` remains a discard inside (and multiple blank funcs don't collide). A METHOD named `_` is the same: Go puts it
	// in no method set, two of one type are CS0111, and any one of them breaks every `_ = expr` of the package.
	if goFunctionName == "_" {
		csFunctionName = getGlobalTempVarName("_")
	}

	v.currentFuncDecl = funcDecl
	v.currentFuncName = csFunctionName
	v.currentFuncPrefix = &strings.Builder{}
	v.currentFuncHoists = nil

	// The declaration and its signature name the function being converted, so neither outlives it. A
	// package-level var initializer converted after this function has no enclosing declaration, and its func
	// literal must read no function here rather than this one: left set, the readers that walk
	// currentFuncDecl's body looked for the initializer's locals in this function's body, and the absence
	// proofs among them (only called, never addressed or re-pointed, no local named elem) held vacuously.
	// Registered first, so it runs after every other deferred call of this function.
	defer v.leaveFuncDecl()
	// Every Go method's body is a member of the file's own class (funcDeclClass). A method with a holder
	// takes the suffix form (GlyphMethodSuffix): its body is `<Name>⁔` beside its type, and the Go-named
	// extension method its holder declares is a forwarder package_info.cs carries (recordMethodForwarder).
	// No body is emitted in a holder, so no body reads names against a holder's methods.
	suffixHolder := v.suffixMethodHolder(funcDecl)

	defer v.leaveHolder()

	// The forwarder repeats the body's signature in package_info.cs, outside the package class, where a namespace in
	// view hides a package type of the same name (`this ref sync s` binds `go.sync`, CS0118). Such a type is spelled
	// through its class in the signature (holderHiddenTypes), which the body in the package class reads the same.
	if suffixHolder != "" {
		holderHiddenTypeClasses = v.holderHiddenTypes(funcDecl)
	}

	// Record the Go name of every function literal this declaration encloses (the funcLits half
	// of the file's GoPositionMap record) — from the AST, before any conversion of the body, so
	// the counter is a source-order fact (see positionMapOperations.go).
	v.collectFuncLitNames(funcDecl)
	v.collectMethodValueNames(funcDecl)

	// Tier C: the hoisted string-literal fields this function OWNS (its body holds their first
	// package-wide use) lead the prefix, so they land immediately above the doc comment — ahead of
	// any anonymous type this function's body lifts into the same builder.
	v.writeHoistedLiteralDecls(funcDecl)

	// The //go:cgo_unsafe_args block lift (cgoUnsafeArgsLift.go): a lifted declaration's synthesized
	// block struct joins the prefix here, beneath the hoisted literals, exactly where a function-local
	// anonymous struct would lift; the construction line and the argument rewrite follow below.
	v.currentCgoLift = nil
	v.beginCgoUnsafeArgsLift(funcDecl)

	v.varNames = make(map[*types.Var]string)

	currentFuncType := v.info.ObjectOf(funcDecl.Name).(*types.Func)

	if currentFuncType == nil {
		panic("@visitFuncDecl - Failed to find function \"" + goFunctionName + "\" in the type info")
	}

	signature := currentFuncType.Signature()
	v.currentFuncSignature = signature
	v.currentReturnSignature = signature
	// A real DECLARATION's signature: whatever a package-level literal seeded earlier in this file is
	// superseded, so the parameter-detection predicates apply again.
	v.funcSignatureIsLiteralSeed = false

	// A pointer-core type parameter (`[P *T]`) of a plain function is ERASED — dropped from the
	// emitted generic parameter list, rendered as `ж<T>`, and classified as a pointer everywhere.
	// Every renderer/classifier consults this identity set (see collectErasedTypeParams), so the
	// analyses below (nil-safe params, deref aliases) already see the erased pointers.
	v.erasedTypeParams = collectErasedTypeParams(signature)

	// A type parameter this declaration reads a Go NAME from (`reflect.TypeFor[T]().Name()`) gains a
	// DESCRIPTOR COMPANION type parameter — the erased-alias name cannot travel as attribute cargo
	// through a type argument, which is bound per call. Collected here, beside the erasure set and
	// for the same reason: the declaration, the use inside the body and every call site must read
	// ONE source or the emitted arities disagree. See descriptorCompanion.go.
	v.currentFuncCompanionNames = v.collectDescriptorCompanions(currentFuncType)

	// A type parameter whose zero value this declaration builds, and that an own-package
	// instantiation passes an ARRAY, gains an ARRAY-DIMS COMPANION carrying the length C# cannot
	// keep in the type. One source for the declaration, the body and the call sites, as above. See
	// arrayDimsCompanion.go.
	v.currentFuncArrayDimsNames = v.collectArrayDimsCompanions(currentFuncType)

	// A generic capture-mode method (e.g. atomic.Pointer[T]) is emitted with its heap box
	// AS the receiver (`this ж<T> Ꮡx`) so the receiver's type parameter stays in scope for
	// the field-ref form `Ꮡx.of(Type.ᏑField)`. See packageDirectBoxReceiverMethods.
	directBoxReceiver := packageDirectBoxReceiverMethods != nil && packageDirectBoxReceiverMethods[currentFuncType]

	// Analyze function variables for reassignments and redeclarations (variable shadows).
	v.performVariableAnalysis(funcDecl, signature)
	v.markDiscardedDereferences(funcDecl.Body)

	// Record the untyped consts whose declaration tightens to one basic type, for it and every wrapper-keyed cast site.
	v.performUntypedConstAnalysis(funcDecl)

	// Scope defer/recover to THIS function's own body: a `defer`/`recover` inside a nested
	// function literal (an IIFE or closure) belongs to that literal, not to this function, so it
	// must not force a func() execution context here. (performVariableAnalysis sets hasDefer/
	// hasRecover by walking everything, including nested literals.)
	v.hasDefer, v.hasRecover = v.funcBodyDeferRecover(funcDecl.Body)

	// A function with named return values that also uses defer/recover needs the named
	// returns declared outside the func() wrapper and returned after it (see the field doc on
	// namedReturnDeferMode). Determine that here, before the body is emitted, so visitReturnStmt
	// can route returns through the named result params.
	v.namedReturnDeferMode = false
	v.namedReturnNames = nil

	if funcDecl.Body != nil {
		v.namedReturnDeferMode, v.namedReturnNames = v.detectNamedReturnDefer(signature, v.hasDefer, v.hasRecover)
	}

	// Does this function's defer/recover scope emit as a GoFrame (an inline body in
	// try/catch/finally) rather than as the func((defer, recover) => …) execution context? Decided
	// HERE, before the body is visited, because the body's own `defer` statements register into the
	// frame by name and visitDeferStmt reads this to know that (see goFrameOperations.go).
	useGoFrame := v.goFrameEligible(funcDecl, signature)
	v.inGoFrame = useGoFrame
	v.rangeFuncFrameDecls, v.rangeFuncFrameResults = "", nil
	v.goFrameNamedExit = false
	v.openGoFrames = 0

	// Which of this function's defers are emitted into the frame's finally rather than registered
	// (capability 4). Decided HERE for the same reason the frame form is: visitDeferStmt reads the
	// plan to know whether to emit a registration or a reached-flag, and both the flag declarations
	// and the finally's calls are composed from it after the body has rendered.
	v.loweredDefers = nil
	v.loweredDeferIndex = nil
	v.entryAliasBoxPaths = nil

	// Pointer parameters a func literal repoints keep their box and take no entry alias (see
	// closureRepointedPointerParams). Decided before the body renders, because every value read of
	// such a parameter renders through the box. Only a parameter that would otherwise take the
	// alias: a plain or erased pointer (paramPointerType), and a receiver only when direct-ж.
	v.closureRepointedParams = nil

	for obj := range closureRepointedPointerParams(funcDecl, v.info) {
		if _, isPtr := v.paramPointerType(obj.Type()); !isPtr || v.pointerParamIsLocal(obj) {
			continue
		}

		if signature != nil && signature.Recv() == obj && !directBoxReceiver {
			continue
		}

		if v.closureRepointedParams == nil {
			v.closureRepointedParams = map[types.Object]bool{}
		}

		v.closureRepointedParams[obj] = true
	}

	// A pointer parameter a view may reach is read through its box the same way (arrayViewParams.go): the entry
	// alias would dereference a view, which has no array<E> to answer.
	for _, obj := range v.arrayViewParamsOf(funcDecl, signature) {
		if _, isPtr := v.paramPointerType(obj.Type()); !isPtr || v.pointerParamIsLocal(obj) {
			continue
		}

		if v.closureRepointedParams == nil {
			v.closureRepointedParams = map[types.Object]bool{}
		}

		v.closureRepointedParams[obj] = true
	}

	if useGoFrame {
		v.planDeferFinallyLowering(funcDecl)
	}

	if useGoFrame {
		v.openGoFrames = 1
	}

	// Collect parameter names from the function declaration
	if v.paramNames == nil {
		v.paramNames = hashset.HashSet[string]{}
	} else {
		v.paramNames.Clear()
	}

	// Collect the parameter OBJECTS too, so identIsParameter can distinguish a real parameter from
	// a local that merely SHADOWS a parameter's name (`func f(t *T){ { var t *T; … } }`).
	v.paramObjects = map[types.Object]bool{}

	for _, param := range funcDecl.Type.Params.List {
		for _, name := range param.Names {
			v.paramNames.Add(name.Name)

			if obj := v.info.Defs[name]; obj != nil {
				v.paramObjects[obj] = true
			}
		}
	}

	v.liftSignatureDynamicTypes(funcDecl)

	functionPrefixMarker := fmt.Sprintf(FunctionPrefixMarker, goFunctionName)
	functionAccessMarker := fmt.Sprintf(FunctionAccessMarker, goFunctionName)
	functionUnsafeMarker := fmt.Sprintf(FunctionUnsafeMarker, goFunctionName)
	functionPartialMarker := fmt.Sprintf(FunctionPartialMarker, goFunctionName)
	functionAttributeMarker := fmt.Sprintf(FunctionAttributeMarker, goFunctionName)
	functionParametersMarker := fmt.Sprintf(FunctionParametersMarker, goFunctionName)
	functionExecContextMarker := fmt.Sprintf(FunctionExecContextMarker, goFunctionName)
	functionBlockPrefixMarker := fmt.Sprintf(FunctionBlockPrefixMarker, goFunctionName)
	functionGoNamesMarker := fmt.Sprintf(FunctionGoNamesMarker, goFunctionName)

	functionStart := v.outputBuilder.Len()

	v.outputBuilder.WriteString(v.newline)
	v.outputBuilder.WriteString(functionPrefixMarker)
	v.outputBuilder.WriteString(functionGoNamesMarker)
	v.writePositionSentinel(funcDecl.Pos())
	v.writeDoc(funcDecl.Doc, funcDecl.Pos())

	functionAccess := packageFuncAccess(goFunctionName, funcDecl.Recv == nil)

	// A test-file-declared EXPORTED free function whose signature references an unexported same-
	// package type is downgraded to `internal`: production emits that type internal and is converted
	// independently of (and before) the test files, so a public helper over it is CS0050/CS0051 (Go's
	// `func NewDecimal(uint64) *decimal` in strconv's internal_test.go). Internal is both correct and
	// sufficient regardless of test project model (see signatureReferencesUnexportedProductionType).
	// Methods (Recv != nil) get the identical whole-signature check applied separately, further down
	// (testMethodAccessDowngrade, W3a) — this block only ever fires for a free function, so it stops
	// at that gate rather than duplicating the method path's own gating here.
	if functionAccess == "public" && funcDecl.Recv == nil && v.isTestFileDecl(funcDecl.Pos()) &&
		v.signatureReferencesUnexportedProductionType(signature, v.pkg) {
		functionAccess = "internal"
	}

	isModuleInitializer := false

	if funcDecl.Recv == nil {
		// Go's `main` keeps its own name, like every other Go function. The C# entry point is GENERATED
		// (go2cs-gen's MainEntryGenerator: `static void Main() => MainThread.Run(main);`), which runs it as
		// the main goroutine on a thread with Go's stack headroom (C46, golib MainThread). A Go function
		// that is itself named `Main` is shadowed (getSanitizedFunctionName), so it cannot collide.
		if csFunctionName == "init" {
			isModuleInitializer = true

			// C# module initializer functions should have internal scope
			functionAccess = "internal"

			packageLock.Lock()

			if initFuncCounter > 0 {
				csFunctionName = fmt.Sprintf("init%s%d", ShadowVarMarker, initFuncCounter)
			}

			initFuncCounter++

			packageLock.Unlock()
		}
	}

	blockContext := DefaultBlockStmtContext()
	blockContext.innerPrefix = functionBlockPrefixMarker
	typeParams, constraints := v.getGenericDefinition(currentFuncType.Type())

	// A declaration states its array results' dims as comments go2cs-gen records (emitParamDims, declaration form).
	resultSignature := v.generateResultSignatureDims(signature, true)

	// B′-S0 arm (a) — the R3 ruling (2026-09-02): a ref-return primary declares `ref T` where the
	// Go signature says `*T`. The selection's bare-return precondition guarantees exactly one
	// result of the receiver's own pointer type, so the rewrite is total here; the body's
	// `return v` sites take `return ref v;` in visitReturnStmt, and RecvGenerator's twin restores
	// the ж surface (returning its OWN box — Go's receiver pointer) for every existing consumer.
	v.currentRefReturnPrimary = packageRefReturnPrimaryMethods != nil && packageRefReturnPrimaryMethods[currentFuncType.Origin()]

	if v.currentRefReturnPrimary {
		if pointer, isPointer := types.Unalias(signature.Results().At(0).Type()).(*types.Pointer); isPointer {
			resultSignature = "ref " + v.getCSharpTypeName(pointer.Elem())
		}
	}

	declaredName := csFunctionName

	if suffixHolder != "" {
		declaredName = suffixBodyName(csFunctionName)
	}

	v.writeOutput("%s%s static%s%s %s %s%s(%s)%s%s", functionAttributeMarker, functionAccessMarker, functionUnsafeMarker, functionPartialMarker, resultSignature, declaredName, typeParams, functionParametersMarker, constraints, functionExecContextMarker)

	// The CONVERTED body text (for detecting whether a pointer parameter's deref VALUE alias is
	// actually referenced — a param used only through its box gets no alias; see below). Captured
	// from the output builder across the body visit; the signature written above is excluded.
	bodyText := ""
	bodyCode := "" // bodyText without its comments, for the dead-alias scan

	if funcDecl.Body != nil {
		blockContext.format.useNewLine = len(constraints) > 0

		// In namedReturnDeferMode the func() wrapper is nested inside an extra block body, so
		// the lambda body sits one level deeper. Bump the indent across the body visit so the
		// statements (and the closing `}` that the `);` attaches to) align under `func(…`. The
		// frame form does NOT: its `try` opens on the signature line and its body sits at Go's own
		// indentation (goFrameHead).
		bodyInBlockForm := v.namedReturnDeferMode && !useGoFrame

		if bodyInBlockForm {
			v.indentLevel++
		}

		bodyStart := v.outputBuilder.Len()

		// A COMPILER INTRINSIC emits a no-op instead of its written body — see compilerIntrinsic.go
		// for the shape, the three narrowings and why a no-op is the FAITHFUL emulation rather than a
		// stub. Intercepted here, at the one place a function body is emitted, so the rule cannot be
		// reached by one caller and missed by another.
		if v.isCompilerIntrinsicBody(funcDecl.Body) {
			// The opening brace follows visitBlockStmt's OWN rule rather than a second spelling of
			// it: a constrained generic (`where T : …`) puts the brace on its own line, everything
			// else keeps it on the signature. escapeForHash is `[T comparable]`, so the first cut —
			// which wrote a bare "{" — emitted `escapeForHash<T>(T v){` where every neighbouring
			// function emits `) {`.
			if blockContext.format.useNewLine {
				v.writeOutputLn("")
				v.writeOutputLn("%s{", v.indent(v.indentLevel))
			} else {
				v.writeOutputLn(" {")
			}

			v.indentLevel++
			v.writeOutputLn("// Go COMPILER INTRINSIC: the gc compiler replaces every call, so the written `panic(\"%s\")` body is unreachable by construction and has no CLR counterpart.", compilerIntrinsicMarker)

			if results := signature.Results(); results != nil && results.Len() > 0 {
				v.writeOutputLn("return %s;", v.intrinsicResultExpression(results))
			}

			v.indentLevel--
			v.writeOutput("}")
		} else {
			v.visitBlockStmt(funcDecl.Body, blockContext)
		}

		v.assertNoPendingKeepAlive("func " + funcDecl.Name.Name)
		bodyText = v.outputBuilder.String()[bodyStart:]

		if bodyInBlockForm {
			v.indentLevel--
		}
	}

	signatureOnly := funcDecl.Body == nil

	parameterSignature, receiverAccess := v.generateParametersSignature(signature, true)
	blockPrefix := ""
	// In namedReturnDeferMode this holds the named-return declarations, emitted outside the frame's
	// `try` (see the frame assembly below).
	namedReturnDeclsStr := ""

	// If receiver access is not public, update function access to match
	if len(receiverAccess) > 0 && receiverAccess != "public" {
		functionAccess = receiverAccess
	}

	functionAccess = v.testMethodAccessDowngrade(functionAccess, funcDecl, signature)

	// The parameters that, with no deref alias, keep their Go name (`t`, not `Ꮡt`): the box name is
	// only a mark that a value alias of the same name also exists (owner ruling 2026-10-27, R5). Each
	// pair is the box name every site spelled and the name it becomes (renameUnaliasedPointerParams).
	var goNamedPointerParams [][2]string

	if !signatureOnly {
		resultParameters := &strings.Builder{}
		arrayClones := &strings.Builder{}
		implicitPointers := &strings.Builder{}
		paramHeapBoxes := &strings.Builder{}

		// In namedReturnDeferMode the named-return declarations are emitted OUTSIDE the func()
		// wrapper (so defers/recover mutate them by closure); collect them separately. Otherwise
		// they go into the block prefix inside the wrapper as before.
		namedReturnDecls := &strings.Builder{}

		// In-wrapper `ref var name = ref Ꮡname.Value;` re-aliases for heap-box-backed named
		// results in namedReturnDeferMode (see below) — joined into the block prefix with the
		// parameter deref aliases.
		namedResultAliases := &strings.Builder{}

		if funcDecl.Type.Results != nil && len(funcDecl.Type.Results.List) > 0 {
			resultParams := signature.Results()
			paramIndex := 0

			resultDeclTarget := resultParameters

			if v.namedReturnDeferMode {
				resultDeclTarget = namedReturnDecls
			}

			for _, field := range funcDecl.Type.Results.List {
				names := field.Names

				if len(names) == 0 {
					// Anonymous parameter (no name)
					paramIndex++
				} else {
					for _, ident := range names {
						name := ident.Name

						if isDiscardedVar(name) {
							// In namedReturnDeferMode a BLANK result is still a real slot: return
							// statements write it and the post-wrapper return reads it back, so it
							// must be declared out here alongside the named ones (its generated
							// name comes from namedResultName). Outside that mode the slot never
							// exists — the wrapper returns the tuple directly.
							if v.namedReturnDeferMode {
								blankParam := resultParams.At(paramIndex)

								resultDeclTarget.WriteString(v.newline)
								v.writeString(resultDeclTarget, "%s%s %s = %s;", v.indent(v.indentLevel+1), v.getCSharpTypeName(blankParam.Type()), v.namedResultName(blankParam), v.zeroValueInitializer(blankParam.Type()))
							}

							paramIndex++
							continue
						}

						param := resultParams.At(paramIndex)
						paramName := getSanitizedIdentifier(v.getIdentName(ident))

						// A named result the body never touches needs no local at all — the name
						// still reads off the C# tuple return type. Checked BEFORE the newline is
						// reserved, so the prologue does not keep a blank line where the
						// declaration was. A nil body switches liveness OFF for the two lowerings
						// whose generated code reads the locals (see namedResultNeedsDeclaration).
						livenessBody := funcDecl.Body

						if v.namedReturnDeferMode || useGoFrame {
							livenessBody = nil
						}

						if !v.namedResultNeedsDeclaration(livenessBody, param) {
							paramIndex++
							continue
						}

						resultDeclTarget.WriteString(v.newline)

						// A heap-box-backed named result (routed to shared storage by the
						// capture/escape analyses — see identHasHeapBox) must declare the box
						// its render sites reference (`Ꮡerr`); the plain form leaves it
						// undeclared (CS0103 — internal/poll SendFile's deferred
						// TestHookDidSendFile reading `Ꮡerr.ValueSlot`).
						if v.identHasHeapBox(param, param.Type()) {
							if v.namedReturnDeferMode {
								// The decls sit OUTSIDE the func() wrapper, whose lambda cannot
								// capture a ref local (CS8175): create only the box here; the
								// wrapper re-aliases the value name inside (namedResultAliases),
								// and the final post-defer return reads through the box (see the
								// namedReturnDeferMode close-out below).
								// An unnamed array result takes its storage here, as convertToHeapTypeDecl's array branch
								// gives a local: `heap<array<T>>(out …)` boxes `default(array<T>)`, which has no backing,
								// so every index through the result panicked with length 0 and a window cut over it
								// (door C) threw at the cut. A named array type materializes its own backing. An alias of an
								// unnamed array type (`type A = [8]uint64`) is the unnamed type, so it is unaliased first.
								if arrayType, isArray := types.Unalias(param.Type()).(*types.Array); isArray {
									v.writeString(resultDeclTarget, "%s%s(new array<%s>(%s), out var %s%s);", v.indent(v.indentLevel+1), v.heapIntrinsicName(), v.getCSharpTypeName(arrayType.Elem()), v.arrayZeroValueArgs(fmt.Sprint(arrayType.Len()), arrayType), AddressPrefix, v.boxBaseName(ident))
								} else if zero := v.typeParamZero(param.Type()); zero != "" {
									// A type-parameter result boxes the zero typeParamZero builds (arrayTypeArgZero.go).
									v.writeString(resultDeclTarget, "%s%s(%s, out var %s%s);", v.indent(v.indentLevel+1), v.heapIntrinsicName(), zero, AddressPrefix, v.boxBaseName(ident))
								} else {
									v.writeString(resultDeclTarget, "%sheap<%s>(out var %s%s);", v.indent(v.indentLevel+1), v.getCSharpTypeName(param.Type()), AddressPrefix, v.boxBaseName(ident))
								}
								v.writeString(namedResultAliases, "%s%sref var %s = ref %s%s%s;", v.newline, v.indent(v.indentLevel+1), paramName, AddressPrefix, v.boxBaseName(ident), namedResultBoxAccessor(param.Type()))
							} else {
								v.writeString(resultDeclTarget, "%s%s", v.indent(v.indentLevel+1), v.convertToHeapTypeDecl(ident, true))
							}

							paramIndex++
							continue
						}

						// A result whose Go zero value is not all-bits-zero — a fixed-size array,
						// a promoted-embed struct, a struct carrying a fixed array at any depth —
						// must construct rather than take `default` (see zeroValueInitializer).
						zero := v.namedResultInitializer(param, livenessBody)
						v.writeString(resultDeclTarget, "%s%s %s = %s;", v.indent(v.indentLevel+1), v.getCSharpTypeName(param.Type()), paramName, zero)

						// The CS0219 shape when every reference in the body folded (syscall's
						// darwin nametomib reads `mib` only as an unsafe.Sizeof operand). A naked
						// return, and the lowerings liveness is off for, read it by generated code.
						if zero == "default" && livenessBody != nil && !bodyHasNakedReturn(livenessBody) {
							v.recordConstantInitializedLocal(param)
						}

						paramIndex++
					}
				}
			}
		}

		parameters := getParameters(signature, true)

		// A pointer param whose deref VALUE alias is skipped (dead — see below) still needs the
		// signature rebuilt so it emits as the box `Ꮡ<name>` the body references — but with no alias
		// there is nothing in implicitPointers to trigger that rebuild. This flag forces it.
		skippedDeadPointerAlias := false

		// A ж-box ref-LOWERED pointer param (stage A2, DESIGN-zh-box-reduction §3.4) emits as
		// `ref T <name>` and needs no deref alias at all — the parameter IS the alias — but, like
		// the dead-alias case, nothing lands in implicitPointers to trigger the rebuild.
		hasRefLoweredParams := false

		for i := 0; i < parameters.Len(); i++ {
			param := parameters.At(i)

			// For any array parameters, Go copies the array by value
			// The BODY-side name of a parameter may be shadow-renamed by the analysis (a param
			// sharing an imported package name the function uses — math/big's `rand *rand.Rand`
			// → randΔ1): every alias/clone declared here must use the ANALYZED name or the
			// renamed body uses reference a name that was never declared (CS0103 ×3). The box
			// (`Ꮡrand`) keeps the RAW name, as everywhere else.
			analyzedName := param.Name()

			if renamed, ok := v.varNames[param]; ok && renamed != "" {
				analyzedName = renamed
			}

			// Direct, aliased, AND named array types all clone: a NAMED array's generated wrapper
			// is a struct over the same shared backing, and its strongly-typed Clone() returns the
			// wrapper (an array-typed VALUE RECEIVER — necessarily a named type — is a per-call
			// copy in Go and clones here too). A struct carrying array fields clones the same way
			// (typeNeedsValueClone), through its generated ΔClone().
			//
			// A BLANK or unnamed parameter is skipped: it is emitted with a synthetic name and can
			// never be referenced, so there is nothing for the copy to protect — and the clone line
			// would be written against the EMPTY analyzed name (` = .ΔClone();`, CS1525 ×2 in
			// log/slog's benchmark `Handle(disabledHandler, context.Context, slog.Record)`, whose
			// every parameter is blank). The existing array-typed arm had the same latent hole; no
			// blank array parameter happened to exist in the corpus.
			if analyzedName != "" && analyzedName != "_" && paramNeedsEntryCopy(param.Type()) && (v.paramNeedsHeapBox(param) || !v.genericParamOnlyRead(param, funcDecl.Body, false)) {
				// A heap-boxed array param folds its by-value clone into the box init below
				// (the plain reassignment would reference the pre-rename name — CS0103).
				if !v.paramNeedsHeapBox(param) {
					v.writeString(arrayClones, "%s%s%s = %s%s;", v.newline, v.indent(v.indentLevel+1), getSanitizedIdentifier(analyzedName), getSanitizedIdentifier(analyzedName), valueCloneSuffix(param.Type()))
				}
			}

			// All pointers in Go can be implicitly dereferenced, so setup a "local ref" instance to each.
			// paramPointerType also classifies an ERASED pointer-core type parameter (`p P` under
			// `[P *T]` renders as `ж<T> Ꮡp` — see pointerCoreConstraint), so it takes the same
			// deref-alias and box conventions as a plain pointer parameter.
			if pointerType, ok := v.paramPointerType(param.Type()); ok && !v.pointerParamIsLocal(param) {
				if i == 0 && funcDecl.Recv != nil && !directBoxReceiver {
					// Skip receiver parameter (direct-ж receivers get the deref below, so
					// the box parameter `Ꮡx` resolves to the value `x` in the body).
					continue
				}

				// A Phase-A ref-lowered parameter (ж-box A2): no box exists and no deref alias is
				// emitted — the `ref T <name>` parameter itself is the value alias every body use
				// binds. The signature rebuild below emits the lowered form.
				if v.paramIsRefLowered(param) {
					hasRefLoweredParams = true
					continue
				}

				// An unnamed (`func(*T)`) or blank (`_`) pointer parameter is never referenced in the
				// body, so it gets no deref alias; it is emitted in the signature with a synthetic name
				// and no box (`Ꮡ`) convention. Emitting the deref would produce `ref var  = ref Ꮡ.Value;`.
				if param.Name() == "" || param.Name() == "_" {
					continue
				}

				// A NAMED pointer param whose deref'd VALUE alias is never referenced in the body —
				// every use goes through the box `Ꮡp` (`unsafe.Pointer(p)`, `p == nil`, or passing p
				// as a pointer) — gets no alias either. The alias `ref var p = ref Ꮡp.Value` would be
				// a dead local that DEREFERENCES the box, so a nil argument NREs at function entry even
				// though Go never touches the pointee (syscall's `writeFile(…, overlapped *Overlapped)`
				// called with a nil overlapped, used only as `unsafe.Pointer(overlapped)`). Skipping an
				// unreferenced alias is behavior-preserving and removes the spurious nil deref. The
				// scan errs toward KEEPING the alias — a coincidental match in a field selector — so a
				// genuinely live value alias is never dropped (no CS0103). Comments and string literals
				// are not code: the scan reads the body without them, so `-comments` never changes it,
				// and neither does a plain literal's message spelling the parameter's name (seat #51).
				if bodyCode == "" {
					bodyCode = csharpCodeWithoutCommentsOrLiterals(bodyText)
				}

				// A *unsafe.Pointer parameter is read and written only through the word door, which takes the BOX
				// (unsafePointerWordDoor.go), so its value alias is dead by construction. The alias would dereference a
				// native box over a word at entry, which the reference floor refuses by name (cure S-B1, W4); the scan
				// alone kept it wherever a field selector spelled the name (runtime atomicwb's `.ptr()`).
				// A pointer parameter a func literal repoints takes no alias either, and the form is the
				// same: the literal's `Ꮡp = q` cannot re-alias a ref local, so the body would go on
				// reading the old target (see closureRepointedPointerParams). Every value read already
				// rendered through the box (`Ꮡp.Value`), so the parameter is the variable, Go-named.
				if v.paramReadsThroughBox(param) || isUnsafePointerPointerType(param.Type()) || !bodyReferencesIdentAsValue(bodyCode, getSanitizedIdentifier(analyzedName)) {
					// The param still needs the box rename (`Ꮡ<name>`) the body's uses reference —
					// force the signature rebuild even if this leaves implicitPointers empty.
					skippedDeadPointerAlias = true

					// A defer→finally lowered call is not in the body text this scan reads, so it
					// can still name the alias (`p.handleTransientRelease()`, a `ref Process`
					// method, after a body that reached p only through the box — os's
					// pidfd_linux.go). Record the box path as the live arm below does, so the
					// finally re-roots the call on the box instead of naming an undeclared `p`
					// (CS0103).
					if v.entryAliasBoxPaths == nil {
						v.entryAliasBoxPaths = map[string]string{}
					}

					v.entryAliasBoxPaths[getSanitizedIdentifier(analyzedName)] = fmt.Sprintf("%s%s.%s", AddressPrefix, param.Name(), NilDeferringDerefAccessor)

					// With no alias, nothing needs the mark: the parameter takes its Go name (the
					// ANALYZED one, which a collision rename may have changed). Not for a receiver,
					// which keeps `Ꮡ`, and not for a bodyless declaration, whose implementing part is
					// a hand-owned file that spells the box name.
					if funcDecl.Body != nil && !(i == 0 && funcDecl.Recv != nil) {
						goNamedPointerParams = append(goNamedPointerParams, [2]string{AddressPrefix + param.Name(), getSanitizedIdentifier(analyzedName)})
					}

					continue
				}

				// Every direct-ж pointer entry alias — RECEIVER and PARAMETER alike — is
				// nil-DEFERRING, unconditionally. Go's nil rule does not distinguish the two: a nil
				// `*T` may be passed to a function exactly as it may be the receiver of a method, the
				// body RUNS, and the nil-pointer panic happens only where the body dereferences the
				// pointee. The eager `ref var p = ref Ꮡp.Value;` instead deref'd at ENTRY, so every
				// nil-tolerant body panicked before its guard could run — whether the guard is spelled
				// INLINE (`if b == nil`), DELEGATED through the box (`f.checkValid("chdir")`, which is
				// what asks `f == nil`), or delegated to a CALLEE that takes the pointer and never
				// derefs it (`concurrent.newIndirectNode(nil)`, the whole of `net`'s package-init
				// chain).
				//
				// DerefOrNull binds a NULL ref for a nil box, which is legal to hold and faults on
				// USE, so the panic is deferred to Go's own point rather than discarded: the first
				// field read/write or whole-struct copy raises Go's message, AFTER any side effect the
				// body performed first. That is what makes this unconditional and analysis-FREE — the
				// accessor is faithful whether or not the body guards. The two accessors it replaces
				// were each faithful only under a proof: `.Value` needed "this pointer is never nil"
				// (unprovable — it was simply the default), and the nil-SAFE accessor needed "the body
				// provably guards" (a body analysis whose silent `default(T)` slot was a wrong answer
				// wherever the analysis was wrong). Non-nil pointers are unaffected: DerefOrNull routes
				// them to the same real slot.
				//
				// It subsumes the third accessor this site used to select, too: a REFERENCE-TYPE
				// POINTEE (`*error`, `*[]T`, `*map`, `**T`, `*func`, `*chan`) took `.ValueSlot`,
				// because establishing its entry alias reads the HELD value rather than dereferencing
				// the box (in Go `*(&err)` of a nil `error` yields nil, no panic) and `.Value`'s
				// value-peeking IsNull check fired spuriously on it — tabwriter's `handlePanic(err
				// *error)`. DerefOrNull's own non-nil path IS `.ValueSlot` (its nil test,
				// IsNilStandardPointer, is STRUCTURAL and never peeks at the held value), so it
				// answers that case identically while also surviving a nil BOX, which `.ValueSlot`
				// cannot: reached through a null reference it throws at the alias line. The two
				// selections were mutually exclusive under the retired analysis, which ran FIRST and
				// so kept nil-ability ahead of pointee-kind; type-selecting `.ValueSlot` ahead of an
				// unconditional nil policy would invert that order and hand 9 corpus aliases across 8
				// files (`internal/weak`'s `ptr`, runtime mbitmap's `header`, dwarf's `fixups`, …) a
				// NEW entry-time fault on exactly the nil arguments the base tolerated — the very
				// defect this unification exists to close. `.ValueSlot` remains type-selected
				// everywhere else it belongs (named-result boxes, box-of-pointer LOCALS, `heap()`, the
				// reflection bridge's field paths); it is only at this site — a pointer's ENTRY alias,
				// where nothing can know whether the body dereferences — that the nil-policy accessor
				// is the honest one. See *The THREE deref accessors of ж<T>*.
				derefAccessor := NilDeferringDerefAccessor

				// Record the alias's own source expression. The alias is declared INSIDE the
				// frame's try, so anything emitted into the frame's FINALLY — a defer→finally
				// lowered call — cannot name it and must go through the box instead. Captured
				// here rather than reconstructed later so the two spellings cannot drift.
				if v.entryAliasBoxPaths == nil {
					v.entryAliasBoxPaths = map[string]string{}
				}

				v.entryAliasBoxPaths[getSanitizedIdentifier(analyzedName)] = fmt.Sprintf("%s%s.%s", AddressPrefix, param.Name(), derefAccessor)

				if v.options.preferVarDecl {
					v.writeString(implicitPointers, "%s%sref var %s = ref %s%s.%s;", v.newline, v.indent(v.indentLevel+1), getSanitizedIdentifier(analyzedName), AddressPrefix, param.Name(), derefAccessor)
				} else {
					v.writeString(implicitPointers, "%s%sref %s %s = ref %s%s.%s;", v.newline, v.indent(v.indentLevel+1), convertToCSTypeName(pointerType.Elem().String()), getSanitizedIdentifier(analyzedName), AddressPrefix, param.Name(), derefAccessor)
				}
			}

			// A value parameter marked for an entry-time heap box (a capture-mode/direct-ж
			// method is called on it — see paramNeedsHeapBox): the incoming value arrives as
			// `<name>ʗp` (renamed in the signature) and is boxed here, so body uses read and
			// write the boxed storage — the same storage the callee mutates through the
			// receiver pointer — and convSelectorExpr routes the call through `Ꮡ<name>`. The
			// box keeps the ANALYZED (rendered) name, matching an escaping value local's
			// convention (see convertToHeapTypeDecl / boxBaseName). An ARRAY param folds its
			// Go by-value clone into the box init (its plain clone line above is skipped).
			if v.paramNeedsHeapBox(param) {
				incomingName := getHeapBoxParamName(param)

				if paramNeedsEntryCopy(param.Type()) {
					incomingName += valueCloneSuffix(param.Type())
				}

				// A variadic parameter arrives as a pack; its box holds the slice the prologue makes of it.
				if i == parameters.Len()-1 && signature.Variadic() {
					incomingName += ".slice()"
				}

				if v.options.preferVarDecl {
					v.writeString(paramHeapBoxes, "%s%sref var %s = ref %s(%s, out var %s%s);", v.newline, v.indent(v.indentLevel+1), getSanitizedIdentifier(analyzedName), v.heapIntrinsicName(), incomingName, AddressPrefix, analyzedName)
				} else {
					csTypeName := v.getCSharpTypeName(param.Type())
					v.writeString(paramHeapBoxes, "%s%sref %s %s = ref %s(%s, out %s<%s> %s%s);", v.newline, v.indent(v.indentLevel+1), csTypeName, getSanitizedIdentifier(analyzedName), v.heapIntrinsicName(), incomingName, PointerPrefix, csTypeName, AddressPrefix, analyzedName)
				}
			}

			// Check if parameter is variadic, in this case parameter is a C# params array that needs to be converted to a Go slice<T>
			if i == parameters.Len()-1 && signature.Variadic() {
				// An unnamed or blank variadic parameter is unreferenceable by Go law, so its
				// unpacked local is dead — and emitting it is broken, not merely redundant.
				if variadicParamIsUnreferenceable(param) {
					continue
				}

				// The box above already declares the name, over the same slice.
				if v.paramNeedsHeapBox(param) {
					continue
				}

				useSSlice := v.ssliceEligible[param]
				sliceMethod := "slice"
				sliceType := "slice"

				if useSSlice {
					sliceMethod = "sslice"
					sliceType = "sslice"
				}

				// The body reads the name the variable analysis gave the parameter, which is another one where it is the name of an
				// imported package the function's signature or body uses (`func add(chunks ...chunks.Meta)`: chunksΔ1).
				localName := param.Name()

				if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
					localName = adjusted
				}

				// A pack whose only use is a forward binds the pack itself (see packForwardOnly).
				if v.packForwardOnly[param] {
					if v.options.preferVarDecl {
						v.writeString(resultParameters, "%s%svar %s = %s;", v.newline, v.indent(v.indentLevel+1), getSanitizedIdentifier(localName), getVariadicParamName(param))
					} else {
						v.writeString(resultParameters, "%s%svariadic<%s> %s = %s;", v.newline, v.indent(v.indentLevel+1), v.getCSharpTypeName(param.Type().(*types.Slice).Elem()), getSanitizedIdentifier(localName), getVariadicParamName(param))
					}
				} else if v.options.preferVarDecl {
					v.writeString(resultParameters, "%s%svar %s = %s.%s();", v.newline, v.indent(v.indentLevel+1), getSanitizedIdentifier(localName), getVariadicParamName(param), sliceMethod)
				} else {
					v.writeString(resultParameters, "%s%s%s<%s> %s = %s.%s();", v.newline, v.indent(v.indentLevel+1), sliceType, v.getCSharpTypeName(param.Type().(*types.Slice).Elem()), getSanitizedIdentifier(localName), getVariadicParamName(param), sliceMethod)
				}

			}
		}

		if namedReturnDecls.Len() > 0 {
			namedReturnDeclsStr = namedReturnDecls.String()
		}

		// The prelude's parts are written line after line, and one blank line sets the whole prelude
		// apart from the Go body (the owner's decision 2, docs/PLAN-comment-and-spacing-parity.md E2).
		//
		// A function that calls recover() takes golib's deferred-call mark FIRST, before anything it calls could
		// take it: Go's direct-call rule (recoverForms.go).
		if local, ok := packageRecovererFlagNames[funcDecl]; ok {
			blockPrefix += fmt.Sprintf("%s%svar %s = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?", v.newline, v.indent(v.indentLevel+1), local)
		}

		blockPrefix += resultParameters.String()
		blockPrefix += arrayClones.String()
		blockPrefix += implicitPointers.String()

		// Entry-time heap boxes for capture-mode value params follow the pointer derefs; the
		// signature rebuild below renames each boxed param to its incoming `ʗp` form.
		blockPrefix += paramHeapBoxes.String()

		// The //go:cgo_unsafe_args block: constructed at entry from the parameters, after the boxes and
		// aliases it reads through, and pinned for the libcCall the body makes (cgoUnsafeArgsLift.go).
		if v.currentCgoLift != nil {
			blockPrefix += v.newline + v.indent(v.indentLevel+1) + v.cgoUnsafeArgsBlockPrologue(v.currentCgoLift)
		}

		// In-wrapper value aliases for heap-box-backed named results (namedReturnDeferMode):
		// the box was created outside the wrapper; body statements keep referencing the plain
		// name through this ref alias, exactly like a deref'd pointer parameter.
		blockPrefix += namedResultAliases.String()

		// Go's stack backing store for each qualifying append variable this function declares, at entry, where
		// Go keeps the buffer and its used flag (stackAppendHints.go).
		blockPrefix += v.stackAppendBufferPrologue(funcDecl, v.indentLevel+1)

		if blockPrefix != "" {
			blockPrefix += v.newline
		}

		namelessFuncReceiver := directBoxReceiver && isNamelessFuncReceiver(signature)

		if implicitPointers.Len() > 0 || paramHeapBoxes.Len() > 0 || skippedDeadPointerAlias || hasRefLoweredParams || namelessFuncReceiver || directBoxReceiver && v.pointerParamIsLocal(signature.Recv()) {
			updatedSignature := strings.Builder{}
			dupBlankParams := hasDuplicateBlankParams(parameters) || bodyUsesBlankDiscard(funcDecl)

			for i := 0; i < parameters.Len(); i++ {
				param := parameters.At(i)

				if i == 0 && funcDecl.Recv != nil {
					updatedSignature.WriteString("this ")

					// Get receiver parameter type
					recvTypeName := v.getRefParameterTypeName(param.Type())

					// Method accessibility is the more restrictive of the receiver type and the method's
					// own (Go) name: an unexported method on an exported type stays package-private
					// (internal) -- otherwise a public method returning that method's own unexported
					// types is CS0050 (inconsistent accessibility). A PUBLICIZED unexported receiver
					// type is emitted `public`, so its exported methods count as public here.
					if (receiverTypeAccess(param.Type(), recvTypeName) == "public" || receiverTypeIsPublicized(param.Type())) && getGoAccess(goFunctionName) == "public" {
						functionAccess = "public"
					} else {
						functionAccess = "internal"
					}

					// This rebuild path recomputes functionAccess from scratch (see the identical
					// comment above it), so it needs the same W3a downgrade the normal path gets —
					// otherwise a test method whose signature happens to need pointer/heap-box
					// rebuilding would silently lose the downgrade the normal path already applied.
					functionAccess = v.testMethodAccessDowngrade(functionAccess, funcDecl, signature)

					if directBoxReceiver {
						// Direct-ж: emit the box itself (`ж<Box<T>> Ꮡb`) as the receiver. The
						// deref `ref var b = ref Ꮡb.Value;` is emitted above so the body's value
						// references still read as `b`, while `&b.field` uses the box `Ꮡb`.
						updatedSignature.WriteString(v.getCSharpTypeName(param.Type()))
						updatedSignature.WriteRune(' ')

						// A receiver whose own address is taken arrives under the `ʗp` name and is boxed at entry,
						// like a heap-boxed value parameter (see addressTakenPointerParams).
						if namelessFuncReceiver && dupBlankParams {
							updatedSignature.WriteString("_Δp0")
						} else if namelessFuncReceiver {
							updatedSignature.WriteRune('_')
						} else if v.pointerParamIsBoxedLocal(param) {
							updatedSignature.WriteString(getHeapBoxParamName(param))
						} else if v.pointerParamIsLocal(param) {
							receiverName := param.Name()

							if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
								receiverName = adjusted
							}

							updatedSignature.WriteString(getSanitizedIdentifier(receiverName))
						} else {
							updatedSignature.WriteString(AddressPrefix + param.Name())
						}
					} else {
						updatedSignature.WriteString(recvTypeName)
						updatedSignature.WriteRune(' ')

						recvParamName := param.Name()

						// A BLANK receiver keeps the literal `_` only when the body has no
						// `_ = …` discard — a parameter named `_` hijacks C# discards
						// (encoding/binary's bounds-check hints, CS0029 ×12).
						if recvParamName == "" || recvParamName == "_" {
							if dupBlankParams {
								recvParamName = fmt.Sprintf("_Δp%d", i)
							} else {
								recvParamName = "_"
							}
						} else if v.paramNeedsHeapBox(param) {
							// A heap-boxed VALUE receiver arrives under the `ʗp` name; the
							// preamble re-declares the analyzed name as the boxed ref alias
							// (see markAddressTakenBoxedReceiver). The receiver's C# TYPE is
							// unchanged, so the extension method's public surface — the
							// value-receiver form Go's method set requires — is preserved;
							// the box is an implementation detail of the body.
							updatedSignature.WriteString(getHeapBoxParamName(param))
							continue
						} else if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
							// A shadow-renamed receiver emits its renamed name, as a parameter does
							// (see generateParametersSignature's receiver arm).
							recvParamName = adjusted
						}

						updatedSignature.WriteString(getSanitizedIdentifier(recvParamName))
					}

					continue
				}

				if i > 0 {
					updatedSignature.WriteString(", ")
				}

				if i == parameters.Len()-1 && signature.Variadic() {
					updatedSignature.WriteString("params ")

					// If parameter is a slice, convert it to a Span
					if sliceType, ok := param.Type().(*types.Slice); ok {
						updatedSignature.WriteString(v.variadicParamType(sliceType.Elem()))
					} else {
						updatedSignature.WriteString("object[]")
					}

					// Variadic parameters are passed as C# param arrays, so we use a temporary
					// parameter name that will be later converted to a Go slice<T>
					updatedSignature.WriteRune(' ')
					updatedSignature.WriteString(getVariadicParamName(param))
				} else {
					// A Phase-A ref-lowered pointer parameter (ж-box A2) — `ref T <name>`, the
					// §3.4 signature: the parameter is the callee-side alias, under the ANALYZED
					// value name so every body use binds (shadow renames included). No box name
					// exists; the classifier guarantees no body use needs one (D1/D1′/D2 only).
					if v.paramIsRefLowered(param) {
						loweredPointerType, _ := v.paramPointerType(param.Type())
						loweredParamName := param.Name()

						if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
							loweredParamName = adjusted
						}

						updatedSignature.WriteString("ref ")
						updatedSignature.WriteString(v.getCSharpTypeName(loweredPointerType.Elem()))
						updatedSignature.WriteRune(' ')
						updatedSignature.WriteString(getSanitizedIdentifier(loweredParamName))
						continue
					}

					// The fixed-size-array dimension carrier, as in generateParametersSignature —
					// and this path is the one a `*[N]T` parameter always takes, because HAVING a
					// pointer parameter is what triggers the rebuild. So the pointee dims of
					// net/rpc's every reply argument could only ever be stamped here.
					updatedSignature.WriteString(emitParamDims(param.Type(), true))

					updatedSignature.WriteString(v.getCSharpTypeName(param.Type()))
					updatedSignature.WriteRune(' ')

					if _, ok := v.paramPointerType(param.Type()); ok && !v.pointerParamIsLocal(param) {
						// An unnamed or blank (`_`) pointer param is never referenced (no deref alias
						// above), so emit a plain name without the box `Ꮡ` convention — synthesized
						// unique only when blanks would collide (else a lone `_` is kept).
						if param.Name() == "" || param.Name() == "_" {
							if dupBlankParams {
								updatedSignature.WriteString(fmt.Sprintf("_Δp%d", i))
							} else {
								updatedSignature.WriteString("_")
							}
						} else {
							updatedSignature.WriteString(AddressPrefix)
							updatedSignature.WriteString(param.Name())
						}
					} else if param.Name() == "" || param.Name() == "_" {
						// Unnamed or blank (`_`) non-pointer param — keep a lone `_`, but synthesize a
						// unique placeholder when blanks would collide (Go allows repeated blank params;
						// C# forbids duplicate parameter names — CS0100).
						if dupBlankParams {
							updatedSignature.WriteString(fmt.Sprintf("_Δp%d", i))
						} else {
							updatedSignature.WriteString("_")
						}
					} else if v.paramNeedsHeapBox(param) {
						// A heap-boxed value parameter arrives under the `ʗp` name; the parameter
						// preamble re-declares the analyzed name as the boxed ref alias.
						updatedSignature.WriteString(getHeapBoxParamName(param))
					} else {
						// A shadow-renamed value parameter must emit its renamed name so the declaration
						// matches its usages (see generateParametersSignature) — this rebuilt-signature
						// path is taken for a function that ALSO has a pointer param (crypto/rsa's
						// `EncryptOAEP(hash hash.Hash, …, *PublicKey)`, where `hash` shadows the `hash`
						// package → `hashΔ1`), so it bypassed the generateParametersSignature lookup and
						// left the decl raw (`hash.Hash hash`) while its uses were `hashΔ1` (CS0103).
						paramName := param.Name()

						if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
							paramName = adjusted
						}

						updatedSignature.WriteString(getSanitizedIdentifier(paramName))
					}
				}
			}

			parameterSignature = updatedSignature.String()
		}
	}

	// Replace function markers. A suffix-form body is internal: the forwarder carries the method's own access.
	if suffixHolder != "" {
		v.replaceMarker(functionAccessMarker, "internal")
	} else {
		v.replaceMarker(functionAccessMarker, functionAccess)
	}

	if v.useUnsafeFunc {
		v.replaceMarker(functionUnsafeMarker, " unsafe")
		usesUnsafeCode = true
	} else {
		v.replaceMarker(functionUnsafeMarker, "")
	}

	// A bodyless func carrying `//go:linkname localName otherPkg.func` PULLS another package's
	// (often unexported) function by symbol — golang.org/x/sys/windows's LazyDLL/LazyProc reach
	// syscall.loadlibrary/loadsystemlibrary/getprocaddress this way. Route it: emit a forwarder body
	// that calls the target, instead of a throwing partial stub. Detected here so the `partial`
	// modifier is dropped (it now has a body); the body is written at the signatureOnly branch below.
	linknameAlias, linknameFunc, hasLinknameForward := "", "", false

	// The mirror image: a bodyless func under a one-arg `//go:linkname <thisFunc>` handle whose body
	// ANOTHER package PUSHES in (runtime/mgc.go pushes unique.runtime_registerUniqueMapCleanup). It
	// resolves to a forwarder to the pushing definition, or — when the pushed body is runtime
	// machinery the managed model cannot run — to a stub that panics naming the pair.
	linknamePanic := ""

	// A forwardable assembly block may also drop a trailing target result or bridge a parameter; a
	// linkname forward never does, so this stays zero for one.
	var asmForwardPlan asmForward

	if funcDecl.Body == nil {
		if linknameAlias, linknameFunc, hasLinknameForward = v.funcLinknameForward(funcDecl); !hasLinknameForward {
			linknameAlias, linknameFunc, linknamePanic, hasLinknameForward = v.funcLinknamePush(funcDecl)
		}

		// A name that a published module reaches, which a hand-owned body answers or .NET cannot (linknamePulls.go).
		if !hasLinknameForward {
			linknameAlias, linknameFunc, linknamePanic, hasLinknameForward = v.funcLinknamePull(funcDecl)

			if linknamePanic != "" {
				v.reportRefusedLinkname(funcDecl, linknamePanic)
			}
		}

		// A forwardable assembly block (asmTrampolines.go) is the same frame-compatible shape as a
		// linkname pull, so it takes the same forwarder.
		if !hasLinknameForward {
			linknameAlias, linknameFunc, asmForwardPlan, hasLinknameForward = v.funcAsmTrampolineForward(funcDecl)
		}

		// Assembly with real machine code that golib answers with a managed body (asmForwardBodies.go).
		if !hasLinknameForward {
			linknameAlias, linknameFunc, hasLinknameForward = v.funcAsmBodyForward(funcDecl)
		}
	}

	// A nil body means the Go function is implemented externally (assembly or cgo):
	// emit a `partial` declaration. Its implementation is supplied either by a
	// hand-written companion (e.g. sync/atomic's doc_impl.cs) or, when none exists, by
	// the PartialStubGenerator (go2cs-gen), which emits a throwing default so the code
	// still compiles.
	//
	// A method that takes the no-inline mark (the runtime.Caller closure, see noInliningPrefix) and
	// HAS a body is emitted as a partial method's IMPLEMENTING part instead: the word `partial`
	// stands where the `[MethodImpl(MethodImplOptions.NoInlining)]` prefix stood, and go2cs-gen's
	// NoInliningPartialGenerator writes the declaring part carrying the attribute, which C# merges
	// into the one compiled method (owner ruling 2026-10-06, docs/PLAN-marker-comment-parity.md
	// section 10). A bodyless declaration above is already the declaring part, so it keeps the
	// attribute itself, as do lambdas and local functions (litNoInliningPrefix), which cannot be partial.
	// An init keeps the attribute too (ruled 2026-10-06): it is a module initializer, and C# runs those
	// in declaration order, which for a partial method is its DECLARING part's -- a generated file that
	// sorts after every source file -- so a marked init would run after the package's other inits. The
	// runtime package's own inits are written below as never-called methods with no attribute at all.
	runtimeBootstrapInit := isModuleInitializer && v.pkg.Path() == "runtime"
	noInliningPartial := false

	// A linkname or assembly-trampoline FORWARDER is not a Go frame: Go binds the name to the target's
	// symbol (or JMPs to it), so the puller never appears on a stack. It is emitted as a partial method's
	// IMPLEMENTING part marked `/*linkname*/`, and go2cs-gen's NoInliningPartialGenerator writes the
	// declaring part carrying [StackTraceHidden] instead of the no-inline mark, so runtime.Callers
	// (managed_impl.cs, isGoSourceFrame) and Exception.StackTrace skip it (docs/PLAN-marker-comment-parity.md,
	// section 11, owner ruling (b') 2026-10-08). The marker, never Go's own //go:linkname line, is the signal:
	// that line also stands above BODIED functions that are no-inline carriers (runtime's mutexevent).
	linknameForwarder := hasLinknameForward && linknamePanic == ""

	if funcDecl.Body == nil && !hasLinknameForward {
		v.replaceMarker(functionPartialMarker, " partial")
	} else if linknameForwarder {
		// One generated declaring part carries one of the two marks, so a forwarder that also needs the
		// no-inline mark has no spelling; none does (census 2026-10-08, 0 of 55).
		if fnObj := v.info.ObjectOf(funcDecl.Name); fnObj != nil && v.needsNoInlining[fnObj] {
			panic(fmt.Sprintf("@visitFuncDecl - the linkname forwarder %s also needs the no-inline mark, which its generated declaring part cannot carry beside [StackTraceHidden] (docs/PLAN-marker-comment-parity.md, section 11)", funcDecl.Name.Name))
		}

		v.replaceMarker(functionPartialMarker, " partial")
	} else if fnObj := v.info.ObjectOf(funcDecl.Name); fnObj != nil && v.needsNoInlining[fnObj] && !isModuleInitializer {
		noInliningPartial = true
		v.replaceMarker(functionPartialMarker, " partial")
	} else {
		v.replaceMarker(functionPartialMarker, "")
	}

	// The attribute prefix for every arm below: empty when the mark rides the generated declaring part.
	// noInliningPrefix registers `using System.Runtime.CompilerServices` only when it is called, so a
	// partial carrier's file imports the namespace only if something else in it writes a name from it
	// (the owner's 2026-11-04 ask, seen in the Tour's Channels lesson: an unused using in every such file).
	// The runtime's bootstrap inits are emitted without their attribute line (see the GoInit arm below), so they
	// write no attribute either.
	noInliningAttribute := ""

	if !noInliningPartial && !runtimeBootstrapInit {
		noInliningAttribute = v.noInliningPrefix(v.info.ObjectOf(funcDecl.Name))
	}

	// An sstring TWIN (sstringTwinOperations.go): this declaration is the member that carries the
	// Go body, each registered parameter typed sstring and no mark: go2cs-gen's StrGenerator selects
	// it by its sstring parameter (docs/PLAN-marker-comment-parity.md, 5.7) and emits its companions
	// (the @string forwarder, and a package-level twin's canonical value delegate), so the visible
	// file keeps one method per Go function.
	twinFunc, _ := v.info.ObjectOf(funcDecl.Name).(*types.Func)

	declaredParameters := parameterSignature

	if twinIndices := sstringTwinIndices(twinFunc); len(twinIndices) > 0 {
		v.validateSStringTwin(funcDecl, twinFunc, twinIndices)
		declaredParameters = sstringTwinSignature(sstringTwinKey(twinFunc), parameterSignature, twinIndices, funcDecl.Recv != nil)
	}

	// A suffix-form body is a plain static whose first parameter is the receiver, marked where `this` stood; its
	// forwarder keeps the method's declaration as it was, `this` included, so every caller, interface adapter and
	// generator reading the holder's extension methods binds it unchanged. An sstring twin's forwarder keeps the
	// twin's parameter list, so StrGenerator mints the @string companion beside it in the holder as before.
	if suffixHolder != "" {
		v.replaceMarker(functionParametersMarker, "/*this*/ "+strings.TrimPrefix(declaredParameters, "this "))

		// A hand-owned file's methods keep their hand-written extension methods (its `.cs.auto` review sibling shows
		// the body the converter would write), so no forwarder is recorded for them.
		if !v.manualConversion {
			v.recordMethodForwarder(funcDecl, suffixHolder, functionAccess, v.useUnsafeFunc, resultSignature, csFunctionName, typeParams, declaredParameters, constraints)
		}
	} else {
		v.replaceMarker(functionParametersMarker, declaredParameters)
	}

	// The forwarder's marker, the first token of its declaration line (see linknameForwarder above).
	forwarderPrefix := ""

	if linknameForwarder {
		forwarderPrefix = linknameMarker + " "
	}

	if isModuleInitializer {
		// The `runtime` package's own init functions are Go's runtime SELF-BOOTSTRAP (arena
		// sizing checks, GC/proc setup): in real Go they run only after the assembly bootstrap
		// (osinit/schedinit) has populated globals like physPageSize. Converted code has no such
		// bootstrap — .NET is the runtime — so running them as module initializers executes
		// self-checks against zero-valued stub globals (arena's `% physPageSize` divides by
		// zero at assembly load, before Main). The faithful conversion of the Go runtime
		// bootstrap is to not run it: emit them as plain (never-called) methods.
		if runtimeBootstrapInit {
			v.replaceMarker(functionAttributeMarker, "/* [GoInit] runtime bootstrap init - not run; .NET is the runtime */ ")
		} else if packageEmitsInitChain && !v.isTestFileDecl(funcDecl.Pos()) {
			// Outside the standard library the package's ᴛᴛinit calls its init functions, after its
			// variables (packageInitChain.go), so they are plain methods.
			v.replaceMarker(functionAttributeMarker, forwarderPrefix+noInliningAttribute)
		} else {
			v.replaceMarker(functionAttributeMarker, forwarderPrefix+noInliningAttribute+"[GoInit] ")
		}
	} else {
		// A Go pointer receiver is emitted `this ref T` (getRefParameterTypeName) and carries no
		// mark: golib's method-set readers, RecvGenerator and TypeGenerator all read an unmarked
		// by-ref receiver as a POINTER-set method (docs/PLAN-marker-comment-parity.md, 5.1). Only a
		// generated forwarder that is VALUE-set while by-ref is marked, [GoCopyBound].
		// A function or method whose Go name starts with Δ keeps it for golib in a [GoName] stamp.
		attributes := forwarderPrefix + goNameAttr(goFunctionName, csFunctionName) + noInliningAttribute

		// An EXPORTED generic that reaches a type-only sink gains the arity-2 ARRAY-DIMS OVERLOAD beside the
		// arity every consumer already binds, which now forwards `ᴀnone` (arrayDimsCompanion.go). The overload
		// is generated support surface (docs/PublicSurface.md tier 2), hidden from completion; the record
		// tells a consumer in another assembly that it exists.
		if funcDecl.Recv == nil && suffixHolder == "" && v.arrayDimsCompanionOverloaded(currentFuncType) {
			forwarder := v.arrayDimsOverloadForwarder(functionAccess, v.useUnsafeFunc, resultSignature, declaredName, typeParams, declaredParameters, constraints)
			attributes = goNameAttr(goFunctionName, csFunctionName) + forwarder + v.newline + v.indent(v.indentLevel) + "[" + methodHolderAttributes + "] " + attributes

			if !v.isTestFileDecl(funcDecl.Pos()) {
				publishArrayDimsCompanions(currentFuncType.Name(), v.arrayDimsCompanionParams(currentFuncType))
			}
		}

		v.replaceMarker(functionAttributeMarker, attributes)
	}

	var funcExecutionContext string

	if useGoFrame {
		// The frame form has no wrapper to assemble: the body is the method's own `try` block, so
		// all that goes here is the frame declaration and the `try` the body's `{` attaches to.
		// Named results are declared ahead of it for the same reason they were declared ahead of
		// the wrapper — deferred code mutates them and the exit reads them back afterwards.
		funcExecutionContext = v.goFrameHead(v.indentLevel, namedReturnDeclsStr+v.rangeFuncFrameDecls)
	} else {
		funcExecutionContext = ""
	}

	v.replaceMarker(functionExecContextMarker, funcExecutionContext)
	v.replaceMarker(functionBlockPrefixMarker, blockPrefix)

	if v.currentFuncPrefix.Len() > 0 {
		v.currentFuncPrefix.WriteString(v.newline)
	}

	hoisted := ""

	if v.currentFuncHoists != nil && v.currentFuncHoists.Len() > 0 {
		hoisted = v.currentFuncHoists.String() + v.newline
	}

	v.replaceMarker(functionPrefixMarker, v.placeFuncDecl(funcDecl, v.currentFuncPrefix.String(), hoisted))
	v.currentFuncHoists = nil

	if useGoFrame {
		// Close the frame, on the line of the try block's closing brace: the catch that parks a
		// panic where recover() can read it, the finally that drains the defers on every exit path,
		// the named-result exit, and the method's own closing brace.
		//
		// The catch arm of a value-returning function ends with Go's zero results. A panic a
		// deferred call RECOVERED leaves the function returning those (Go's rule), and one no
		// deferred call recovered never reaches the return at all — Run() re-throws it from the
		// finally, which overrides the pending return. It is also what keeps the method's endpoint
		// unreachable, so a value-returning function needs nothing after the try statement.
		catchReturn := ""

		if signature.Results().Len() > 0 && !v.namedReturnDeferMode {
			catchReturn = v.rangeFuncCatchReturn()
		}

		savedIndent := v.indentLevel
		v.indentLevel = 0

		if v.namedReturnDeferMode {
			// The named-result exit (§4.4). Go assigns the result params, runs the deferred calls,
			// and only then returns — which a `finally` cannot do to a value a `return` has already
			// evaluated. So the results were declared before the try, every `return` inside it left
			// through a goto (which runs the finally exactly as a return would), and the read
			// happens out here. A heap-box-backed result's value alias lives inside the try, so the
			// read goes through the box (`Ꮡerr.ValueSlot`).
			returnNames := v.namedReturnBoxReadNames(signature, v.namedReturnNames)
			returnExpr := strings.Join(returnNames, ", ")

			if len(returnNames) > 1 {
				returnExpr = "(" + returnExpr + ")"
			}

			// The label exists only if something jumps to it: a body that simply falls off the end
			// reaches this return anyway, and an unreferenced label is a warning worth not emitting.
			exitLabel := ""

			if v.goFrameNamedExit {
				exitLabel = v.goFrameExitLabel() + ": "
			}

			v.writeOutputLn("%s %sreturn %s; }", v.goFrameTail(savedIndent, catchReturn, deferEpilogueEndPos(funcDecl.Body)), exitLabel, returnExpr)
		} else {
			v.writeOutputLn("%s }", v.goFrameTail(savedIndent, catchReturn, deferEpilogueEndPos(funcDecl.Body)))
		}

		v.indentLevel = savedIndent
	} else if signatureOnly {
		if linknamePanic != "" {
			// Cross-package //go:linkname push the managed model cannot honor — announce the pair.
			v.writeLinknamePanicStub(linknamePanic)
		} else if hasLinknameForward {
			// Cross-package //go:linkname pull or push — emit a forwarder body calling the target.
			v.writeLinknameForwarder(signature, linknameAlias, linknameFunc, asmForwardPlan)
		} else {
			// Bodyless (assembly/cgo) function: emit a `partial` declaration; the body is
			// supplied by a hand-written companion or the PartialStubGenerator. Outside GOROOT
			// nothing supplies one, so the conversion names the stub (asmForwardBodies.go).
			v.writeOutputLn(";")
			v.reportAsmStub(funcDecl)
		}
	} else {
		v.outputBuilder.WriteString(v.newline)
	}

	// The function's own text is complete: give each unaliased pointer parameter its Go name there.
	v.renameUnaliasedPointerParams(functionGoNamesMarker, goNamedPointerParams)

	// A function Go writes on one line is one line here too, when its body is one statement (class K2).
	v.lastDeclShape = v.collapseOneLineFunc(funcDecl, functionStart)

	// The phantom dims structs this declaration's call sites pass to its array-dims companions, each
	// declared once per package, after the first function that needs it (arrayDimsCompanion.go).
	if dimsTypes := v.arrayDimsTypeDeclarations(currentFuncType); dimsTypes != "" {
		v.outputBuilder.WriteString(dimsTypes)
		v.outputBuilder.WriteString(v.newline)
	}

	v.inFunction = false
	v.inGoFrame = false
	v.rangeFuncFrameDecls, v.rangeFuncFrameResults = "", nil
	v.openGoFrames = 0
}

// identIsParameter checks if the given identifier is a parameter in the current function.
func (v *Visitor) identIsParameter(ident *ast.Ident) bool {
	if v.paramNames == nil || !v.paramNames.Contains(ident.Name) {
		return false
	}

	// The name matches a parameter, but a local can SHADOW a parameter of the same name. Only the
	// actual parameter object gets the deref-aliased box treatment (`Ꮡp`); a shadowing local that is
	// already a pointer (`ж<T> tΔ2`) must keep its plain form, not get a spurious `&` (CS0103 on the
	// undefined `ᏑtΔ2`). Verify the resolved object is genuinely a parameter; fall back to the name
	// match when it cannot be resolved.
	if obj := v.info.ObjectOf(ident); obj != nil && v.paramObjects != nil {
		// A pointer parameter whose own address is taken is declared as a heap-boxed local and renders as one
		// (see addressTakenPointerParams).
		return v.paramObjects[obj] && !v.pointerParamIsLocal(obj)
	}

	return true
}

// isDerefdPointerParamIdent reports whether ident resolves to a non-blank pointer (`*T`) PARAMETER
// — one that is emitted as a deref alias `ref var p = ref Ꮡp.Value` over its box `Ꮡp`. A pointer
// LOCAL (which already holds the box directly) and an unsafe.Pointer param are excluded. Used both
// to drive the box (`Ꮡp`) form in `==`/`!=` comparisons and to gate the nil-safe deref accessor.
func (v *Visitor) isDerefdPointerParamIdent(ident *ast.Ident) bool {
	if ident == nil || ident.Name == "" || ident.Name == "_" || !v.identIsParameter(ident) {
		return false
	}

	identType := v.getIdentType(ident)

	if identType == nil {
		return false
	}

	// The same test the declaration applies (paramPointerType): a plain `*T` parameter, or an
	// ERASED pointer-core type parameter (`p P` under `[P *T]`), whose box drives `==`/`!=`
	// comparisons and the nil-safe accessor gate. A NAMED pointer type (`type Features *flagSet`)
	// is not one: its parameter is the generated wrapper itself, declared without a box or alias.
	_, isPtr := v.paramPointerType(identType)
	return isPtr
}

// bodyReferencesIdentAsValue reports whether name appears in the CONVERTED body text as a
// STANDALONE identifier — not as a substring of a larger identifier and, decisively, not as the
// suffix of its own box form `Ꮡname` (the address marker Ꮡ is a Unicode LETTER, so a preceding
// letter excludes the box occurrence). Used to decide whether a pointer parameter's deref VALUE
// alias (`ref var name = ref Ꮡparam.Value`) is live: every box/`unsafe.Pointer`/`== nil`/pass-as-
// pointer use renders through `Ꮡparam`, so a param touched only through its box leaves name absent
// and its alias is a dead local. A real value use always emits name as an identifier, so it always
// matches — the boundary test only ever ADDS spurious matches (a field selector `x.name`, a string,
// a comment), which keep the alias, so a genuinely live alias is never dropped.
//
// ⚠ Keeping a DEAD alias is not free, which is why the one spurious match that is both systematic
// and namable is excluded: a C# NAMED-ARGUMENT LABEL (see isNamedArgumentLabel). The alias
// dereferences the box, so a dead one turns a legitimately nil argument into an entry-time
// NilPointerDereference the Go never performs.
// csharpCodeWithoutComments returns text with each C# comment replaced by one space. It lexes the
// literals the converter emits, so a `//` or `/*` inside one is code: regular and interpolated strings
// ("…", backslash escapes), verbatim strings (@"…", $@"…", @$"…", doubled-quote escapes), raw strings
// ("""…""", closed by as many quotes as opened them) and character literals.
func csharpCodeWithoutComments(text string) string {
	return csharpCode(text, false)
}

// csharpCodeWithoutCommentsOrLiterals is csharpCodeWithoutComments with every string and character literal's
// contents removed too (`""`, `”` stand in for them): a literal's words are never code, and under plain literals
// (seat #51) a message spells words a hoisted field's name had hidden. An interpolated string ($"…", $@"…", @$"…")
// keeps its contents, whose holes are code.
func csharpCodeWithoutCommentsOrLiterals(text string) string {
	return csharpCode(text, true)
}

func csharpCode(text string, blankLiterals bool) string {
	var code strings.Builder

	for index := 0; index < len(text); {
		remaining := text[index:]
		end := index + 1

		switch {
		case strings.HasPrefix(remaining, "//"):
			if newline := strings.IndexByte(remaining, '\n'); newline >= 0 {
				index += newline
			} else {
				index = len(text)
			}

			code.WriteByte(' ')
			continue
		case strings.HasPrefix(remaining, "/*"):
			if close := strings.Index(remaining[2:], "*/"); close >= 0 {
				index += 2 + close + 2
			} else {
				index = len(text)
			}

			code.WriteByte(' ')
			continue
		case strings.HasPrefix(remaining, `"""`):
			quotes := len(remaining) - len(strings.TrimLeft(remaining, `"`))

			if close := strings.Index(remaining[quotes:], strings.Repeat(`"`, quotes)); close >= 0 {
				end = index + quotes + close + quotes
			} else {
				end = len(text)
			}
		case strings.HasPrefix(remaining, `@"`), strings.HasPrefix(remaining, `$@"`), strings.HasPrefix(remaining, `@$"`):
			end = index + strings.IndexByte(remaining, '"') + 1

			for end < len(text) {
				if text[end] == '"' {
					if end+1 < len(text) && text[end+1] == '"' {
						end += 2
						continue
					}

					end++
					break
				}

				end++
			}
		case remaining[0] == '"' || remaining[0] == '\'':
			quote := remaining[0]

			for end < len(text) && text[end] != quote && text[end] != '\n' {
				if text[end] == '\\' {
					end++
				}

				end++
			}

			end = min(end+1, len(text))
		}

		// A literal opens with its quote (or the verbatim `@`) and spans more than that one byte; an interpolated
		// string ($"…", whose `$` the previous byte wrote, $@"…" or @$"…") keeps its contents.
		if blankLiterals && end > index+1 && strings.ContainsRune(`"'@`, rune(remaining[0])) &&
			!strings.HasPrefix(remaining, `@$`) && (index == 0 || text[index-1] != '$') {
			if remaining[0] == '\'' {
				code.WriteString(`''`)
			} else {
				code.WriteString(`""`)
			}

			index = end
			continue
		}

		code.WriteString(text[index:end])
		index = end
	}

	return code.String()
}

func bodyReferencesIdentAsValue(bodyText, name string) bool {
	if name == "" {
		return false
	}

	for offset := 0; ; {
		index := strings.Index(bodyText[offset:], name)

		if index < 0 {
			return false
		}

		start := offset + index
		end := start + len(name)

		beforeOK := start == 0

		if !beforeOK {
			r, _ := utf8.DecodeLastRuneInString(bodyText[:start])
			beforeOK = !isIdentifierRune(r)
		}

		afterOK := end == len(bodyText)

		if !afterOK {
			r, _ := utf8.DecodeRuneInString(bodyText[end:])
			afterOK = !isIdentifierRune(r)
		}

		if beforeOK && afterOK && !isNamedArgumentLabel(bodyText, start, end) {
			return true
		}

		offset = start + 1
	}
}

// isNamedArgumentLabel reports whether the whole-word match at [start, end) is the LABEL half of a
// C# named argument (`new T(field: value)`) rather than a reference to the value.
//
// The converter renders a Go composite literal's field keys as named arguments to the fieldwise
// constructor go2cs-gen generates, so a pointer PARAMETER whose name matches one of the literal's
// FIELDS matches the whole-word scan on the label alone — and Go's own idiom is to name the field
// after the value it is initialized from. internal/concurrent's
// `newIndirectNode(parent *indirect) { return &indirect{node: …, parent: parent} }` never
// dereferences parent (the C# passes the box, `parent: Ꮡparent`), yet the label kept its value
// alias alive; `ref var parent = ref Ꮡparent.Value` then dereferenced the box at ENTRY, and the
// root node — created as `newIndirectNode(nil)`, a legitimately nil parent — threw
// NilPointerDereference inside `NewHashTrieMap`, taking down `unique`'s package initializer,
// `net/netip`'s, and every dependent (encoding/gob's TestNetIP is where it surfaced).
//
// A label is the identifier immediately followed by ONE `:` — never `::`, the namespace qualifier —
// whose preceding non-space character opens or continues an argument list. Every other colon form
// the converter emits is excluded by that: a `case X:` arm and a goto label are preceded by a
// keyword or a statement boundary, an interpolated format specifier (`{x:F2}`) by a brace, and a
// conditional's `cond ? a : b` spaces its colon. A parameter genuinely used elsewhere still matches
// there — this only discards the label occurrence, never the scan.
func isNamedArgumentLabel(bodyText string, start, end int) bool {
	if end >= len(bodyText) || bodyText[end] != ':' {
		return false
	}

	if end+1 < len(bodyText) && bodyText[end+1] == ':' {
		return false
	}

	for i := start - 1; i >= 0; i-- {
		switch bodyText[i] {
		case ' ', '\t', '\r', '\n':
			continue
		case '(', ',':
			return true
		default:
			return false
		}
	}

	return false
}

// isIdentifierRune reports whether r can appear within a C# identifier — a Unicode letter (which
// includes the go2cs marker glyphs Ꮡ/ж/Δ/ᴛ), a Unicode digit, or underscore.
func isIdentifierRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// renameUnaliasedPointerParams removes the function's go-names marker and, in the text after it (the
// function's own signature, preamble, body and frame, written since the marker), renames each pair's
// box name to its Go name. Every site that spells a pointer parameter spells its box name, so the
// rename runs once the function is complete and cannot miss one: the signature, an entry path a
// defer→finally lowering re-roots on, a closure capture and a call argument alike.
func (v *Visitor) renameUnaliasedPointerParams(marker string, renames [][2]string) {
	text := v.outputBuilder.String()
	start := strings.Index(text, marker)

	if start < 0 {
		return
	}

	tail := text[start+len(marker):]

	for _, r := range renames {
		tail = renameBoxToken(tail, r[0], r[1])
	}

	v.outputBuilder.Reset()
	v.outputBuilder.WriteString(text[:start])
	v.outputBuilder.WriteString(tail)
}

// renameBoxToken replaces each whole-token occurrence of box with name. What it must not touch: a
// field accessor `T.Ꮡname` or member `x.Ꮡname` follows a '.', and a longer identifier (`Ꮡnameʗ1`,
// `ᏑnameΔ1`) is another token. The bare name is free because the dead-alias scan
// (bodyReferencesIdentAsValue) found no value use of it in the body.
func renameBoxToken(text, box, name string) string {
	var out strings.Builder

	for offset := 0; ; {
		index := strings.Index(text[offset:], box)

		if index < 0 {
			out.WriteString(text[offset:])
			return out.String()
		}

		start := offset + index
		end := start + len(box)
		whole := true

		if start > 0 {
			r, _ := utf8.DecodeLastRuneInString(text[:start])
			whole = !isIdentifierRune(r) && r != '.'
		}

		if whole && end < len(text) {
			r, _ := utf8.DecodeRuneInString(text[end:])
			whole = !isIdentifierRune(r)
		}

		out.WriteString(text[offset:start])

		if whole {
			out.WriteString(name)
		} else {
			out.WriteString(box)
		}

		offset = end
	}
}

// isDerefdPointerReceiverIdent reports whether ident is the current method's POINTER (`*T`)
// RECEIVER — which, like a deref'd pointer parameter, is emitted as a value alias
// `ref var r = ref Ꮡr.Value` over its box `Ꮡr`. Go's `r == nil` on such a receiver is a POINTER
// comparison (`func (f *File) checkValid() { if f == nil … }`), so it must compare the box
// `Ꮡr == nil`, not the deref'd struct value `r == nil` (which binds the generated
// `T.operator==(T, NilType)` — a null-embed-box NRE for a promoted-embed struct). The receiver is
// deliberately NOT a "parameter" in identIsParameter's model (paramNames excludes Recv), so it needs
// its own recognizer; scoped to the `==`/`!=` operand handling in convBinaryExpr (unlike a pointer
// PARAMETER it is not folded into nilSafePtrParamNames, so the receiver's deref-alias form is
// unchanged — only the comparison switches to the box). Object identity via identResolvesToReceiver,
// so a local shadowing the receiver name keeps its own render.
func (v *Visitor) isDerefdPointerReceiverIdent(ident *ast.Ident) bool {
	if ident == nil || ident.Name == "" || ident.Name == "_" {
		return false
	}

	isPtrRecv, recvName := v.isPointerReceiver()

	return isPtrRecv && v.identResolvesToReceiver(ident, recvName)
}

func getParameters(signature *types.Signature, addRecv bool) *types.Tuple {
	var parameters *types.Tuple

	if addRecv && signature.Recv() != nil {
		// Concatenate receiver parameter with the rest of the parameters
		parameterVars := make([]*types.Var, 0, 1+signature.Params().Len())
		parameterVars = append(parameterVars, signature.Recv())

		for i := 0; i < signature.Params().Len(); i++ {
			parameterVars = append(parameterVars, signature.Params().At(i))
		}

		parameters = types.NewTuple(parameterVars...)
	} else {
		parameters = signature.Params()
	}

	return parameters
}

func (v *Visitor) generateParametersSignature(signature *types.Signature, addRecv bool) (string, string) {
	parameters := getParameters(signature, addRecv)

	if parameters == nil {
		return "", ""
	}

	result := strings.Builder{}
	var receiverAccess string
	dupBlankParams := hasDuplicateBlankParams(parameters) || bodyUsesBlankDiscard(v.currentFuncDecl)

	for i := 0; i < parameters.Len(); i++ {
		param := parameters.At(i)

		if i == 0 && addRecv && signature.Recv() != nil {
			result.WriteString("this ")

			// Get receiver parameter type
			recvTypeName := v.getRefParameterTypeName(param.Type())

			// Update function access to match receiver type. A PUBLICIZED unexported receiver
			// type is emitted `public`, so it does not restrict the method's access.
			receiverAccess = receiverTypeAccess(param.Type(), recvTypeName)

			if receiverAccess != "public" && receiverTypeIsPublicized(param.Type()) {
				receiverAccess = "public"
			}

			result.WriteString(v.getRefParameterTypeName(param.Type()))
			result.WriteRune(' ')

			paramName := param.Name()

			if paramName == "" || paramName == "_" {
				if dupBlankParams {
					paramName = fmt.Sprintf("_Δp%d", i)
				} else {
					paramName = "_"
				}
			} else if v.paramNeedsHeapBox(param) {
				// A heap-boxed VALUE receiver arrives under the `ʗp` name, exactly like a
				// heap-boxed value parameter below; the entry-time preamble re-declares the
				// analyzed name as the boxed ref alias. In practice the box also makes
				// visitFuncDecl rebuild this signature (paramHeapBoxes is non-empty), which
				// applies the same rename — keeping both paths in agreement is what makes a
				// future non-rebuilt path safe. getHeapBoxParamName already sanitizes.
				result.WriteString(getHeapBoxParamName(param))
				continue
			} else if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
				// A receiver the variable analysis shadow-renamed, because it shares the name of an
				// imported package the method also uses (`func (vfs *Common) Stat(…) vfs.FileInfo`,
				// the TypeScript compiler's vfs), must emit the RENAMED name: every body use renders
				// from v.varNames as `vfsΔ1`, so a raw `vfs` declaration left each use CS0103. The
				// parameter arm below has applied the same lookup since crypto/rsa's `hash hash.Hash`.
				paramName = adjusted
			}

			result.WriteString(getSanitizedIdentifier(paramName))
			continue
		}

		if i > 0 {
			result.WriteString(", ")
		}

		if i == parameters.Len()-1 && signature.Variadic() {
			result.WriteString("params ")

			// If parameter is a slice, convert it to a Span
			if sliceType, ok := param.Type().(*types.Slice); ok {
				result.WriteString(v.variadicParamType(sliceType.Elem()))
			} else {
				result.WriteString("object[]")
			}

			// Variadic parameters are passed as C# param arrays, so we use a temporary
			// parameter name that will be later converted to a Go slice<T>
			result.WriteRune(' ')
			result.WriteString(getVariadicParamName(param))
		} else {
			paramTypeName := v.getCSharpTypeName(param.Type())

			// A fixed-size-array parameter carries its Go DIMENSION as an attribute: `array<T>`
			// has no const generic to hold it and a type-only position has no value or field
			// initializer to recover it from, so without this the reflection bridge answers a
			// dims-less array for reflect.TypeOf(f).In(i) — testing/quick then generates a
			// ZERO-length array for a `[32]byte` parameter. See emitGoArrayDimsAttribute.
			// One emission point serves all three signature builders (declarations/methods here,
			// func literals and func types through convFuncType, interface methods through
			// visitInterfaceType), so a Go func type's parameter dims are stated wherever its
			// C# shape is written: as the `/*[N]*/` comment on a declaration a go2cs-gen record can
			// key, and as the attribute everywhere else (emitParamDims).
			// A func-literal parameter at a CONSTRAINT-PROXY delegate position is DECLARED at the
			// proxy under a synthesized incoming name; the literal's body prologue re-declares the
			// Go name at this natural type (see constraintProxyLitTypes). Handled here rather
			// than inside getCSharpTypeName because only the DECLARATION moves — every other
			// rendering of the same Go type, the body's own uses included, stays as it was.
			if proxyType, ok := v.funcLitProxyParamTypes[param.Name()]; ok {
				result.WriteString(proxyType)
				result.WriteRune(' ')
				result.WriteString(getConstraintProxyLitParamName(param.Name()))
				continue
			}

			// addRecv is set for a func or method DECLARATION only (visitFuncDecl), the one signature a record keys.
			result.WriteString(emitParamDims(param.Type(), addRecv))

			// A FUNC-LITERAL parameter typed as a `string | []byte`-union TYPE PARAMETER
			// renders as the type parameter itself (`(T part) => ...`): the enclosing
			// method's type parameter is in scope inside a lambda, and every union-typed
			// argument renders T-typed too (a sub-slice IS the type parameter — golib's
			// self-referential IByteSeq<TSelf, T> Range indexer, see convSliceExpr), so the
			// inferred delegate binds exactly and the emission matches the Go. (A historical
			// IByteSeq<byte> widening here worked around interface-typed sub-slice arguments -
			// obsolete once the indexer returned TSelf, and it hid the type identity:
			// user-flagged.)
			result.WriteString(paramTypeName)
			result.WriteRune(' ')

			paramName := param.Name()

			// Keep a lone `_`, but synthesize a unique placeholder when blanks would collide
			// (Go allows repeated blank params; C# forbids duplicate parameter names — CS0100).
			if paramName == "" || paramName == "_" {
				if dupBlankParams {
					paramName = fmt.Sprintf("_Δp%d", i)
				} else {
					paramName = "_"
				}
			} else if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
				// A parameter whose name was shadow-renamed by the variable analysis — because it
				// shadows an imported package, a called builtin, a function, or an outer-scope var —
				// must emit the RENAMED name so it matches every usage, which convIdent renders from
				// v.varNames. crypto/rsa's `func emsaPSSEncode(…, hash hash.Hash)` param `hash` shadows
				// the `hash` package (`using hash = hash_package;`); the declaration kept the raw
				// `hash` while its uses rendered `hashΔ1`, so every use was CS0103 (40 sites in
				// crypto/rsa, 27 in testing/quick's `rand`). Mirrors iifeParamName's lookup.
				paramName = adjusted
			}

			// A heap-boxed value parameter arrives under the `ʗp` name; the parameter preamble
			// re-declares the analyzed name as the boxed ref alias (see paramNeedsHeapBox). This
			// path serves a function with NO pointer params (otherwise the rebuilt-signature
			// path above applies the same rename). A FUNCTION LITERAL's boxed params flow in
			// through the transient name set instead — its signature is generated from
			// SYNTHESIZED vars (see getSignature) that never match the identEscapesHeap entries.
			if v.paramNeedsHeapBox(param) || v.funcLitHeapBoxParamNames.Contains(param.Name()) {
				result.WriteString(getHeapBoxParamName(param))
			} else {
				result.WriteString(getSanitizedIdentifier(paramName))
			}
		}
	}

	return result.String(), receiverAccess
}

func (v *Visitor) generateResultSignature(signature *types.Signature) string {
	return v.generateResultSignatureDims(signature, false)
}

// generateResultSignatureDims is generateResultSignature with, for a DECLARATION, each result's array dims (or a func-typed
// result's signature dims) as the comment emitParamDims writes before a parameter's type: `/*[4]*/ array<int32> retArr()`,
// `(nint, /*[1]*/ array<uint32>, float64)`. go2cs-gen records them as the method's own results ([GoParamSigDims] at
// position -1), so reflect.TypeOf(retArr).Out(0) knows its length. Every other caller (a lambda, which carries
// [return: GoSigDims] instead, as a delegate declaration and an interface member do) writes the bare signature.
func (v *Visitor) generateResultSignatureDims(signature *types.Signature, declaration bool) string {
	results := signature.Results()

	if results == nil {
		return "void"
	}

	result := strings.Builder{}

	if results.Len() == 1 {
		param := results.At(0)

		if declaration {
			result.WriteString(emitParamDims(param.Type(), true))
		}

		result.WriteString(v.getCSharpTypeName(param.Type()))

		if param.Name() != "" {
			result.WriteString(" /*")
			result.WriteString(param.Name())
			result.WriteString("*/")
		}

		return result.String()
	}

	result.WriteRune('(')

	for i := 0; i < results.Len(); i++ {
		if i > 0 {
			result.WriteString(", ")
		}

		param := results.At(i)

		if declaration {
			result.WriteString(emitParamDims(param.Type(), true))
		}

		result.WriteString(v.getCSharpTypeName(param.Type()))

		// A BLANK Go result name (`func match(x, y Value) (_, _ Value)`, go/constant) must NOT
		// become a C# tuple element name — two `_` elements collide (CS8127). Emit the type
		// only; C# permits a mixed named/unnamed tuple, so real names are still kept.
		if param.Name() != "" && param.Name() != "_" {
			result.WriteRune(' ')
			result.WriteString(getSanitizedIdentifier(param.Name()))
		}
	}

	result.WriteRune(')')

	return result.String()
}

func getVariadicParamName(param *types.Var) string {
	return fmt.Sprintf("%s%sp", getSanitizedIdentifier(param.Name()), CapturedVarMarker)
}

// variadicParamIsUnreferenceable reports whether a variadic parameter's unpacked `slice<T>` local
// must NOT be emitted. A variadic parameter that is UNNAMED (`func cmdPipeTest(...string)` — Go
// permits omitting the name entirely) or BLANK (`func f(_ ...int)`) cannot be referenced from the
// body under Go's own rules, so the local is dead by construction. Emitting it anyway is not merely
// redundant, it is broken, in two distinct ways:
//
//   - UNNAMED: the local inherits the absent Go name, so the declaration comes out with an EMPTY
//     identifier — `var  = ʗp.slice();`, which the C# parser reads as an assignment to a nonexistent
//     `var` (CS0103 ×3 in os/exec's converted test sources, the wall that held that package in front
//     of the TestMain flag bridge). Inside a FUNCTION LITERAL it is worse still: the literal's
//     signature builder normalizes the absent name to `_` and emits `params ꓸꓸꓸnint _ʗp`, while the
//     prologue keeps rendering `ʗp` from the raw name — an empty declared name AND a signature
//     mismatch on the same line.
//   - BLANK: `var _ = _ʗp.slice();` compiles, but it declares a REAL local named `_` (a plain
//     `var _ = e;` declaration is a variable, not a discard), which then hijacks every `_ = …`
//     discard the body writes — the same CS0029 class bodyUsesBlankDiscard exists to prevent for a
//     blank PARAMETER name.
//
// Skipping is the same ruling, for the same reason, that an unnamed/blank POINTER parameter's deref
// alias already takes (see the `param.Name() == "" || param.Name() == "_"` skip in visitFuncDecl's
// implicit-pointer loop, which exists because the deref would emit `ref var  = ref Ꮡ.Value;`). The
// signature is untouched either way: the `params` array keeps its own `ʗp` name and simply goes
// unread, exactly as the Go parameter does.
func variadicParamIsUnreferenceable(param *types.Var) bool {
	name := param.Name()
	return name == "" || name == "_"
}

// getHeapBoxParamName returns the incoming-parameter name for a heap-boxed value parameter
// (see paramNeedsHeapBox) — the same `ʗp` rename convention as a variadic parameter: both
// re-declare the Go parameter name in the function prologue. A variadic parameter whose address is
// taken is both: one line declares it, the box over the pack's slice.
func getHeapBoxParamName(param *types.Var) string {
	return getVariadicParamName(param)
}

// getHeapBoxLitParamName renders the incoming `ʗp` parameter name for a heap-boxed value
// parameter of a FUNCTION LITERAL from its rendered body name (getHeapBoxParamName serves
// declaration parameters via their *types.Var; a literal's signature is generated from
// SYNTHESIZED vars — see getSignature — that already carry the rendered name).
func getHeapBoxLitParamName(renderedName string) string {
	return fmt.Sprintf("%s%sp", getSanitizedIdentifier(renderedName), CapturedVarMarker)
}

// getConstraintProxyLitParamName renders the incoming name for a FUNCTION-LITERAL parameter
// declared at a CONSTRAINT-PROXY type (see constraintProxyLitTypes). The Go name is re-declared
// from it in the literal's body prologue, so the incoming name must not collide with it — the
// shadow marker keeps them distinct while leaving the Go name readable in the emitted signature's
// vicinity, matching the `ʗp` convention the heap-box parameter beside it uses for the same reason.
func getConstraintProxyLitParamName(renderedName string) string {
	return fmt.Sprintf("%s%sp", getSanitizedIdentifier(renderedName), ShadowVarMarker)
}

// paramNeedsHeapBox reports whether the value parameter — or a method's value RECEIVER, parameter 0
// in getParameters' model — needs an entry-time heap box: its own
// address is taken (`&r` / `&r.field` / `&r[i]` — image/draw's `DrawMask(…, r image.Rectangle, …)`
// calling `clip(dst, &r, …)`), or the body calls a capture-mode (direct-ж) method on it, whose
// only emitted receiver form is the box `ж<T>` — go/format's `cfg printer.Config` +
// `cfg.Fprint(…)`, CS1929 ×2 without it.
// The signature takes the incoming value under the `ʗp` name and the parameter preamble
// declares `ref var cfg = ref heap(cfgʗp, out var Ꮡcfg);` — ENTRY-TIME boxing, never a
// call-site Ꮡ(value) copy-box: the copy form compiles but silently drops the callee's writes
// through the receiver pointer for the rest of the body (Go auto-addresses the same storage).
// The identHasHeapBox gate keeps the box decision in lockstep with the isHeapBoxedExpr
// routing in convSelectorExpr, but is NOT sufficient by itself: a parameter can land in
// identEscapesHeap outside markCaptureModeBoxedParams — a mixed `data, pc, line := …` define
// re-uses the param object, so the define walker escape-analyzes it (debug/gosym's slice,
// whose `pc` is stored into a composite literal). Those params keep their historical unboxed
// emission; the box fires only for the capture-mode trigger, re-verified here against the
// declaring ident, or for a param the capture analysis routed to SHARED storage: one WRITTEN
// after a closure captured it (see processPotentialCapture's varShareFacts arm) is referenced
// through its box inside every capturing lambda (`Ꮡctx.ValueSlot`), so the prologue must
// declare that box — database/sql beginDC's `ctx` (redeclared by a body-top-level
// `ctx, cancel := …` after withLock's closure captured it) and go/types nify's `x, y`
// (swapped after the trace defer captured them) rendered a box that was never declared
// (CS0103). The box-ref check rides the declaring-ident lookups below so a box-ref'd value
// RECEIVER (never `ʗp`-renamed by the signature paths) can never take the param form.
func (v *Visitor) paramNeedsHeapBox(param *types.Var) bool {
	if param == nil || param.Name() == "" || param.Name() == "_" {
		return false
	}

	if _, isPointer := types.Unalias(param.Type()).(*types.Pointer); isPointer {
		// A pointer parameter whose own address is taken is the one pointer boxed at entry: `&p` is its box
		// (see addressTakenPointerParams).
		return v.pointerParamIsBoxedLocal(param)
	}

	if !v.identHasHeapBox(param, param.Type()) {
		return false
	}

	funcDecl := v.currentFuncDecl

	if funcDecl == nil || funcDecl.Body == nil {
		return false
	}

	// The method's VALUE RECEIVER is parameter 0 (getParameters concatenates it), but it is
	// declared on Recv — the params walk below never finds it. Its box reason set is narrower
	// than a parameter's (see recvBoxReasonHolds), so it takes its own gate.
	if funcDecl.Recv != nil {
		for _, field := range funcDecl.Recv.List {
			for _, ident := range field.Names {
				if v.info.ObjectOf(ident) == param {
					return v.recvBoxReasonHolds(param, funcDecl.Body)
				}
			}
		}
	}

	if funcDecl.Type.Params == nil {
		return false
	}

	for _, field := range funcDecl.Type.Params.List {
		for _, ident := range field.Names {
			if v.info.ObjectOf(ident) == param {
				return v.paramBoxReasonHolds(ident, param, funcDecl.Body)
			}
		}
	}

	// A FUNCTION LITERAL's own value parameter (whose prologue/rename convFuncLit emits — see
	// funcLitHeapBoxParamIdents): the analysis phase reaches here when a NESTED closure inside
	// the literal references the param, and the box-ref arm of processPotentialCapture must see
	// the same verdict emission uses. Find the declaring literal within the current declaration
	// and re-verify against ITS body.
	needsBox := false

	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		funcLit, ok := n.(*ast.FuncLit)

		if !ok || funcLit.Type.Params == nil {
			return true
		}

		for _, field := range funcLit.Type.Params.List {
			if _, isVariadic := field.Type.(*ast.Ellipsis); isVariadic {
				continue
			}

			for _, ident := range field.Names {
				if v.info.ObjectOf(ident) == param {
					needsBox = v.paramBoxReasonHolds(ident, param, funcLit.Body)
					return false
				}
			}
		}

		return true
	})

	return needsBox
}

func (v *Visitor) getTempVarName(varPrefix string) string {
	if v.tempVarCount == nil {
		v.tempVarCount = make(map[string]int)
	}

	for {
		v.tempVarCount[varPrefix]++

		if name := fmt.Sprintf("%s%s%d", varPrefix, TempVarMarker, v.tempVarCount[varPrefix]); !v.bindingTempNames[name] {
			v.tempVarNamesInScope = append(v.tempVarNamesInScope, name)
			return name
		}
	}
}

// getBindingTempVarName names the C# binding of a type-switch clause or a select receive whose Go variable `name` is
// then declared from it (`ref var v = ref heap(vᴛ3, …)`). The number is the package's (getGlobalTempVarName), while a
// loop's temp takes the function's (getTempVarName), under the same spelling. A loop inside the clause, or around the
// switch, is in the binding's scope (CS0136), so this skips the temps of the loops around it and getTempVarName skips
// every binding of the function.
func (v *Visitor) getBindingTempVarName(name string) string {
	tempName := getGlobalTempVarName(name)

	for slices.Contains(v.tempVarNamesInScope, tempName) {
		tempName = getGlobalTempVarName(name)
	}

	if v.bindingTempNames == nil {
		v.bindingTempNames = make(map[string]bool)
	}

	v.bindingTempNames[tempName] = true

	return tempName
}

// linknameForwardTargets is the whitelist of cross-package //go:linkname PULL targets the converter
// emits a forwarder body for — the specific NATIVE functions hand-implemented in the converted
// standard library (syscall's Windows DLL loaders, reached by golang.org/x/sys/windows's LazyDLL /
// LazyProc). A linkname target is INDISTINGUISHABLE at conversion time from any other bodyless
// assembly/intrinsic Go function — syscall.loadlibrary and runtime.reflectcall are both bodyless asm
// in Go — so forwarding is gated on this explicit set: only these have a real C# implementation to
// call. Every other linkname pull (a method-receiver PUSH like reflect's badlinkname.go, a
// same-package pull, or an unimplemented intrinsic like runtime.reflectcall) stays a bodyless stub,
// the pre-forwarder behavior. Extend this set when a new native linkname target gains a hand-written
// C# implementation.
var linknameForwardTargets = map[string]bool{
	"syscall.loadlibrary":       true,
	"syscall.loadsystemlibrary": true,
	"syscall.getprocaddress":    true,
	// runtime's finalizer-queue drain, pulled by sync's and runtime's own tests
	// (`//go:linkname runtime_blockUntilEmptyFinalizerQueue runtime.blockUntilEmptyFinalizerQueue`).
	// The converted runtime carries a real managed body for it — the finalizer bridge in
	// mfinal.cs waits on GC.WaitForPendingFinalizers — so the pull has something to call.
	"runtime.blockUntilEmptyFinalizerQueue": true,
	// time's embedded-zoneinfo registration, pulled by time/tzdata's `init()`
	// (`//go:linkname registerLoadFromEmbeddedTZData time.registerLoadFromEmbeddedTZData`). The
	// FIRST entry whose implementation is ORDINARY CONVERTED Go rather than a hand-written native
	// or golib body: `time/zoneinfo_read.go` declares it with a real body, and `time` authorizes
	// the pull with the matching one-arg handle, so packageFuncAccess emits it public and the
	// forwarder is an ordinary cross-assembly call. Without it, tzdata's `init()` — which a blank
	// `import _ "time/tzdata"` now genuinely runs — threw out of a module initializer and took the
	// whole program down before `main` (time's own tzdata_test.go is the first consumer). The pull
	// adds a `time` project reference to time/tzdata, which is acyclic: time imports no subpackage
	// of itself.
	"time.registerLoadFromEmbeddedTZData": true,
	// testing/cryptotest's two pulls, both Go 1.26 (rand.go's SetGlobalRandom calls them in order):
	// `//go:linkname testingCheckParallel testing.checkParallel` reaches the HAND-OWNED testing host's
	// public checkParallel (testing.cs, Go's parallel-conflict refusal), and `//go:linkname
	// randSetTestingReader crypto/internal/rand.SetTestingReader` reaches ORDINARY CONVERTED Go, authorized
	// by the matching one-arg handle in crypto/internal/rand/rand.go. Without them both stayed throwing
	// stubs, and TestSetGlobalRandom's seven leaves read as infrastructure errors (NotImplementedException).
	// Neither target imports testing/cryptotest, so the project references they add are acyclic.
	"testing.checkParallel":                 true,
	"crypto/internal/rand.SetTestingReader": true,
	// runtime's fcntl, pulled by internal/syscall/unix's fcntl_unix.go
	// (`//go:linkname fcntl runtime.fcntl` over a bodyless `func fcntl(fd, cmd, arg int32) (int32,
	// int32)`), and authorized by the matching one-arg handle in runtime/linkname_unix.go. Like the
	// tzdata entry above, the implementation is ORDINARY CONVERTED Go rather than a hand-written
	// native body — runtime/os_linux.go's fcntl is three lines over
	// internal/runtime/syscall.Syscall6, which is real on Linux now that the keystone P/Invoke
	// exists — so the forwarder is an ordinary cross-assembly call to something that genuinely
	// works.
	//
	// This is the first entry the LINUX flavor needed, and it sits on the very first file any
	// program opens: os.NewFile calls unix.Fcntl(fd, F_GETFL, 0) to learn whether a descriptor is
	// non-blocking, and os.init()'s initStdin runs that for stdin before main. Without the row the
	// stub threw from os_package's type initializer, so `fmt.Println` could not run at all. The
	// Windows corpus never surfaced it: fcntl_unix.go is `//go:build unix`, so the declaration does
	// not exist there.
	//
	// The pull adds a `runtime` project reference to internal/syscall/unix, which is acyclic —
	// runtime does not import internal/syscall/unix, directly or transitively.
	"runtime.fcntl": true,
	// textproto's size-limited MIME header reader, pulled by mime/multipart's readmimeheader.go
	// (`//go:linkname readMIMEHeader net/textproto.readMIMEHeader` over a bodyless declaration) and
	// authorized by the matching one-arg handle in net/textproto/reader.go:506, whose own comment
	// says it "is called by the mime/multipart package". Like the tzdata and fcntl entries the
	// implementation is ORDINARY CONVERTED Go — reader.cs carries the full body, the same one
	// `ReadMIMEHeader` itself delegates to with MaxInt64 limits — so the forwarder is an ordinary
	// cross-assembly call to something that genuinely works. The pull needs no new project
	// reference: multipart already imports net/textproto for the `*textproto.Reader` parameter.
	//
	// What the stub was costing: EVERY part-reading path in mime/multipart bottoms out here
	// (populateHeaders -> newPart -> nextPart, and ReadForm through it), so the throw reached 41 of
	// the package's 52 verdicts as infrastructure-error and four more as parent-test shadows —
	// the package measured 7 of 52 with this single symbol as the whole differential.
	"net/textproto.readMIMEHeader": true,
	// go/types' cgo-mode switch, pulled by go/internal/srcimporter's srcimporter.go
	// (`//go:linkname setUsesCgo go/types.srcimporter_setUsesCgo` over a bodyless declaration) and
	// authorized by the matching one-arg handle in go/types/api.go, whose own comment says
	// "Linkname for use from srcimporter." The implementation is ORDINARY CONVERTED Go — one field
	// assignment (`conf.go115UsesCgo = true`) — so the forwarder is an ordinary cross-assembly
	// call. The pull needs no new project reference: srcimporter already imports go/types for the
	// `*types.Config` parameter itself.
	//
	// What the stub was costing on Linux (the first flavor whose exec seam lets srcimporter run at
	// all): Importer.ImportFrom calls setUsesCgo unconditionally before type-checking, so every
	// import bottomed out in the announcing stub — three of the package's seven verdicts, and
	// go/types' TestStdFixed through the same path.
	"go/types.srcimporter_setUsesCgo": true,
	// runtime/pprof's PROFILE COLLECTION, seven symbols pulled by runtime/pprof/pprof.go over bodyless
	// declarations, each authorized by the matching one-arg handle in runtime (mprof.go, tracestack.go,
	// proc.go). Like the tzdata, fcntl, textproto and go/types entries the implementations are ORDINARY
	// CONVERTED Go -- pprof_memProfileInternal delegates to memProfileInternal with a record-copying
	// closure exactly as Go's does -- so each forwarder is an ordinary cross-assembly call to something
	// that genuinely works. The pull needs no new project reference: runtime/pprof already imports
	// runtime, which is why the graph cost is zero (measured: baseline 0 cycles across 307 projects on
	// all three targets, and the pull direction still 0; the OTHER direction is what would have been
	// fatal -- see the eighth symbol in linknamePushTargets).
	//
	// What the stubs were costing, measured 2026-09-06 at b91684991: the board carried this since
	// 2026-08-14 as "profile collection has no managed body", which is false -- every body exists in
	// runtime and is unreachable across the assembly boundary, so PartialStubGenerator threw on every
	// collection call. net/http/pprof measured 5 of 15 with seven subtests infrastructure-error
	// (/debug/pprof/{heap,mutex,trace,profile,block,goroutine}), and runtime/pprof is blocked directly
	// with net/http/pprof downstream of it. See docs/phase4/DESIGN-pprof-linkname-push.md.
	//
	// pprof_makeProfStack is the per-GOOS member ({linux,windows,darwin}/proc.cs); runtime.fcntl above
	// is its exact analogue and already proves the gate composes with a per-GOOS body.
	// ALL SEVEN since A9 (2026-09-29, COORD ruling): pprof_goroutineProfileWithLabels joined last, when
	// its body moved from the hand-owned runtime/pprof/pprof_impl.cs (now deleted) into runtime's
	// hand-owned goroutineProfileWithLabels (managed_impl.cs), bracketed by stopTheWorld as Go's is, so
	// runtime.GoroutineProfile and runtime/pprof's goroutine profile read one body. Until then the text
	// read "SIX, not seven": runtime/pprof/pprof_impl.cs answered it, and forwarding it would have been
	// a REGRESSION, because runtime's own body refused its fill path. pprof_memProfileInternal WAS left
	// out beside it, answered there by an honest (0, true), until class
	// M gave the runtime real memory-profile records (M1 allocations, M2 frees and cycles); its row was
	// added below on 2026-09-27 (M2b, COORD ruling), the hand-owned body removed and TestFakeMapping's gate
	// retired in the same commit. The text that follows is the reasoning as it stood before that.
	//
	// pprof_memProfileInternal and pprof_goroutineProfileWithLabels were NOT here:
	// runtime/pprof/pprof_impl.cs is a hand-owned companion that already answers both, and forwarding
	// them would be a REGRESSION, not a completion. Its goroutine body deliberately WITHHOLDS the label
	// slice, because a label pointer goes stale under GC and printCountProfile then sizes a slice from a
	// corrupt map -- an OutOfMemoryException that kills the host and turns the row into an
	// infrastructure-error rather than a verdict. Its memory body returns an honest (0, true) and its
	// header states that a row which STARTS PASSING there has laundered a false green. Both are
	// judgements this registry cannot make, so both stay hand-owned; the compiler said so first, with
	// CS0111 against the forwarders.
	//
	// That companion's header also records the belief that motivated it -- that the push needs a
	// runtime -> runtime/pprof edge, so "no forwarder can exist". That premise is FALSE and measured
	// so: the forwarder is on the CONSUMER side, across the runtime/pprof -> runtime edge that already
	// exists, and injecting it reads 0 cycles on all three targets. It is the OTHER direction that
	// costs 38/36/36. The five below are the ones that belief was wrongly blocking.
	"runtime.pprof_goroutineProfileWithLabels": true,
	"runtime.pprof_memProfileInternal":         true,
	"runtime.pprof_blockProfileInternal":       true,
	"runtime.pprof_mutexProfileInternal":       true,
	"runtime.pprof_threadCreateInternal":       true,
	"runtime.pprof_fpunwindExpand":             true,
	"runtime.pprof_makeProfStack":              true,
	// time's legacy absolute-time API, pulled by time's own external test (linkname_test.go:
	// `//go:linkname timeAbs time.Time.abs`, `absClock time.absClock`, `absDate time.absDate`). time
	// keeps the three symbols linkable for compatibility after the functions behind them were
	// reworked (time.go: "Do not remove these routines or their linknames"), and gives each its body
	// under ANOTHER name with a two-arg directive naming its own package -- `//go:linkname
	// legacyAbsClock time.absClock`. No func called absClock exists, and time.Time.abs is not even a
	// method, so each row carries its definition in linknameForwardDefinitions. The bodies are
	// ORDINARY CONVERTED Go (absSeconds arithmetic over the current representation), so each forwarder
	// is an ordinary cross-assembly call to something that genuinely works. No new project reference:
	// time_test already references time.
	//
	// What the stubs were costing: time's TestLinkname, the package's last divergence at batch 7 --
	// its oracle is the constant wantAbs 9223372029851535845, the Jan-1-based absolute time the
	// legacy routines exist to reproduce.
	"time.Time.abs": true,
	"time.absClock": true,
	"time.absDate":  true,
	// runtime's block-event recorder, pulled by runtime/pprof's OWN TEST (pprof_test.go:1221,
	// `//go:linkname blockevent runtime.blockevent` over a bodyless declaration) for
	// TestBlockProfileBias, and authorized by the matching one-arg handle in runtime/linkname.go.
	// The implementation is ORDINARY CONVERTED Go (mprof.go: sample by rate, then saveblockevent), so
	// the forwarder is an ordinary cross-assembly call. saveblockevent is hand-owned as a refusal by
	// NAME (runtime/mprof_impl.cs: the profile bucket store is Go-layout memory), so the test reaches
	// that named cause instead of the stub's "linkname whose push did not arrive". No new project
	// reference: runtime/pprof already imports runtime.
	"runtime.blockevent": true,
	// runtime's vDSO getrandom entry, NEW at Go 1.24 and pulled by internal/syscall/unix's GetRandom
	// (getrandom.go:15, `//go:linkname vgetrandom runtime.vgetrandom`), authorized by the one-arg
	// handle in BOTH runtime definitions (vgetrandom_linux.go:91, vgetrandom_unsupported.go:11). Left
	// a throwing stub it took down crypto/rand on linux and everything downstream of it -- 25 rows of
	// the go1.24.13 Linux leg, crypto/x509 and hash/maphash at static init. The implementation is
	// ORDINARY CONVERTED Go: on linux, vgetrandom_linux.go:93-95 answers (-1, false) while
	// vgetrandomAlloc.stateSize is 0, and only osinit's vgetrandomInit can set it -- osinit has no
	// caller in the converted runtime (no vDSO exists to find), so the forwarder reaches exactly Go's
	// own no-vDSO answer and GetRandom takes the getrandom syscall, as Go does on any such host.
	// Elsewhere vgetrandom_unsupported.go answers (-1, false) outright. No new project reference:
	// internal/syscall/unix already references runtime.
	"runtime.vgetrandom": true,
	// syscall's prlimit, pulled by golang.org/x/sys/unix (`//go:linkname syscall_prlimit syscall.prlimit`
	// in syscall_linux.go), which syscall authorizes with its own one-arg `//go:linkname prlimit` handle
	// ("prlimit is accessed from x/sys/unix"). ORDINARY CONVERTED Go on the linux flavor. Without the
	// row the pull was a throwing stub: the README walkthrough's third gap (COORD sizing 2026-09-24),
	// alongside the asm trampolines asmTrampolines.go forwards.
	"syscall.prlimit": true,
	// runtime's moving-GC flag, pulled by runtime's OWN external test (heap_test.go:12,
	// `//go:linkname heapObjectsCanMove runtime.heapObjectsCanMove`) for TestHeapObjectsCanMove, and
	// authorized by the one-arg handle in mgc.go ("Do not remove or change the type signature",
	// go4.org/unsafe/assume-no-moving-gc reads it). ORDINARY CONVERTED Go: it returns false. That is
	// also the managed host's answer for what a Go program can observe: the CLR compacts, but an
	// address a converted program can hold (an unsafe.Pointer or uintptr taken from a heap object)
	// is a pinned token, never the object's movable CLR address, so no Go-visible address moves.
	"runtime.heapObjectsCanMove": true,
	// runtime's legacy fastrand family, pulled by runtime's own external test (rand_test.go:67-73,
	// `//go:linkname fastrand runtime.fastrand` and its n and 64 siblings) for TestLegacyFastrand.
	// Go keeps the three symbols linkable for legacy callers and gives each its body under another
	// name with a two-arg directive (rand.go: `//go:linkname legacy_fastrand runtime.fastrand`), so
	// each row carries its definition in linknameForwardDefinitions, time's legacy shape. The bodies
	// are ORDINARY CONVERTED Go over rand()/randn(). No new project reference: runtime's own test
	// already references runtime.
	"runtime.fastrand":   true,
	"runtime.fastrandn":  true,
	"runtime.fastrand64": true,
	// darwin's syscall pulls, seven bodyless declarations in darwin-built files of three packages:
	// internal/poll (fd_opendir_darwin.go `//go:linkname fdopendir syscall.fdopendir`, fd_writev_libc.go
	// writev), internal/syscall/unix (at_libc2.go unlinkat/openat/fstatat, tcsetpgrp_bsd.go ioctlPtr) and
	// os (dir_darwin.go closedir). syscall authorizes each with the matching one-arg handle
	// (linkname_darwin.go: closedir, fdopendir, unlinkat, openat, fstatat; linkname_bsd.go: ioctlPtr;
	// linkname_libc.go: writev). Like runtime.fcntl the
	// implementations are ORDINARY CONVERTED Go -- each is a generated libc wrapper over syscall's
	// trampoline funnel, the same path syscall's own callers take -- so each forwarder is an ordinary
	// cross-assembly call. Only darwin moves: no linux or windows file carries any of the seven handles,
	// so packageFuncAccess widens nothing there.
	//
	// What the stubs were costing, measured by the 1.24.13 darwin re-baseline (run 36947612442,
	// 2026-10-02): poll's fdopendir (LongPathRoundTrip, and StatLayoutTruth on x64) and unix's unlinkat
	// (StatLayoutTruth on arm64). The other five are the same shape one call away. No new project
	// reference: each pulling package already references syscall.
	//
	// NOT HERE, and why: route's sysctl, the same class's third live death (IpAdapterAddresses). Its
	// target `sysctl(mib []_C_int, ...)` names syscall's unexported `type _C_int int32`, so widening it
	// public is CS0051 in syscall's own build (measured with the row present, 2026-10-02), and route's
	// []int32 would not convert to it either. TestLinknameForwardTargetsExposeNoUnexportedTypes refuses
	// that shape; route.sysctl has a hand companion in its own package instead (S7b,
	// vendor/golang.org/x/net/route/darwin/syscall_impl.cs, over libc sysctl(3)).
	"syscall.fdopendir": true,
	"syscall.closedir":  true,
	"syscall.unlinkat":  true,
	"syscall.openat":    true,
	"syscall.fstatat":   true,
	"syscall.ioctlPtr":  true,
	"syscall.writev":    true,
	// NOT HERE: runtime.traceClockNow (runtime/trace/recorder.go). The handle exists, but the target
	// returns runtime's unexported traceTime, so widening it public is CS0050 and runtime/trace's uint64
	// would not take it (TestLinknameForwardTargetsExposeNoUnexportedTypes refuses the shape).
	//
	// NOT HERE: runtime.rand, pulled as runtime_rand by net, os, math/rand, math/rand/v2 and (Go 1.26)
	// unique. Each puller bodies it in a hand-owned companion over Random.Shared. A forward would collide
	// with those bodies (CS0757), and runtime.rand reads getg().m.chacha8, whose m the managed getg mints
	// per goroutine with an unseeded ChaCha8 state, so every goroutine would draw the same sequence.
	// syscall's utimensat, pulled at Go 1.26 by internal/syscall/unix/utimes.go (`//go:linkname
	// Utimensat syscall.utimensat`, built on every unix), whose one caller is os.Root's Chtimes
	// (root_unix.go). ORDINARY CONVERTED Go on both unix targets: a generated libc wrapper on darwin
	// and a raw SYS_UTIMENSAT on linux. The one-arg handle is in syscall_darwin.go ONLY, so linux
	// widens it through linknameForwardHandleElsewhere below. No new project reference.
	"syscall.utimensat": true,
	// reflect's typedmemmove, pulled by github.com/modern-go/reflect2 (json-iterator's reflection layer). Bodyless in
	// Go; it forwards to the hand-owned bridge linknameForwardBridges names.
	"reflect.typedmemmove": true,
	// reflect2's map and allocation pulls (unsafe_link.go, go_above_118.go, go_above_19.go), each answered by a
	// hand-owned bridge (linknameForwardBridges). makemap, mapaccess and unsafe_New are bodyless in reflect;
	// mapiterinit and mapiternext are not declared by reflect at all (linknameForwardPushOnly); mapassign has a Go
	// body over the bodyless mapassign0 (linknameForwardBridgeOverBody).
	"reflect.mapiterinit": true,
	"reflect.mapiternext": true,
	"reflect.makemap":     true,
	"reflect.mapassign":   true,
	"reflect.mapaccess":   true,
	"reflect.unsafe_New":  true,
	// reflect2's slice pulls (unsafe_link.go), which json-iterator reaches for every slice it decodes: the new backing
	// (unsafe_NewArray) and the copy into it when a slice grows (typedslicecopy). Both are bodyless in reflect.
	"reflect.unsafe_NewArray": true,
	"reflect.typedslicecopy":  true,
	// reflect2's typelinks2 pull (type_map.go), the type table its TypeByName walks. Bodyless in reflect (the runtime
	// pushes it); the bridge answers reflect's own managed typelinks, which has no linker table and returns none.
	"reflect.typelinks": true,
	// golang.org/x/net's internal/socket pulls (sys_unix.go): every socket option its ipv4 and ipv6 packages read or set
	// on Linux and macOS. Both have Go bodies and a handle (syscall/badlinkname_unix.go); a hand-owned bridge answers
	// each (linknameForwardBridges, linknameForwardBridgeOverBody).
	"syscall.getsockopt": true,
	"syscall.setsockopt": true,
	// The runtime functions published modules pull (their "hall of shame" comments in Go's runtime name them), each
	// answered by a hand-owned bridge in runtime/linkname_impl.cs. memhash, nanotime, cputicks and
	// memclrNoHeapPointers: github.com/dgraph-io/ristretto's z/rtutil.go, which hashes every key badger touches.
	// nanotime: github.com/ethereum/go-ethereum's common/mclock. mallocgc with no type: the byte buffers of
	// github.com/cockroachdb/pebble's internal/rawalloc (every write batch) and github.com/bytedance/gopkg's dirtmake.
	// memmove, strhash and throw: pebble, wazero, sonic and ristretto.
	"runtime.memhash":              true,
	"runtime.strhash":              true,
	"runtime.typehash":             true,
	"runtime.nanotime":             true,
	"runtime.cputicks":             true,
	"runtime.memclrNoHeapPointers": true,
	"runtime.memmove":              true,
	"runtime.mallocgc":             true,
	"runtime.throw":                true,
	// golang.org/x/sys's pull of the ELF auxiliary vector, in its cpu and unix packages (unix.Auxv), and in the standard
	// library's copy of cpu. An ordinary Go body under a one-arg handle (runtime.go); the runtime's hand-owned start fills
	// the vector on Linux (os_linux_impl.cs), and it is empty where Go's is, on macOS and Windows.
	"runtime.getAuxv": true,
	// The names of Go's "hall of shame" comments whose own bodies answer a module: ordinary converted Go under a one-arg
	// handle, with a signature that a program outside the package can write. Their users, by those comments: bytes.Repeat and
	// math.Float32bits, quant1x/num; database/sql.convertAssign, entcache; go/build's two, bazel-gazelle; internal/cpu's,
	// bytedance/gopkg on macOS; internal/poll's, opencontainers/runc; net's, tfo-go and sing; net/http's, sing, v2ray and
	// xray; syscall.mmap, modernc.org/memory and go-sqlite3; sync.poolCleanup, bytedance/gopkg; the others, searKing/golang.
	"bytes.Repeat":                      true,
	"database/sql.convertAssign":        true,
	"go/build.parseFileHeader":          true,
	"go/build.readComments":             true,
	"internal/cpu.sysctlEnabled":        true,
	"internal/poll.IsPollDescriptor":    true,
	"math.Float32bits":                  true,
	"net.ipToSockaddr":                  true,
	"net.isDomainName":                  true,
	"net.listenerBacklog":               true,
	"net.loopbackIP":                    true,
	"net/http.cloneMultipartFileHeader": true,
	"net/http.cloneMultipartForm":       true,
	"net/http.cloneOrMakeHeader":        true,
	"net/http.cloneTLSConfig":           true,
	"net/http.cloneURL":                 true,
	"net/http.cloneURLValues":           true,
	"net/http.parseBasicAuth":           true,
	"net/http.readRequest":              true,
	"runtime.FuncForPC":                 true,
	"syscall.mmap":                      true,
	"sync.poolCleanup":                  true,
	"time.nextStdChunk":                 true,
}

// linknameForwardOwnBodies names the pulls that are NOT forwarded because the pulling package answers them itself, in
// a hand-owned companion: a forwarder's body beside that one would be a second body for one partial method (CS0757).
// Keyed by the forward row, then by the pulling package; the value is the pulling package's own name for the symbol.
// TestLinknameForwardOwnBodiesHoldTheirBody requires each entry's companion to declare the body.
var linknameForwardOwnBodies = map[string]map[string]string{
	"runtime.nanotime": {"internal/poll": "runtimeNano"},
}

// linknameForwardHandleElsewhere names linknameForwardTargets rows that packageFuncAccess widens
// WITHOUT the one-arg handle in the files being converted, because Go's handle for the symbol is in a
// file that builds for another target. Go's linker requires that handle only for a pull from outside
// the standard library, and these pullers are std packages, so the pull is authorized on every target
// where it builds; the converter, reading one target's files, sees the handle on some targets and not
// others. Keyed by the forward row; the value records where the handle is and where it is missing.
// TestLinknameForwardHandlesCoverEveryPullingTarget requires every row whose puller builds where the
// handle does not to be here, and every entry here to still need it.
var linknameForwardHandleElsewhere = map[string]string{
	"syscall.utimensat": "handle in syscall_darwin.go; linux builds internal/syscall/unix/utimes.go with none",
}

// linknameForwardDefinitions names the DEFINITION of a linknameForwardTargets row whose symbol is not
// a func name in its package: Go gives the symbol its body in a func of ANOTHER name, under a two-arg
// `//go:linkname <definition> <ownPkg>.<symbol>` directive on the definition itself. Keyed by the
// forward row; the value is "<pkgPath>.<definitionFunc>". The forwarder calls the definition, and the
// definition's package is read from the VALUE, because a method-shaped symbol (time.Time.abs) split
// at its last dot names a package that does not exist.
//
// A row with no entry here forwards to the symbol's own name, as every row did before this map.
// TestLinknameForwardTargetsMatchGoSource verifies each entry against the directive in Go's source.
var linknameForwardDefinitions = map[string]string{
	"time.Time.abs": "time.legacyTimeTimeAbs",
	"time.absClock": "time.legacyAbsClock",
	"time.absDate":  "time.legacyAbsDate",

	"runtime.fastrand":   "runtime.legacy_fastrand",
	"runtime.fastrandn":  "runtime.legacy_fastrandn",
	"runtime.fastrand64": "runtime.legacy_fastrand64",
}

// linknameForwardBridges names linknameForwardTargets rows whose Go target has NO body the converter emits -- a
// bodyless declaration Go's runtime pushes its implementation into -- and which the managed model answers with a
// PUBLIC bridge in the target package's hand-owned companion. Keyed by the forward row; the value is
// "<pkgPath>.<bridgeFunc>", in the target's own package. The forwarder calls the bridge, whose parameters are the
// PULLER's: a puller declares its own signature for the symbol (reflect2 passes the type as an unsafe.Pointer where
// reflect declares *abi.Type), and a bridge exists for one such pull shape: linknameForwardBridgeShapes names it, and
// a pull of any other shape is not forwarded (it stays the bodyless partial, which compiles and throws if called).
//
// reflect.typedmemmove (C45 TYPEDMEMMOVE-FORWARD, train 34): github.com/modern-go/reflect2's unsafe_link.go pulls it
// (`//go:linkname typedmemmove reflect.typedmemmove`) for UnsafeStructField.Set and UnsafeSet, which json-iterator
// reaches. reflect's own declaration is bodyless (runtime's mbarrier.go pushes reflect_typedmemmove into it) and stays
// the generator's throwing stub, so the pull was a NotImplementedException recover cannot catch. The bridge copies
// through reflect.NewAt's resolution and refuses BY NAME where a pointer names no storage it can resolve.
// TestLinknameForwardTargetsMatchGoSource verifies each entry: a forward row, a bodyless Go target, and a hand-owned
// public static bridge.
//
// reflect2's map and allocation pulls (T36 MAP-FORWARDS): mapiterinit, mapiternext, makemap, mapassign, mapaccess and
// unsafe_New, which json-iterator reaches for every map it encodes or decodes and for every key and element it
// decodes. Each was a throwing stub; each bridge answers through reflect's own map and allocation operations (MapRange,
// MakeMapWithSize, SetMapIndex, MapIndex, New) and refuses by name where a word names nothing it can resolve.
//
// reflect2's slice pulls, unsafe_NewArray and typedslicecopy, answer through MakeSlice, and SliceAt and Copy.
//
// The runtime rows answer through runtime's own companions (hash_impl.cs, memmove_impl.cs, cputicks_impl.cs,
// panic_impl.cs), for typehash through the hash of golib's map keys, and, for mallocgc, through a new byte slice: the one request it answers is the pullers' own, bytes
// with no type.
var linknameForwardBridges = map[string]string{
	"reflect.typedmemmove": "reflect.GoLinknameTypedmemmove",
	"reflect.mapiterinit":  "reflect.GoLinknameMapiterinit",
	"reflect.mapiternext":  "reflect.GoLinknameMapiternext",
	"reflect.makemap":      "reflect.GoLinknameMakemap",
	"reflect.mapassign":    "reflect.GoLinknameMapassign",
	"reflect.mapaccess":    "reflect.GoLinknameMapaccess",
	"reflect.unsafe_New":   "reflect.GoLinknameUnsafeNew",
	"reflect.typelinks":    "reflect.GoLinknameTypelinks",
	"syscall.getsockopt":   "syscall.GoLinknameGetsockopt",
	"syscall.setsockopt":   "syscall.GoLinknameSetsockopt",

	"reflect.unsafe_NewArray": "reflect.GoLinknameUnsafeNewArray",
	"reflect.typedslicecopy":  "reflect.GoLinknameTypedslicecopy",

	"runtime.memhash":              "runtime.GoLinknameMemhash",
	"runtime.strhash":              "runtime.GoLinknameStrhash",
	"runtime.typehash":             "runtime.GoLinknameTypehash",
	"runtime.nanotime":             "runtime.GoLinknameNanotime",
	"runtime.cputicks":             "runtime.GoLinknameCputicks",
	"runtime.memclrNoHeapPointers": "runtime.GoLinknameMemclrNoHeapPointers",
	"runtime.memmove":              "runtime.GoLinknameMemmove",
	"runtime.mallocgc":             "runtime.GoLinknameMallocgc",
	"runtime.throw":                "runtime.GoLinknameThrow",
}

// linknameForwardPushOnly names linknameForwardBridges rows whose target Go's reflect does NOT DECLARE at all: the
// runtime still pushes a body to the name (`//go:linkname reflect_mapiterinit reflect.mapiterinit`), kept, in the
// runtime's own words, "for users of //go:linkname from before Go 1.24", and reflect2 is one of them. The value is the
// one GOROOT file whose two-arg directives may admit the row; TestLinknameForwardTargetsMatchGoSource reads the
// directive there, at the corpus pin, and refuses a row that file does not push (COORD's T36 ruling (c): the class
// admits only names runtime/linkname_shim.go actually pushes).
var linknameForwardPushOnly = map[string]string{
	"reflect.mapiterinit": "runtime/linkname_shim.go",
	"reflect.mapiternext": "runtime/linkname_shim.go",
}

// linknameForwardBridgeOverBody names the linknameForwardBridges rows whose Go target HAS a body. reflect.mapassign
// is real Go over the bodyless mapassign0, under a one-arg handle, but it takes reflect's *abi.Type where reflect2
// passes an unsafe.Pointer, so the converter's own emission is not callable from the pull and the bridge answers it.
// syscall.getsockopt takes a *_Socklen where golang.org/x/net passes a *uint32, which is the same case.
// syscall.setsockopt's own signature is the puller's, and it is here so that the pair is answered in one place and the
// generated wrapper keeps its Go access. Explicit rows naming the target, never a general loosening of the bodyless
// rule (COORD's T36 ruling (c)). The runtime rows: mallocgc's body is Go's own allocator over memory a managed process
// does not have, typehash's walks a value's memory by its type, throw's is hand-owned (panic_impl.cs), cputicks has a body on some architectures and none on others,
// and nanotime stands with them so that the runtime's own functions keep their Go access.
var linknameForwardBridgeOverBody = map[string]bool{
	"reflect.mapassign":  true,
	"syscall.getsockopt": true,
	"syscall.setsockopt": true,
	"runtime.typehash":   true,
	"runtime.nanotime":   true,
	"runtime.cputicks":   true,
	"runtime.mallocgc":   true,
	"runtime.throw":      true,
}

// linknameBridgeIterWords is a linknameForwardBridgeShapes parameter element that is not a basic kind: a pointer to a
// struct whose first two fields are unsafe.Pointer words. It is Go's own map-iterator contract for these pulls
// (runtime/linkname_shim.go's linknameIter: "Fields from hiter", key then elem, ahead of the real iterator); reflect2's
// hiter declares the same two words first, and its HasNext reads `key != nil`. The forwarder passes the iterator box
// and a ref to each of the two words, in the puller's own field names, so the bridge writes the words Go writes.
const linknameBridgeIterWords types.BasicKind = -1

// linknameBridgePointerSlice and linknameBridgeInt32Slices are linknameForwardBridgeShapes result elements that are not
// basic kinds: []unsafe.Pointer and [][]int32, typelinks' sections and offsets. Each is the same golib slice type on
// both sides of the forward, so the result passes through unchanged.
const (
	linknameBridgePointerSlice types.BasicKind = -2
	linknameBridgeInt32Slices  types.BasicKind = -3
)

// linknameBridgeUint32Pointer is a linknameForwardBridgeShapes parameter element, a *uint32, and linknameBridgeError a
// result element, Go's error: golang.org/x/net's own declarations of the socket option pulls carry both. Each is the
// same golib type on both sides of the forward.
const (
	linknameBridgeUint32Pointer types.BasicKind = -4
	linknameBridgeError         types.BasicKind = -5
)

// linknameBridgeSliceHeader is a linknameForwardBridgeShapes parameter element that is not a basic kind: a struct laid
// out as Go's slice header (an unsafe.Pointer, then two ints), passed by value. reflect's own typedslicecopy takes
// internal/unsafeheader's Slice there and reflect2 passes its own sliceHeader, one layout under two names. The
// forwarder passes the header's Data and Len, which are the words Go's typedslicecopy reads.
const linknameBridgeSliceHeader types.BasicKind = -6

// linknameBridgeShape is the one pull shape a linknameForwardBridges bridge answers: the puller's parameter kinds and
// result kinds, in order, with no variadic.
type linknameBridgeShape struct {
	params  []types.BasicKind
	results []types.BasicKind
}

// linknameForwardBridgeShapes is the one pull shape each linknameForwardBridges bridge answers. Go accepts any
// signature for a pull, so a puller may declare another (a typed first parameter, `t *rtype`); forwarding that to the
// bridge would not compile, since nothing converts a ж<T> to unsafe.Pointer, so funcLinknameForward forwards only a
// pull of exactly this shape (P3, C45 TYPEDMEMMOVE-FORWARD review). Each row is the puller's own declaration: reflect2's
// for the reflect rows, golang.org/x/net's for the syscall rows.
var linknameForwardBridgeShapes = map[string]linknameBridgeShape{
	// func typedmemmove(rtype unsafe.Pointer, dst, src unsafe.Pointer)
	"reflect.typedmemmove": {params: []types.BasicKind{types.UnsafePointer, types.UnsafePointer, types.UnsafePointer}},
	// func mapiterinit(rtype unsafe.Pointer, m unsafe.Pointer, it *hiter)
	"reflect.mapiterinit": {params: []types.BasicKind{types.UnsafePointer, types.UnsafePointer, linknameBridgeIterWords}},
	// func mapiternext(it *hiter)
	"reflect.mapiternext": {params: []types.BasicKind{linknameBridgeIterWords}},
	// func makemap(rtype unsafe.Pointer, cap int) (m unsafe.Pointer)
	"reflect.makemap": {params: []types.BasicKind{types.UnsafePointer, types.Int}, results: []types.BasicKind{types.UnsafePointer}},
	// func mapassign(rtype unsafe.Pointer, m unsafe.Pointer, key unsafe.Pointer, val unsafe.Pointer)
	"reflect.mapassign": {params: []types.BasicKind{types.UnsafePointer, types.UnsafePointer, types.UnsafePointer, types.UnsafePointer}},
	// func mapaccess(rtype unsafe.Pointer, m unsafe.Pointer, key unsafe.Pointer) (val unsafe.Pointer)
	"reflect.mapaccess": {params: []types.BasicKind{types.UnsafePointer, types.UnsafePointer, types.UnsafePointer}, results: []types.BasicKind{types.UnsafePointer}},
	// func unsafe_New(rtype unsafe.Pointer) unsafe.Pointer
	"reflect.unsafe_New": {params: []types.BasicKind{types.UnsafePointer}, results: []types.BasicKind{types.UnsafePointer}},
	// func unsafe_NewArray(rtype unsafe.Pointer, length int) unsafe.Pointer
	"reflect.unsafe_NewArray": {params: []types.BasicKind{types.UnsafePointer, types.Int}, results: []types.BasicKind{types.UnsafePointer}},
	// func typedslicecopy(elemType unsafe.Pointer, dst, src sliceHeader) int
	"reflect.typedslicecopy": {params: []types.BasicKind{types.UnsafePointer, linknameBridgeSliceHeader, linknameBridgeSliceHeader}, results: []types.BasicKind{types.Int}},
	// func typelinks2() (sections []unsafe.Pointer, offset [][]int32)
	"reflect.typelinks": {params: []types.BasicKind{}, results: []types.BasicKind{linknameBridgePointerSlice, linknameBridgeInt32Slices}},
	// func syscall_getsockopt(s, level, name int, val unsafe.Pointer, vallen *uint32) error
	"syscall.getsockopt": {params: []types.BasicKind{types.Int, types.Int, types.Int, types.UnsafePointer, linknameBridgeUint32Pointer}, results: []types.BasicKind{linknameBridgeError}},
	// func syscall_setsockopt(s, level, name int, val unsafe.Pointer, vallen uintptr) error
	"syscall.setsockopt": {params: []types.BasicKind{types.Int, types.Int, types.Int, types.UnsafePointer, types.Uintptr}, results: []types.BasicKind{linknameBridgeError}},
	// func memhash(p unsafe.Pointer, h, s uintptr) uintptr
	"runtime.memhash": {params: []types.BasicKind{types.UnsafePointer, types.Uintptr, types.Uintptr}, results: []types.BasicKind{types.Uintptr}},
	// func strhash(p unsafe.Pointer, h uintptr) uintptr
	"runtime.strhash": {params: []types.BasicKind{types.UnsafePointer, types.Uintptr}, results: []types.BasicKind{types.Uintptr}},
	// func typehash(t uintptr, p unsafe.Pointer, h uintptr) uintptr
	"runtime.typehash": {params: []types.BasicKind{types.Uintptr, types.UnsafePointer, types.Uintptr}, results: []types.BasicKind{types.Uintptr}},
	// func nanotime() int64
	"runtime.nanotime": {params: []types.BasicKind{}, results: []types.BasicKind{types.Int64}},
	// func cputicks() int64
	"runtime.cputicks": {params: []types.BasicKind{}, results: []types.BasicKind{types.Int64}},
	// func memclrNoHeapPointers(p unsafe.Pointer, n uintptr)
	"runtime.memclrNoHeapPointers": {params: []types.BasicKind{types.UnsafePointer, types.Uintptr}},
	// func memmove(to, from unsafe.Pointer, n uintptr)
	"runtime.memmove": {params: []types.BasicKind{types.UnsafePointer, types.UnsafePointer, types.Uintptr}},
	// func mallocgc(size uintptr, typ unsafe.Pointer, needzero bool) unsafe.Pointer
	"runtime.mallocgc": {params: []types.BasicKind{types.Uintptr, types.UnsafePointer, types.Bool}, results: []types.BasicKind{types.UnsafePointer}},
	// func throw(s string)
	"runtime.throw": {params: []types.BasicKind{types.String}},
}

// linknameBridgeShapeHolds reports whether a pull's own declaration has the one shape its bridge answers.
func (v *Visitor) linknameBridgeShapeHolds(funcDecl *ast.FuncDecl, target string) bool {
	shape, hasShape := linknameForwardBridgeShapes[target]

	if !hasShape || v.info == nil {
		return false
	}

	funcObj, isFunc := v.info.Defs[funcDecl.Name].(*types.Func)

	if !isFunc {
		return false
	}

	return linknameSignatureHasShape(funcObj.Type().(*types.Signature), shape)
}

// linknameSignatureHasShape reports whether signature is exactly shape: the same parameter and result kinds, in order,
// and not variadic.
func linknameSignatureHasShape(signature *types.Signature, shape linknameBridgeShape) bool {
	if signature.Variadic() || signature.Params().Len() != len(shape.params) || signature.Results().Len() != len(shape.results) {
		return false
	}

	for i, kind := range shape.params {
		if kind == linknameBridgeIterWords {
			if _, _, ok := linknameIterWordFields(signature.Params().At(i).Type()); !ok {
				return false
			}

			continue
		}

		if kind == linknameBridgeSliceHeader {
			if _, _, ok := linknameSliceHeaderFields(signature.Params().At(i).Type()); !ok {
				return false
			}

			continue
		}

		if kind == linknameBridgeUint32Pointer {
			pointer, isPointer := types.Unalias(signature.Params().At(i).Type()).(*types.Pointer)

			if !isPointer || !isBasicKind(pointer.Elem(), types.Uint32) {
				return false
			}

			continue
		}

		if !isBasicKind(signature.Params().At(i).Type(), kind) {
			return false
		}
	}

	for i, kind := range shape.results {
		if !linknameResultHasKind(signature.Results().At(i).Type(), kind) {
			return false
		}
	}

	return true
}

// linknameResultHasKind reports whether t is a linknameForwardBridgeShapes result element: a basic kind, or one of the
// slice elements linknameBridgePointerSlice and linknameBridgeInt32Slices name.
func linknameResultHasKind(t types.Type, kind types.BasicKind) bool {
	switch kind {
	case linknameBridgePointerSlice:
		return isSliceOf(t, func(elem types.Type) bool { return isBasicKind(elem, types.UnsafePointer) })
	case linknameBridgeInt32Slices:
		return isSliceOf(t, func(elem types.Type) bool {
			return isSliceOf(elem, func(inner types.Type) bool { return isBasicKind(inner, types.Int32) })
		})
	case linknameBridgeError:
		return types.Identical(t, types.Universe.Lookup("error").Type())
	}

	return isBasicKind(t, kind)
}

// isSliceOf reports whether t is an unnamed slice whose element satisfies elem.
func isSliceOf(t types.Type, elem func(types.Type) bool) bool {
	slice, isSlice := types.Unalias(t).(*types.Slice)

	return isSlice && elem(slice.Elem())
}

// isBasicKind reports whether t is the basic type of kind (an unnamed basic type, as the pull declares it).
func isBasicKind(t types.Type, kind types.BasicKind) bool {
	basic, isBasic := types.Unalias(t).(*types.Basic)

	return isBasic && basic.Kind() == kind
}

// linknameIterWordFields answers the linknameBridgeIterWords element: t is a pointer to a struct whose first two
// fields are unsafe.Pointer, and the answer is those two fields' names, the iterator's key and elem words.
func linknameIterWordFields(t types.Type) (key string, elem string, ok bool) {
	pointer, isPointer := types.Unalias(t).(*types.Pointer)

	if !isPointer {
		return "", "", false
	}

	structType, isStruct := pointer.Elem().Underlying().(*types.Struct)

	if !isStruct || structType.NumFields() < 2 {
		return "", "", false
	}

	for i := 0; i < 2; i++ {
		if !isBasicKind(structType.Field(i).Type(), types.UnsafePointer) {
			return "", "", false
		}
	}

	return structType.Field(0).Name(), structType.Field(1).Name(), true
}

// linknameSliceHeaderFields answers the linknameBridgeSliceHeader element: t is a struct laid out as Go's slice header,
// and the answer is the names of its first two fields, Data and Len.
func linknameSliceHeaderFields(t types.Type) (data string, length string, ok bool) {
	structType, isStruct := t.Underlying().(*types.Struct)

	if !isStruct || structType.NumFields() != 3 || !isBasicKind(structType.Field(0).Type(), types.UnsafePointer) ||
		!isBasicKind(structType.Field(1).Type(), types.Int) || !isBasicKind(structType.Field(2).Type(), types.Int) {
		return "", "", false
	}

	return structType.Field(0).Name(), structType.Field(1).Name(), true
}

// linknameBridgeWordArgs is the forwarder's argument rewrite for a bridge whose shape carries a parameter element that
// is not a basic kind. At a linknameBridgeIterWords position the bridge takes the iterator box and a ref to each of its
// two words (`it, ref it.Value.key, ref it.Value.value`), at a linknameBridgeSliceHeader position the header's Data and
// Len (`dst.Data, dst.Len`). Keyed by the bridge's function name, which is unique among the bridges. The answer is a
// function per position from the argument's name to its rendering, nil when the forward is not such a bridge.
func linknameBridgeWordArgs(signature *types.Signature, targetFunc string) map[int]func(name string) string {
	for target, bridge := range linknameForwardBridges {
		if !strings.HasSuffix(bridge, "."+targetFunc) {
			continue
		}

		var renderings map[int]func(name string) string

		for i, kind := range linknameForwardBridgeShapes[target].params {
			if i >= signature.Params().Len() {
				break
			}

			var rendering func(name string) string

			switch kind {
			case linknameBridgeIterWords:
				if key, elem, ok := linknameIterWordFields(signature.Params().At(i).Type()); ok {
					rendering = func(name string) string {
						return fmt.Sprintf("%s, ref %s.Value.%s, ref %s.Value.%s", name, name, getSanitizedIdentifier(key), name, getSanitizedIdentifier(elem))
					}
				}
			case linknameBridgeSliceHeader:
				if data, length, ok := linknameSliceHeaderFields(signature.Params().At(i).Type()); ok {
					rendering = func(name string) string {
						return fmt.Sprintf("%s.%s, %s.%s", name, getSanitizedIdentifier(data), name, getSanitizedIdentifier(length))
					}
				}
			}

			if rendering == nil {
				continue
			}

			if renderings == nil {
				renderings = map[int]func(name string) string{}
			}

			renderings[i] = rendering
		}

		return renderings
	}

	return nil
}

// xsysDarwinLibcTwins maps each pull golang.org/x/sys makes of syscall's darwin libc family to the PUBLIC
// syscall function that is the same call (darwin-xsys-libc, 2026-10-03). x/sys reaches libc on darwin through
// seven bodyless declarations (syscall_darwin_libSystem.go: `//go:linkname syscall_syscall syscall.syscall`
// and six siblings), and Go authorizes them on the PUSHING side: runtime/sys_darwin.go defines each body
// under "golang.org/x/sys linknames syscall_syscall". Without a forward they were throwing stubs, and the
// README walkthrough's app died in fatih/color's type initializer on both mac legs (unix.ioctlPtr ->
// syscall_syscall; release-smoke 37136808066).
//
// The targets themselves stay internal: they are hand-owned partials in the darwin flavor
// (syscall_darwin_impl.cs), and C# requires a partial's two halves to agree on accessibility, so widening
// them would move the corpus. Each has a public twin there that issues the SAME libc call under the SAME
// failure rule -- Syscall/Syscall6/Syscall9/RawSyscall/RawSyscall6 (low 32 bits == -1), and the two doors
// darwin increment 10 (a) opened for the rules with no exported twin, GoSyscall6X (all 64 bits) and
// GoSyscallPtr (NULL) -- and every pull's signature is identical to its twin's (x/sys's Errno is
// `type Errno = syscall.Errno`). The forward is scoped to x/sys's package paths because
// internal/syscall/unix declares five of the same pulls and answers them with its own hand-owned
// net_darwin_impl.cs, which a forwarder would duplicate.
var xsysDarwinLibcTwins = map[string]string{
	"syscall.syscall":     "syscall.Syscall",
	"syscall.syscall6":    "syscall.Syscall6",
	"syscall.syscall9":    "syscall.Syscall9",
	"syscall.rawSyscall":  "syscall.RawSyscall",
	"syscall.rawSyscall6": "syscall.RawSyscall6",
	"syscall.syscall6X":   "syscall.GoSyscall6X",
	"syscall.syscallPtr":  "syscall.GoSyscallPtr",
}

// isXSysPackagePath reports whether pkgPath is golang.org/x/sys or one of its packages, as a module or as
// the standard library's vendored copy.
func isXSysPackagePath(pkgPath string) bool {
	for _, root := range []string{"golang.org/x/sys", "vendor/golang.org/x/sys"} {
		if pkgPath == root || strings.HasPrefix(pkgPath, root+"/") {
			return true
		}
	}

	return false
}

// linknameForwardDefinitionSources is the reverse index of linknameForwardDefinitions: the set of
// definitions ("<pkgPath>.<funcName>") a forwarder calls, so packageFuncAccess can emit each public.
// The definition's own two-arg directive is Go's authorization for the pull, in the place a one-arg
// handle carries it for an ordinary row. Built once from the registry so the two can never disagree.
var linknameForwardDefinitionSources = func() map[string]bool {
	sources := map[string]bool{}

	for _, definition := range linknameForwardDefinitions {
		sources[definition] = true
	}

	return sources
}()

// linknameForwardBuiltins is the whitelist of cross-package //go:linkname PULL targets whose
// implementation is a golib BUILTIN — a compiler intrinsic Go defines in the runtime and links
// into another package by symbol, for which golib carries the real C# implementation. The map
// value is the golib builtin's C# name, which the forwarder spells `builtin.<name>(args)` (the alias
// funcLinknameForward returns is "builtin"), so no Go declaration can capture the call. The
// canonical case is maps.clone — Go implements it as runtime.mapclone (`//go:linkname mapclone
// maps.clone`) and the maps package pulls it as a bodyless `func clone(m any) any`; golib's
// builtin.mapclone returns a shallow, independent clone of the boxed map. Extend this set when a
// new linkname intrinsic gains a golib builtin implementation.
var linknameForwardBuiltins = map[string]string{
	"maps.clone": "mapclone",
}

// funcLinknameForward recognizes a bodyless function carrying a `//go:linkname <thisFunc>
// <pkgpath>.<targetFunc>` directive whose target is a hand-implemented native function
// (linknameForwardTargets). It returns the C# alias for the target package (the last path segment,
// the `using <name> = <name>_package;` alias the importing file emits) and the target function name,
// so the converter can emit a forwarder call to it instead of a throwing stub.
func (v *Visitor) funcLinknameForward(funcDecl *ast.FuncDecl) (alias string, targetFunc string, ok bool) {
	if funcDecl.Name == nil {
		return "", "", false
	}

	// //go:linkname <local> <pkgpath>.<func>
	target := linknamePullTarget(funcDecl)

	if target == "" {
		return v.xsysDarwinLibcTwinForward(funcDecl.Name.Name)
	}

	// A linkname target implemented as a golib BUILTIN forwards as `builtin.<name>(args)`: the
	// plumbing names are always qualified, so no Go declaration can capture the call (golibCall.go)
	// (maps.clone → mapclone, Go's runtime.mapclone shallow-clone intrinsic).
	if builtin, isBuiltin := linknameForwardBuiltins[target]; isBuiltin {
		return "builtin", builtin, true
	}

	// golang.org/x/sys's darwin libc pulls forward to syscall's PUBLIC twin of each target (see
	// xsysDarwinLibcTwins). Only x/sys and its vendored copy: they are the pullers Go authorizes.
	if twin, isTwin := xsysDarwinLibcTwins[target]; isTwin && isXSysPackagePath(currentPackagePath) {
		dot := strings.LastIndex(twin, ".")

		return v.linknameTargetAlias(twin[:dot], funcDecl), twin[dot+1:], true
	}

	if !linknameForwardTargets[target] {
		return "", "", false
	}

	// A package that answers this pull in its own companion keeps that body.
	if _, hasOwnBody := linknameForwardOwnBodies[target][currentPackagePath]; hasOwnBody {
		return "", "", false
	}

	// A symbol Go defines under another name forwards to that definition, whose value also
	// carries the package: a method-shaped symbol (time.Time.abs) has no package at its last dot.
	if definition, isDefined := linknameForwardDefinitions[target]; isDefined {
		target = definition
	} else if bridge, isBridge := linknameForwardBridges[target]; isBridge {
		// A bodyless target the managed model answers with a hand-owned public bridge (linknameForwardBridges),
		// for the one pull shape it answers (linknameForwardBridgeShapes); any other shape is not forwarded.
		if !v.linknameBridgeShapeHolds(funcDecl, target) {
			return "", "", false
		}

		target = bridge
	} else if !v.linknamePullFitsTarget(funcDecl, target) {
		return "", "", false
	}

	dot := strings.LastIndex(target, ".")

	return v.linknameTargetAlias(target[:dot], funcDecl), getSanitizedFunctionName(target[dot+1:]), true
}

// xsysDarwinLibcTwinForward finds a twin-forwarded x/sys pull whose directive is NOT in the declaration's
// doc comment. Go reads a //go:linkname anywhere in the file, and x/sys writes these seven in a block of
// their own after the declarations (syscall_darwin_libSystem.go; the vendored x/sys/cpu likewise), so the
// doc-comment reading above never sees them. The file-wide search is confined to xsysDarwinLibcTwins in
// x/sys's own package paths, so no other declaration's emission can move through it.
func (v *Visitor) xsysDarwinLibcTwinForward(name string) (alias string, targetFunc string, ok bool) {
	if !isXSysPackagePath(currentPackagePath) {
		return "", "", false
	}

	twin, isTwin := xsysDarwinLibcTwins[linknamePullDirectives[name]]

	if !isTwin {
		return "", "", false
	}

	dot := strings.LastIndex(twin, ".")

	return v.linknameTargetAlias(twin[:dot], nil), twin[dot+1:], true
}

// linknameTargetAlias returns the qualifier a linkname forwarder must spell to reach pkgPath's
// package class from THIS file, and queues pkgPath for a project reference.
//
// The C# using-alias is whatever THIS file actually emitted for the target package — never the bare
// last path segment. When the package name collides with a namespace segment the collision analysis
// renames the alias (sync's oncefunc_test.go emits `using Δruntime = runtime_package;` because the
// bare `runtime` would bind the `go.runtime` NAMESPACE), and a forwarder spelled `runtime.<fn>` is
// then CS0234. An explicit `import r "runtime"` is recorded in importPathAliases; otherwise the
// canonical alias (which importQualifier has already renamed if needed) is what visitImportSpec
// emitted.
//
// A linkname edge can be the ONLY edge to the target package — `time/tzdata` imports errors, syscall
// and unsafe, never `time`, yet its `init()` calls `time.registerLoadFromEmbeddedTZData`. Queue the
// path so the PROJECT reference is emitted; for a package the file already imports this is a no-op.
// (The var-pull arm does the same — see visitValueSpec's varLinknamePull site.)
func (v *Visitor) linknameTargetAlias(pkgPath string, funcDecl *ast.FuncDecl) string {
	v.importQueue.Add(pkgPath)

	qualified := globalQualifyRooted(RootNamespace + "." + convertImportPathToNamespace(pkgPath, PackageSuffix))

	// A parameter of the alias's name hides it in the forwarder: `func loopbackIP(net string) net.IP`, tfo-go's pull.
	unlessHidden := func(alias string) string {
		if funcDecl == nil {
			return alias
		}

		for _, field := range funcDecl.Type.Params.List {
			for _, name := range field.Names {
				if getSanitizedIdentifier(name.Name) == alias {
					return qualified
				}
			}
		}

		return alias
	}

	if emitted, ok := v.importPathAliases[pkgPath]; ok && emitted != "" {
		return unlessHidden(emitted)
	}

	// No IMPORT SPEC means no `using` alias in this file, so the call must be fully qualified —
	// the same form the var pull's forwarding property uses, which resolves inside `namespace go;`
	// with no alias at all. A bare `time.` here would bind the `go.time` CHILD NAMESPACE (tzdata's
	// own), not the package class: CS0234.
	if !v.canonicalAliasImported.Contains(pkgPath) {
		return qualified
	}

	alias, _ := packageUsingAlias(pkgPath)

	return unlessHidden(emittedUsingAlias(alias))
}

// funcLinknamePush recognizes the CONSUMING side of a `//go:linkname` PUSH: a bodyless function
// under a one-arg `//go:linkname <thisFunc>` handle whose body another package supplies by naming
// it in a two-arg directive (`//go:linkname unique_runtime_registerUniqueMapCleanup
// unique.runtime_registerUniqueMapCleanup` in runtime/mgc.go). The handle is Go's authorization for
// the push and is required here, exactly as the pull arm requires the remote's handle.
//
// The push's disposition comes from linknamePushTargets, keyed by this declaration's own
// fully-qualified name — the converter cannot read the pushing package's directives while
// converting the consumer, and a bodyless one-arg-handle func is otherwise indistinguishable from
// an ordinary assembly stub. A LINKED entry returns the alias and name of the pushing definition,
// which packageFuncAccess has emitted public on the other side. An UNHONORABLE entry returns the
// recorded reason, and the caller emits a panicking stub naming both halves of the pair.
func (v *Visitor) funcLinknamePush(funcDecl *ast.FuncDecl) (alias string, targetFunc string, reason string, ok bool) {
	if funcDecl.Name == nil {
		return "", "", "", false
	}

	push, isPushed := linknamePushTargets[currentPackagePath+"."+funcDecl.Name.Name]

	if !isPushed {
		return "", "", "", false
	}

	// The declaration's own syntax must match the consumer shape the registry row records.
	if !v.linknamePushDeclMatches(funcDecl, push) {
		return "", "", "", false
	}

	if push.reason != "" {
		return "", "", fmt.Sprintf("//go:linkname push %s -> %s.%s is not honored: %s", push.source, currentPackagePath, funcDecl.Name.Name, push.reason), true
	}

	dot := strings.LastIndex(push.source, ".")

	return v.linknameTargetAlias(push.source[:dot], funcDecl), getSanitizedFunctionName(push.source[dot+1:]), "", true
}

// linknamePushDeclMatches reports whether a bodyless declaration's own syntax is the consumer shape
// its registry row records — Go's standard library pushes into THREE shapes and they are distinguished
// only by what the consumer writes above itself:
//
//   - the HANDLE shape (bareDecl false): a one-arg `//go:linkname <thisFunc>` directive, Go 1.23's
//     way of opening a symbol to a push (unique.runtime_registerUniqueMapCleanup);
//   - the BARE shape (bareDecl true): no `//go:linkname` directive at all, just a bodyless func and
//     usually a prose comment saying where the body lives (`func runtime_envs() []string // in
//     package runtime`). It predates the handle convention and is what syscall and os still use.
//   - the SELF-SYMBOL shape (selfSymbolPull true): a TWO-arg `//go:linkname <thisFunc>
//     <ownPkg>.<symbol>` whose target names the consumer's OWN package, for a symbol nothing in that
//     package defines — a local pull of a name another package pushes in. ONE member today
//     (runtime/pprof.pprof_cyclesPerSecond); a narrow extension, not general machinery.
//
// Requiring each row to match its recorded shape is what keeps this fail-closed: a mis-keyed row
// cannot quietly forward some unrelated bodyless declaration that happens to share the name, and a
// consumer carrying a two-arg directive naming ANOTHER package — which is a PULL, a different
// mechanism entirely — is rejected by all three arms. The self-symbol arm admits a two-arg directive
// ONLY when its target is the consumer's own package, which is precisely what a cross-package pull
// never is, so the widening cannot reach the mechanism it is distinguished from.
func (v *Visitor) linknamePushDeclMatches(funcDecl *ast.FuncDecl, push linknamePush) bool {
	hasHandle, hasDirective, hasSelfSymbol := false, false, false

	if funcDecl.Doc != nil {
		for _, comment := range funcDecl.Doc.List {
			fields := strings.Fields(comment.Text)

			if len(fields) == 0 || fields[0] != "//go:linkname" {
				continue
			}

			hasDirective = true

			// //go:linkname <thisFunc> — the one-arg handle, i.e. this declaration is open to a push.
			if len(fields) == 2 && fields[1] == funcDecl.Name.Name {
				hasHandle = true
			}

			// //go:linkname <thisFunc> <ownPkg>.<symbol> — the SELF-SYMBOL shape: a two-arg directive whose
			// target names the consumer's OWN package. The own-package test is what keeps this from reaching
			// an ordinary cross-package PULL, which stays refused by every arm.
			if len(fields) == 3 && fields[1] == funcDecl.Name.Name {
				if dot := strings.LastIndex(fields[2], "."); dot > 0 && fields[2][:dot] == currentPackagePath {
					hasSelfSymbol = true
				}
			}
		}
	}

	if push.selfSymbolPull {
		return hasSelfSymbol
	}

	if push.bareDecl {
		return !hasDirective
	}

	return hasHandle
}

// writeLinknamePanicStub emits the body of a `//go:linkname` push whose pushed body the managed
// model cannot honor: a `throw panic(...)` naming the pair and the reason. It is deliberately a Go
// PANIC rather than the PartialStubGenerator's NotImplementedException — the declaration is not an
// unimplemented assembly stub, it is a real Go contract this conversion has decided it cannot keep,
// and the message has to say which linkname pair and why so the first caller to hit it lands on the
// hand-own the row actually needs.
func (v *Visitor) writeLinknamePanicStub(reason string) {
	savedIndent := v.indentLevel
	v.indentLevel = 0

	v.writeOutputLn(" {%s%sthrow %s(\"go2cs: %s\");%s%s}", v.newline, v.indent(savedIndent+1), v.golibCall("panic"), reason, v.newline, v.indent(savedIndent))

	v.indentLevel = savedIndent
}

// linknameForwardArgName returns the C# identifier a parameter was emitted under in the forwarder's
// signature, so the forwarder can pass it through to the target. It mirrors the naming decisions of
// generateParametersSignature (blank/duplicate-blank synthesis, variable-analysis shadow renames,
// heap-box aliasing, variadic naming) so the argument matches the declared parameter exactly.
func (v *Visitor) linknameForwardArgName(param *types.Var, i int, dupBlank bool, variadic bool) string {
	if variadic {
		return getVariadicParamName(param)
	}

	paramName := param.Name()

	if paramName == "" || paramName == "_" {
		if dupBlank {
			return fmt.Sprintf("_%sp%d", ShadowVarMarker, i)
		}

		return "_"
	}

	if adjusted, ok := v.varNames[param]; ok && adjusted != "" {
		paramName = adjusted
	}

	if v.paramNeedsHeapBox(param) || v.funcLitHeapBoxParamNames.Contains(param.Name()) {
		return getHeapBoxParamName(param)
	}

	return getSanitizedIdentifier(paramName)
}

// writeLinknameForwarder emits the body of a cross-package //go:linkname forwarder: a call to
// `<alias>.<targetFunc>(args)` with the local parameters passed through and the results returned.
// Because the target and local signatures are linkname-compatible (structurally identical Go
// types), any nominal C# type difference is between `num:uintptr`-kind types on both sides, so a
// mismatch is bridged through `uintptr` — an integer/uintptr parameter is passed `(uintptr)p`, and
// an integer/uintptr result is returned `(LocalType)(uintptr)r`. Non-integer params/results
// (pointers, slices, strings) are the same golib type on both sides and pass through directly.
//
// That compatibility is the CALLER's precondition, never checked here. A linkname pull has it by Go's
// own link-time contract. A pure-JMP assembly trampoline (funcAsmTrampolineForward) proves only an
// identical FRAME, which two DIFFERENT pointer types satisfy (x/sys/unix's gettimeofday takes its own
// *Timeval and jumps to syscall's), so that caller checks the Go types before it reaches here and
// describes in `forward` what the call must adapt: pointer parameters bridged across layout-identical
// structs, and trailing target results the local signature does not return.
func (v *Visitor) writeLinknameForwarder(signature *types.Signature, alias string, targetFunc string, forward asmForward) {
	params := signature.Params()
	dupBlank := hasDuplicateBlankParams(params) || bodyUsesBlankDiscard(v.currentFuncDecl)
	args := make([]string, params.Len())
	locals := make([]string, params.Len())

	// An assembly sibling whose pointer parameters ref lowering rewrote takes `ref` at those positions.
	var refPositions map[int]bool

	if alias == "" {
		refPositions = v.asmForwardSiblingRefPositions()
	}

	wordArgs := linknameBridgeWordArgs(signature, targetFunc)

	for i := 0; i < params.Len(); i++ {
		param := params.At(i)
		name := v.linknameForwardArgName(param, i, dupBlank, signature.Variadic() && i == params.Len()-1)
		locals[i] = name

		// A bridge's iterator or slice-header parameter is passed as the words the bridge takes (linknameBridgeWordArgs).
		if rendering, isWords := wordArgs[i]; isWords {
			args[i] = rendering(name)
			continue
		}

		if refPositions[i] {
			args[i] = fmt.Sprintf("ref (%s).DerefOrNull()", name)
			continue
		}

		if v.isUintptrBridgeable(param.Type()) {
			name = "(uintptr)" + name
		}

		args[i] = name
	}

	if len(forward.bridges) > 0 || forward.r2OnError > 0 {
		v.writeAdaptedForwarder(signature, alias, targetFunc, forward, args, locals)
		return
	}

	// An empty alias signals a member of this package's own class (an assembly sibling); any other
	// alias is the target package's using-alias (`syscall.loadlibrary`), or "builtin" for a golib
	// builtin target (`builtin.mapclone`).
	call := fmt.Sprintf("%s(%s)", targetFunc, strings.Join(args, ", "))

	if alias != "" {
		call = fmt.Sprintf("%s.%s(%s)", alias, targetFunc, strings.Join(args, ", "))
	}

	results := signature.Results()

	savedIndent := v.indentLevel
	v.indentLevel = 0

	bodyIndent := v.indent(savedIndent + 1)
	closeIndent := v.indent(savedIndent)

	var body strings.Builder
	body.WriteString(" {")
	body.WriteString(v.newline)

	switch results.Len() {
	case 0:
		body.WriteString(fmt.Sprintf("%s%s;", bodyIndent, call))
	case 1:
		body.WriteString(fmt.Sprintf("%sreturn %s;", bodyIndent, v.bridgeLinknameResult(call, results.At(0).Type())))
	default:
		names := make([]string, results.Len())
		bridged := make([]string, results.Len())

		for i := 0; i < results.Len(); i++ {
			names[i] = fmt.Sprintf("%s%d", TempVarMarker, i+1)
			bridged[i] = v.bridgeLinknameResult(names[i], results.At(i).Type())
		}

		body.WriteString(fmt.Sprintf("%svar (%s) = %s;", bodyIndent, strings.Join(names, ", "), call))
		body.WriteString(v.newline)
		body.WriteString(fmt.Sprintf("%sreturn (%s);", bodyIndent, strings.Join(bridged, ", ")))
	}

	body.WriteString(v.newline)
	body.WriteString(closeIndent)
	body.WriteString("}")

	v.writeOutputLn("%s", body.String())
	v.indentLevel = savedIndent
}

// writeAdaptedForwarder emits a forwarder whose call needs adapting beyond writeLinknameForwarder's
// pass-through. Each bridged pointer parameter goes through a box of the TARGET's pointee type: the
// fields are copied in before the call and back out after it (a nil local pointer passes a nil box and
// copies nothing). The call's results are taken into temps, including any trailing ones the local
// signature drops, so the copy-back runs before the return.
func (v *Visitor) writeAdaptedForwarder(signature *types.Signature, alias string, targetFunc string, forward asmForward, args []string, locals []string) {
	savedIndent := v.indentLevel
	v.indentLevel = 0

	bodyIndent := v.indent(savedIndent + 1)
	innerIndent := v.indent(savedIndent + 2)
	closeIndent := v.indent(savedIndent)

	var pre, post []string

	for i := 0; i < len(args); i++ {
		bridge, bridged := forward.bridges[i]

		if !bridged {
			continue
		}

		local := locals[i]
		box := fmt.Sprintf("%sb%d", TempVarMarker, i+1)
		value := fmt.Sprintf("%sv%d", TempVarMarker, i+1)
		boxType := v.getCSharpTypeName(types.NewPointer(bridge.targetPointee))
		pointeeType := v.getCSharpTypeName(bridge.targetPointee)

		pre = append(pre,
			fmt.Sprintf("%s%s %s = default;", bodyIndent, boxType, box),
			fmt.Sprintf("%sif (%s != nil) {", bodyIndent, local),
			fmt.Sprintf("%sref var %s = ref %s(new %s(), out %s);", innerIndent, value, v.heapIntrinsicName(), pointeeType, box))

		post = append(post, fmt.Sprintf("%sif (%s != nil) {", bodyIndent, local))

		for _, field := range bridge.fields {
			name := getSanitizedIdentifier(field)
			pre = append(pre, fmt.Sprintf("%s%s.%s = %s.Value.%s;", innerIndent, value, name, local, name))
			post = append(post, fmt.Sprintf("%s%s.Value.%s = %s.Value.%s;", innerIndent, local, name, box, name))
		}

		pre = append(pre, bodyIndent+"}")
		post = append(post, bodyIndent+"}")
		args[i] = box
	}

	call := fmt.Sprintf("%s(%s)", targetFunc, strings.Join(args, ", "))

	if alias != "" {
		call = fmt.Sprintf("%s.%s(%s)", alias, targetFunc, strings.Join(args, ", "))
	}

	results := signature.Results()
	targetResults := results.Len()

	if forward.r2OnError > 0 {
		targetResults++ // errno
	}

	names := make([]string, targetResults)

	for i := range names {
		names[i] = fmt.Sprintf("%s%d", TempVarMarker, i+1)
	}

	var body strings.Builder
	body.WriteString(" {")

	for _, line := range pre {
		body.WriteString(v.newline + line)
	}

	switch targetResults {
	case 0:
		body.WriteString(fmt.Sprintf("%s%s%s;", v.newline, bodyIndent, call))
	case 1:
		body.WriteString(fmt.Sprintf("%s%svar %s = %s;", v.newline, bodyIndent, names[0], call))
	default:
		body.WriteString(fmt.Sprintf("%s%svar (%s) = %s;", v.newline, bodyIndent, strings.Join(names, ", "), call))
	}

	for _, line := range post {
		body.WriteString(v.newline + line)
	}

	switch results.Len() {
	case 0:
	case 1:
		body.WriteString(fmt.Sprintf("%s%sreturn %s;", v.newline, bodyIndent, v.bridgeLinknameResult(names[0], results.At(0).Type())))
	default:
		bridged := make([]string, results.Len())

		for i := range bridged {
			bridged[i] = v.bridgeLinknameResult(names[i], results.At(i).Type())
		}

		result := fmt.Sprintf("(%s)", strings.Join(bridged, ", "))

		if forward.r2OnError > 0 {
			errno := "(uintptr)" + names[targetResults-1]
			result = fmt.Sprintf("%s == 0 ? %s : ((uintptr)0 - %s, %s)", errno, result, errno, locals[forward.r2OnError])
		}

		body.WriteString(fmt.Sprintf("%s%sreturn %s;", v.newline, bodyIndent, result))
	}

	body.WriteString(v.newline)
	body.WriteString(closeIndent)
	body.WriteString("}")

	v.writeOutputLn("%s", body.String())
	v.indentLevel = savedIndent
}

// bridgeLinknameResult wraps a target-call result expression so it matches the local result type:
// an integer/uintptr result is cast through `uintptr` (`(LocalType)(uintptr)expr`), covering the
// nominal difference between two `num:uintptr` types across the linkname; any other type is the
// same golib type on both sides and passes through unchanged.
func (v *Visitor) bridgeLinknameResult(expr string, localType types.Type) string {
	if v.isUintptrBridgeable(localType) {
		return fmt.Sprintf("(%s)(uintptr)%s", v.getCSharpTypeName(localType), expr)
	}

	return expr
}

// isUintptrBridgeable reports whether t is an integer/uintptr-kind type — one that converts to and
// from `uintptr`, so a linkname forwarder can bridge a nominal mismatch between two such types.
func (v *Visitor) isUintptrBridgeable(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)

	// UINTPTR-KIND only, not every integer. The bridge exists because a linkname pair can name
	// the same uintptr-shaped value under two different NOMINAL types (x/sys/windows's `Handle`
	// / `Errno` vs syscall's `uintptr`), which C# will not convert implicitly. A SIZED integer
	// (int32/int64/…) is the same C# type on both sides and needs no bridge — casting it through
	// uintptr instead narrows it on 32-bit and does not even bind (`(uintptr)timeout` handed to
	// an `int64` parameter, sync's runtime.blockUntilEmptyFinalizerQueue pull, CS1503).
	return ok && basic.Kind() == types.Uintptr
}
