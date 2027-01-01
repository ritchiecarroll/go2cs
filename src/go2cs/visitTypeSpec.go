// visitTypeSpec.go - Gbtc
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
	"regexp"
	"strings"

	"golang.org/x/tools/go/packages"
)

func (v *Visitor) visitTypeSpec(typeSpec *ast.TypeSpec, doc *ast.CommentGroup) {
	// Go checks a type named `_` and then forgets it: no code can name it, and a package may declare any number, most
	// often to check a size when it compiles, `type _ [16 - unsafe.Sizeof(T{})]byte`. As a C# type, a second `_` in
	// the package is a duplicate, and the generated constructor `_(…)` does not parse. The Go text stays as a comment.
	if isBlank(typeSpec.Name) {
		v.writeBlankTypeComment(typeSpec, doc)
		return
	}

	name := v.getIdentName(typeSpec.Name)
	identType := v.getIdentType(typeSpec.Name)

	// The interfaces the type meets only through an unexported method another package's embed promotes to it are
	// recorded once the declaration is written (sealedThroughEmbed.go).
	if !typeSpec.Assign.IsValid() {
		defer v.recordSealedThroughEmbed(identType)
	}

	// A generic type's own witness parameters are in scope while its declaration emits (shapeWitness.go).
	if named, ok := identType.(*types.Named); ok && named.TypeParams() != nil && shapeWitnessDeclFor(named.Obj()) != nil {
		savedOwner := v.shapeWitnessTypeOwner
		v.shapeWitnessTypeOwner = named
		defer func() { v.shapeWitnessTypeOwner = savedOwner }()
	}

	// A defined type whose name COLLIDES with a method name (go/ast's `type Filter func(string)
	// bool` vs `(CommentMap).Filter`) is Δ-prefixed at every USE (convIdent →
	// getSanitizedIdentifier), but getIdentName returns the raw name — so the DECLARATION
	// emitted a bare `delegate … Filter` that both duplicated the method (CS0102) and was
	// unreachable from the ΔFilter uses (CS0246 ×14). Match the declaration to the uses. Manual
	// types already record the Δ form explicitly (below), so this covers the auto-emitted kinds.
	// A C type cmd/cgo declared is declared under its C name in the pseudo-package, and a C typedef's alias under its
	// `Cꓸ` spelling (cgoPseudoPackage.go).
	if reference, isCgo := cgoPseudoPackageReference(typeSpec.Name.Name); isCgo {
		name = reference
	}

	if nameCollisions[typeSpec.Name.Name] {
		name = getSanitizedIdentifier(typeSpec.Name.Name)

		if testTypeRenames != nil {
			if obj := v.info.ObjectOf(typeSpec.Name); obj != nil {
				testTypeRenames[obj] = true
			}
		}
	}

	// A DEFINED type over a same-package alias of a literal type declares what the literal declares
	// (definedAliasTypeExpr.go): the rest of this function reads the literal the alias chain ends at. The
	// trailing comment stays anchored where it is written, after the alias's name.
	commentAnchor := typeSpec.Type.End()

	if !typeSpec.Assign.IsValid() {
		if literal := definedOverAliasLiteral(typeSpec.Type, v.info, convertingPackageAliasSpec); literal != typeSpec.Type {
			overLiteral := *typeSpec
			overLiteral.Type = literal
			typeSpec = &overLiteral
		}
	}

	// A DEFINED type over an INTERFACE (`type Token any`, `type Reader io.Reader`) has EXACTLY the
	// interface's method set and can carry no methods of its own (Go forbids an interface receiver),
	// so it is emitted as a `global using` alias to that interface — the SAME form as a real Go type
	// alias below — never a `[GoType] partial struct` wrapper. A struct wrapper over `any` (= object)
	// admits no implicit conversion FROM a concrete value (C# bars user-defined conversions from
	// object), so every `StartElement → Token` assignment was CS0029 (encoding/xml's `type Token
	// any`, ×16). An inline EMPTY interface (`type I interface{}`) takes the same route, since it is
	// the same type set as `any`; any other inline interface DEFINITION (`type X interface{…}`)
	// still emits a C# interface via the switch (see interfaceAliasRHS).
	definedOverInterface := !typeSpec.Assign.IsValid() && interfaceAliasRHS(typeSpec.Type, identType)

	// Handle type alias (or a defined type over an interface — see above)
	if typeSpec.Assign.IsValid() || definedOverInterface {
		// Get types.Type from typeSpec.Type expr
		typeSpecType := v.info.TypeOf(typeSpec.Type)

		if typeSpecType == nil {
			panic(fmt.Sprintf("@visitTypeSpec - Failed to get type for type alias %s", name))
		}

		// A target that is itself a defined type over a named interface is a `global using` alias, not a member of
		// its package's class, so the RHS names what THAT alias names: `type escapeError breakoutError` over
		// `type breakoutError error` is `global using escapeError = go.error;`. Rendered by its Go name it was
		// `go.main_package.breakoutError`, a nested type that does not exist (CS0426).
		typeSpecType = interfaceAliasTarget(typeSpecType)

		// A Go 1.24 GENERIC alias (`type A[T any] = Box[T]`) has no C# form: a `using` directive
		// cannot declare type parameters, and a closed one cannot take type arguments at a use. Every
		// use renders the alias's TARGET instead (genericAliasTarget), so the declaration emits no
		// `global using` and publishes no GoTypeAlias record, which every importer would otherwise
		// turn into a `global using` over an unbound `go.T`. A one-line comment keeps the Go
		// declaration so the name still reads where it is declared.
		//
		// A generic alias of an ANONYMOUS struct or interface is not supported: its target is an
		// anonymous type per instantiation, which the lift below names only for a non-generic
		// declaration, and lifting it as a generic type of its own would make `Cell[int]` a
		// different type from `struct{ Row, Col int }`, which Go says it is not. It emits the comment
		// and a warning, and no lifted type. The empty interface has nothing to lift, and is `any` wherever it is named.
		if typeSpec.TypeParams != nil && len(typeSpec.TypeParams.List) > 0 {
			iface, isInterface := typeSpecType.(*types.Interface)

			if _, isStruct := typeSpecType.(*types.Struct); isStruct || isInterface && !iface.Empty() {
				showWarning("%s: generic type alias %s of an anonymous %s is not supported: its uses will not compile", v.fset.Position(typeSpec.Pos()), typeSpec.Name.Name, strings.ToLower(strings.TrimPrefix(fmt.Sprintf("%T", typeSpecType), "*types.")))
			}

			v.writeDeclarationComment(strings.ReplaceAll(v.getPrintedNode(typeSpec), "\n", " "))
			return
		}

		// An alias in a generic function of a type built from the function's parameters is its target at every use too.
		if alias, isAlias := identType.(*types.Alias); isAlias && localAliasCarriesTypeParam(alias) {
			v.writeDeclarationComment(strings.ReplaceAll(v.getPrintedNode(typeSpec), "\n", " "))
			return
		}

		// Check if the aliased type is a struct or pointer to a struct
		if structType, exprType := v.extractStructType(typeSpec.Type); structType != nil && !v.liftedTypeExists(structType) {
			if v.inFunction {
				v.indentLevel++
			}

			v.visitStructType(structType, exprType, name, doc, true, nil)

			if v.inFunction {
				v.indentLevel--
			}
		}

		// Check if the aliased type is an anonymous interface
		if interfaceType, exprType := v.extractInterfaceType(typeSpec.Type); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
			if v.inFunction {
				v.indentLevel++
			}

			v.visitInterfaceType(interfaceType, exprType, name, doc, true, nil)

			if v.inFunction {
				v.indentLevel--
			}
		}

		// A struct inside a FUNC type of the aliased type, `type A = func(struct{…})` (see liftFuncTypeAnonStructs).
		// It precedes the constraint-only return below, because an alias of an instantiated constraint can carry one in
		// its type argument, `type CA = Cons[func(struct{ X int }) int]`, and a constraint written through CA names it.
		if v.inFunction {
			v.indentLevel++
		}

		v.liftFuncTypeAnonStructs(typeSpec.Type, name, nil)

		if v.inFunction {
			v.indentLevel--
		}

		// An alias of an interface only a constraint can name (`type CmpAlias = comparable`, `type NumAlias = Number`,
		// `type Num = interface{ ~int | ~float64 }`), or a defined type over one, has no C# form either: C# declares
		// such an interface generic in its implementer or not at all, so `global using CmpAlias = go.comparable;` was
		// CS0305. Go uses the name only as a constraint, and a constraint reads through it to the interface it names
		// (constraintDeclaredTarget), so the declaration emits the same one-line comment as a generic alias and no
		// GoTypeAlias record. An anonymous target was lifted above, and a constraint written through the alias names
		// that lift by its GoDynamicTypeLift record, in this package or an importer.
		if isConstraintOnlyInterface(typeSpecType) {
			v.writeDeclarationComment(oneLineDeclaration(v.getPrintedNode(typeSpec)))
			return
		}

		// A `global using` RHS is the one rendering that lands at COMPILATION scope, so — unlike
		// every code-body rendering — nothing in it may lean on `namespace go` or on the enclosing
		// `<pkg>_package` class being in scope. Both halves of that are switched on here and only
		// here: usingAliasTypeQualifier package-qualifies each same-package name (the target and
		// everything it nests — a lifted anonymous type, a slice element, a map value), and
		// renderCSFullTypeName's rootNested mode roots each remaining nested name.
		v.inUsingAliasTarget = true

		typeName := renderCSFullTypeName(v.getFullyQualifiedTypeName(typeSpecType, false), true)

		// A func type target is built from its signature (usingAliasDelegateType): its string form
		// drops a cross-package element's package class and mangles a variadic tail.
		if sig, ok := typeSpecType.(*types.Signature); ok {
			typeName = v.usingAliasDelegateType(sig)
		}

		v.inUsingAliasTarget = false

		// The empty interface target (`type X any` / `type X = any` / `type X interface{}`) renders
		// as `go.any`, which does not resolve in a using-alias RHS (any is a csproj-level alias, and
		// the safe-name rewrite below deliberately skips `.`-qualified names) — it IS `object`. Emit
		// object directly (encoding/xml's `type Token any`).
		if iface, ok := typeSpecType.Underlying().(*types.Interface); ok && iface.Empty() {
			typeName = "object"
		} else {
			// A `using` alias RHS is resolved WITHOUT reference to other using directives - the
			// csproj-level golib aliases (`uint64`, `float64`, `any`, ...) that resolve everywhere
			// else in the compilation are CS0246 here (fiat: `type p224UntypedFieldElement =
			// [4]uint64` must emit `global using ... = go.array<ulong>;`, not `...<uint64>`). Rewrite
			// those names to their using-safe C# keyword/BCL equivalents for this context only.
			typeName = getUsingAliasSafeTypeName(typeName)

			// The ROOTED namespace of a global-using RHS must use the CANONICAL package qualifier,
			// never the file-local collision-rename: os re-exports `type DirEntry = fs.DirEntry`, but
			// os aliases its `io` import to `Δio` (io is shadowed once io/fs is in the reference
			// closure), and getAliasedTypeName applies that rename even when rooting — emitting
			// `go.Δio.fs_package.DirEntry`, where `Δio` is a file-local `using`, not a namespace under
			// `go` → CS0234 (os's DirEntry/PathError/FileInfo/FileMode re-exports). Un-rename the
			// qualifier right after the root when it is a known import rename (a Δ-renamed TYPE segment
			// is left untouched — only an entry the import-rename map produced is reverted).
			rootPrefix := RootNamespace + "."
			if after, rooted := strings.CutPrefix(typeName, rootPrefix); rooted {
				if seg, rest, found := strings.Cut(after, "."); found {
					if canonical, wasRenamed := strings.CutPrefix(seg, ShadowVarMarker); wasRenamed && packageImportAliasRenames[canonical] == seg {
						typeName = rootPrefix + canonical + "." + rest
					}
				}
			}

			// unsafe.Pointer's code-body spelling, `@unsafe.Pointer`, resolves only through each
			// file's `using @unsafe = unsafe_package;`, so rooted it reads `go.@unsafe.Pointer`, a
			// namespace that does not exist: CS0234, cascading into go2cs-gen output (zeebo/xxh3's
			// `type ptr = unsafe.Pointer`). Name the package class instead, in every position the
			// target nests it (`[]unsafe.Pointer`, a map value, a func parameter): the same spelling
			// the defined-type arm below writes into its GoType string.
			typeName = strings.ReplaceAll(typeName, rootPrefix+"@unsafe.", rootPrefix+"unsafe_package.")
		}

		// A function-local type declaration is scoped to its function; the `global using` this
		// branch emits is scoped to the whole COMPILATION. Every OTHER local type-declaration kind
		// already takes the liftLocalTypeDecl rename for that reason — this branch was the one that
		// did not, so two functions declaring `type testFnc any` collided under one alias name:
		// CS1537, whether they sit in one file or in two of the same compilation (archive/tar
		// declares it in writer_test.go's TestWriter AND TestFileWriter, and again in
		// reader_test.go's TestFileReader, with `fileMaker` alongside it — 3 diagnostics, all 97 of
		// the package's verdicts behind them). Take the same lift, and register it so every
		// reference in the function resolves to the lifted name.
		// The declaration takes the escaped name its uses are spelled with (convIdent's getSanitizedIdentifier): a
		// Go alias named like a C# keyword (`type long = int32`, modernc.org/libc) or a golib reserved name
		// (`slice`) is otherwise declared bare, a parse error or a name no use binds. A name already rewritten
		// above (a collision's Δ, a cgo typedef's Cꓸ spelling) is the use spelling and stays as it is.
		aliasName := name

		if name == typeSpec.Name.Name {
			aliasName = getCoreSanitizedIdentifier(name)
		}

		if v.inFunction {
			aliasName = v.liftLocalTypeDeclName(name)

			if liftedTypeDeclaredBy(identType, v.info.Defs[typeSpec.Name]) {
				v.liftedTypeMap[identType] = aliasName
			}
		}

		// The `global using` line is the only place C# declares the alias, so its doc goes directly above it
		// (docs/PLAN-comment-and-spacing-parity.md, the owner's decision 6), at the file's top level, after the
		// blank line Go has above the declaration: the block sits directly under the file's leading comments
		// (visitFile drops the blank line when nothing is above it). An alias of an anonymous struct or interface
		// lifted that type above, and its doc with it: then there is nothing left to write here.
		if v.options.includeComments && doc != nil {
			aliasDoc := &strings.Builder{}
			savedIndent := v.indentLevel
			v.indentLevel = 0
			v.writeCommentString(aliasDoc, doc, token.NoPos)
			v.indentLevel = savedIndent

			if aliasDoc.Len() > 0 {
				v.typeAliasDeclarations.WriteString(v.newline)
				v.typeAliasDeclarations.WriteString(aliasDoc.String())
				v.typeAliasDeclarations.WriteString(v.newline)
			}
		}

		v.typeAliasDeclarations.WriteString(fmt.Sprintf("global using %s = %s;%s", aliasName, typeName, v.newline))

		// THE DESCRIPTOR CARRIER. The `global using` above is a COMPILE-TIME construct: it leaves no
		// metadata, so the Go name this declaration gives the type is gone by the time the reflection
		// bridge sees a value of it — `reflect.TypeFor[Token]().Name()` answers "" where Go answers
		// "Token", and for the non-empty case it answers the TARGET interface's name, which belongs to
		// a different Go type. The alias is not the defect (it is what makes Go's universal
		// assignability to `any` fall out of C# assignment for free, and no C# type carries a name AND
		// keeps that), so the VALUE stays exactly as it is and only the DESCRIPTOR gains an identity:
		// an UNINHABITED interface that nothing implements and no value is ever of, carrying the Go
		// name as [GoLocalName] so golib's existing naming reconstruction answers it with no change of
		// its own. Emitted only for a DEFINED type over an interface, never for a real Go alias — Go
		// reports an alias's TARGET name, so a carrier there would invent a wrong name rather than fix
		// one (`os.DirEntry`/`os.FileInfo` are that case, 19 descriptor positions in the corpus).
		//
		// It carries NO [GoType]: TypeGenerator keys on that attribute, and a carrier is not a Go type
		// anything is emitted for. Measured — with all five go2cs-gen generators live in one
		// compilation, a carrier draws zero generated output.
		//
		// The carrier is machinery the reader of the converted code never needs, so it is declared on
		// the package's accessibility record in package_info.cs, a partial declaration that is the
		// whole type (docs/PLAN-marker-comment-parity.md, section 11). Where no record is written (a
		// hand-owned file, the -tests bridge unit) it stays in the converted file.
		if definedOverInterface && !v.inFunction {
			carrierAccess := getGoAccess(typeSpec.Name.Name)
			carrierName := aliasName + DescriptorCarrierSuffix
			// Stored is the type a variable of this one is emitted with, the alias's own target. The carrier has no
			// members, so without it reflection cannot tell `type Any interface{}`, which every value fits, from
			// `type Reader io.Reader`, and a slot it makes for either refuses every value.
			localNameAttr := fmt.Sprintf("[GoLocalName(\"%s\", Stored = typeof(%s))] ", typeSpec.Name.Name, globalQualifyEveryRooted(typeName))

			if v.typeAccessibilityAbsorbs(carrierName) {
				v.recordTypeAccessibility("interface", carrierName, "", carrierAccess+" ", localNameAttr)
			} else {
				v.writeOutputLn("// Descriptor carrier for `%s` — uninhabited; see GoDescriptorTypeAttribute.", typeSpec.Name.Name)
				v.writeOutputLn("%s%s interface %s { }", localNameAttr, carrierAccess, carrierName)
				v.writeOutputLn("")
			}
		}

		// Add exported type aliases to package info. Never for a function-local declaration: it is
		// not part of the package's exported surface whatever its Go name looks like, and the lift
		// above means the name a consumer would import does not exist.
		// A C typedef is not: cgo keeps C types out of a package's exported surface, whatever the case of the C name.
		_, isCgo := cgoPseudoPackageNames[typeSpec.Name.Name]

		if !v.inFunction && !isCgo && getGoAccess(typeSpec.Name.Name) == "public" {
			packageLock.Lock()
			exportedTypeAliases[name] = typeName
			packageLock.Unlock()
		}

		return
	}

	// A manually-converted type (see manualTypeOperations.go) emits only a marker comment; the
	// package's *_impl.cs declares the type. Both its plain and collision-renamed forms are
	// recorded (a type-vs-method collision Δ-prefixes the TYPE — guintptr → Δguintptr) so the
	// GoImplicitConv attribute emission can skip conversions referencing either rendering.
	//
	// The comment sink is served here for the same reason visitFuncDecl's placeholder serves it, and
	// in the same two calls: this return skips the writeDoc a converted type-kind emitter would have
	// performed (visitStructType/visitInterfaceType write one; the forward-declaration kinds reach it
	// through the NEXT declaration) and never visits the declaration's own span. Unserved, neither
	// set is dropped — both are misplaced, since the drain is positional and the next declaration's
	// writeDoc takes everything standing before it. The drain is anchored on the SPEC rather than the
	// GenDecl so a grouped `type ( … )` serves each of its specs in turn; a doc comment the parser
	// attached to either node is not in the sink at all (visitFile removed it) and is unaffected.
	if v.isManualType(typeSpec.Name.Name) {
		packageLock.Lock()
		packageManualTypeNames[name] = true
		packageManualTypeNames[getSanitizedIdentifier(typeSpec.Name.Name)] = true
		packageLock.Unlock()

		if !v.inFunction {
			v.outputBuilder.WriteString(v.newline)
		}

		v.writeDoc(nil, typeSpec.Pos())
		v.writeOutput("// go2cs generated this placeholder — type %s is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])", name)
		v.outputBuilder.WriteString(v.newline)
		v.discardStandAloneComments(typeSpec.Pos(), typeSpec.End())
		return
	}

	// A generic type's INLINE constraints lift ahead of it (liftTypeParamConstraints), and before the
	// access modifier below is set: the interface emitter consumes v.pendingTypeAccess on entry.
	ownerType, _ := v.info.Defs[typeSpec.Name].Type().(*types.Named)
	v.liftTypeParamConstraints(typeSpec.TypeParams, name, ownerType, typeSpec.Name.Name)

	// An unexported type used as an exported struct field, or in an exported callable's signature,
	// must be emitted as public (CS0050/CS0051/CS0052). Set the access modifier for the type-kind
	// emitter below to consume.
	//
	// The two arms answer DIFFERENT questions and must not be exclusive: publicization decides WHAT
	// the modifier is, testInlineTypeAccess only decides WHERE it is written. Asking the inline arm
	// first made it also decide the value — from the name alone — so a publicized BRIDGE type stayed
	// `internal` and its exported referrer was CS0051 (context's `testingT`, declared in the internal
	// `context_test.go` and taken by the exported `XTestParentFinishesChild` that `x_test.go` calls).
	// Publicization therefore outranks the default, and the inline arm supplies that default.
	if v.isPublicizedType(typeSpec.Name) {
		v.pendingTypeAccess = "public "
	} else if strings.HasPrefix(typeSpec.Name.Name, ShadowVarMarker) && v.localTypeAccess() == "" {
		// Go exports a package-level type whose name starts with Δ (an upper-case letter), and every rule that
		// reads the EMITTED name removes the Δ rename marker first, so the modifier is set from the Go name.
		v.pendingTypeAccess = "public "
	} else if _, isCgo := cgoPseudoPackageNames[typeSpec.Name.Name]; isCgo && generatedTypeScope(getSanitizedIdentifier(name)) == "public" {
		// A C name carries no Go export meaning: Go's own name for a C type is cmd/cgo's unexported _Ctype_ one, so
		// the type is internal unless an exported declaration names it (the arm above; recordTypeAccessibility
		// holds the record to that). go2cs-gen reads a BARE declaration's scope from its name, though, and a C name
		// may begin with an upper-case letter (windows.h's LPSYSTEMTIME, DWORD). So for such a name the modifier is
		// written inline, as a function-local type's is, and the generator follows it. A C name that already reads
		// internal keeps its bare declaration.
		v.pendingTypeAccess = "internal "
	} else if localAccess := v.localTypeAccess(); localAccess != "" {
		// A FUNCTION-LOCAL declaration takes the local-type rule, in EVERY conversion: its Go name
		// carries no export meaning, and the hoisted `<Func>_<name>` identifier the name-based rules
		// actually read begins with the enclosing function's first letter. Deriving a modifier from
		// that splits the types ONE function declares between public and internal and breaks C#'s
		// accessibility consistency — reflect's `type BigP *big` inside TestExported is the
		// production-side witness (localTypeAccess carries the full case).
		v.pendingTypeAccess = localAccess
	} else if v.options.testInlineTypeAccess {
		// Bridge-owned named types carry accessibility inline. Their metadata anchor can be a
		// different test class, where an accessibility-only partial would declare a second type.
		//
		// A test-file-declared type whose UNDERLYING is an unexported PRODUCTION named type
		// (runtime's `type MSpan = mspan` in export_test.go, deliberately capitalized so external
		// test files can name it) is DELIBERATELY NOT downgraded here, unlike the method/value
		// siblings of this rule (testMethodAccessDowngrade, testDeclaredValueAccess): downgrading
		// MSpan cascades, because it is a widely-referenced BRIDGE NAME — every other test-file
		// function/method whose signature mentions MSpan (AllocMSpan, FreeMSpan, MSpanCountAlloc, …)
		// is ALSO exported and currently computed independently of MSpan's own accessibility, so
		// downgrading MSpan alone turns dozens of currently-consistent signatures inconsistent
		// (measured: 32 -> 70 errors). The wrapper's OWN scaffolding referencing the unexported
		// underlying type directly (InheritedTypeTemplate's constructor/.Value/field-box accessors)
		// is a real, distinct residual — tracked, not fixed here; it needs either propagating this
		// downgrade to every consumer of the bridge name (a corpus-wide ripple this task did not
		// scope) or representing a Go type ALIAS as a true C# alias rather than a wrapper struct.
		v.pendingTypeAccess = generatedTypeScope(getSanitizedIdentifier(name)) + " "
	}

	defer func() { v.pendingTypeAccess = "" }()

	// The struct and interface emitters take the doc as an argument; every other kind writes it from
	// here, through writePendingTypeDoc at its declaration line (class C of
	// docs/PLAN-comment-and-spacing-parity.md: these docs were never written).
	switch typeSpec.Type.(type) {
	case *ast.StructType, *ast.InterfaceType:
	default:
		v.pendingTypeDoc, v.pendingTypeDocPos = doc, typeSpec.Pos()

		defer func() { v.pendingTypeDoc = nil }()
	}

	// The trailing comment rides every kind's declaration line (class 1 of seat #43's comment-parity
	// residue); the array emitter takes it as an argument, and an interface has no single-line form here.
	switch typeSpec.Type.(type) {
	case *ast.ArrayType, *ast.InterfaceType:
	default:
		if typeSpec.Comment != nil {
			v.pendingTypeComment, v.pendingTypeCommentAnchor, v.pendingTypeCommentType = typeSpec.Comment, commentAnchor, identType

			defer func() { v.pendingTypeComment, v.pendingTypeCommentType = nil, nil }()
		}
	}

	// Over an alias of a slice, array, map or channel that the hop above could not follow (definedAliasTypeExpr.go).
	if !typeSpec.Assign.IsValid() && v.emitDefinedOverAliasTarget(typeSpec.Type, identType, name) {
		return
	}

	// A defined type over a named FUNC type is a delegate of its own (visitDefinedFuncType).
	if !typeSpec.Assign.IsValid() {
		switch typeSpec.Type.(type) {
		case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
			if signature, ok := identType.Underlying().(*types.Signature); ok {
				v.visitDefinedFuncType(signature, identType, name)
				return
			}
		}
	}

	// A struct inside a FUNC type of a defined slice, array, map, channel or pointer, `type Fns []func(struct{ F int }) int`
	// (see liftFuncTypeAnonStructs). One over a type parameter, `type G[T any] []func(struct{ V T })`, has no lift that names
	// it: it stays a marker that nothing resolves, and the conversion refuses it by name.
	switch typeSpec.Type.(type) {
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.StarExpr:
		if v.inFunction {
			v.indentLevel++
		}

		for _, structType := range funcTypeAnonStructs(typeSpec.Type) {
			if !literalMentionsTypeParam(v.getType(structType, false)) {
				v.liftFuncTypeAnonStruct(structType, name, nil)
			}
		}

		if v.inFunction {
			v.indentLevel--
		}
	}

	switch typeSpecType := typeSpec.Type.(type) {
	case *ast.ArrayType:
		v.visitArrayType(typeSpecType, identType, name, typeSpec.Comment)
	case *ast.ChanType:
		v.visitChanType(typeSpecType, identType, name)
	case *ast.FuncType:
		v.visitFuncType(typeSpecType, identType, name)
	case *ast.Ident:
		v.visitIdent(typeSpecType, identType, name, v.inFunction)
	case *ast.InterfaceType:
		v.visitInterfaceType(typeSpecType, v.info.Defs[typeSpec.Name].Type(), name, doc, v.inFunction, nil)
	case *ast.MapType:
		v.visitMapType(typeSpecType, identType, name)
	case *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
		// A DEFINED type over a cross-package named type (`type stdFunction unsafe.Pointer`,
		// `type goroutineProfileStateHolder atomic.Uint32`). Emit an inherited `[GoType]` wrapper of
		// the NAMED type (go2cs-gen's InheritedTypeTemplate wraps a plain type-name definition);
		// writing the bare selector text alone is an orphan type reference (CS1585). Use the named
		// type, not its underlying (which may expose unexported cross-package fields → CS0246).
		//
		// A defined type over an INSTANTIATED generic type, `type Q pair[int]`, `type M lib.Pair[string]`
		// or `type P[T any] pair[T]`, takes the same wrapper: the instantiation is a named type too, and
		// the wrapper forwards its fields, substituted (go2cs-gen), and none of its methods, which is
		// Go's rule for a defined type. GO2CS2004 refused this shape until it converted.
		//
		// Over another package's ALIAS of a named type (`type DX lib.Alias`, `type Alias = Pair[string]`) the
		// wrapped type is the alias's target, through any number of hops: the alias's own name is a
		// `global using` of this compilation, which the generated wrapper cannot read members through. An
		// alias of a type with no name of its own (`type AS = []int`) keeps the alias's spelling here.
		// Over another package's named BASIC type (`type digestReference digest.Digest`, flag's `type
		// durationValue time.Duration`) the defined type takes the same-package arm's form, a wrapper of
		// the basic underlying (`/*@string*/`, `/*num:int64*/`), and none of the base's methods, as Go
		// has it. Wrapping the named base left it neither string- nor number-like: string(x), len(x),
		// int64(x) and x+1 did not compile, and fmt printed it as a struct ("{sha256:abc}").
		//
		// Over an INSTANTIATED generic named basic type, `type UID[T any] ID[T]` with `type ID[T any] int`, or
		// `type M lib.Key[int, string]`, the defined type takes that same form: the instantiation is a basic
		// type's name like any other, and a wrapper of it (`/*ID<T>*/`) converted neither to nor from the
		// number, so int(u) and ID[T](u) did not compile (CS0030).
		if baseIdent := typeSpecBaseIdent(typeSpecType); baseIdent != nil {
			if named, ok := types.Unalias(v.info.TypeOf(typeSpecType)).(*types.Named); ok && flattensToBasicUnderlying(named) {
				v.visitIdent(baseIdent, identType, name, v.inFunction)
				break
			}
		}

		if rhsType := v.info.TypeOf(typeSpecType); rhsType != nil {
			if named, ok := types.Unalias(rhsType).(*types.Named); ok {
				rhsType = named
			}

			// Over another package's named POINTER type (`type B lib.P`, with `type P *T` in lib) the defined type is
			// a pointer type too, and takes the same-package arm's form (visitIdent): a pointer struct over the
			// underlying pointer, never a struct wrapping lib.P's wrapper.
			if pointer, ok := rhsType.Underlying().(*types.Pointer); ok {
				access := v.consumePendingTypeAccess()
				name, target, finish := v.liftLocalTypeDecl(name, identType)

				pointerTypeName := convertToCSTypeName(v.getFullyQualifiedTypeName(pointer, false))
				pointerTypeName = canonicalizeQualifierRename(strings.ReplaceAll(pointerTypeName, "@unsafe.", "unsafe_package."))

				if !v.inFunction {
					target.WriteString(v.newline)
				}
				v.writePendingTypeDoc(target)

				localName, localNameRecord := v.recordedLocalName(identType, getSanitizedIdentifier(name))
				typeParams, constraints := v.namedPointerGenericDefinition(identType)
				v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord+v.goTypeArgsAttr(identType)+v.definedShapeAttr(identType))

				goTypeAttr, goTypeComment := goTypeMarker(rootGoTypeDescriptor(pointerTypeName))
				v.writeString(target, "%s%s%s%spartial struct %s%s%s%s;", localName, goTypeAttr, overNamedDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
				v.writePendingTypeComment(target, identType)
				target.WriteString(v.newline)
				usesUnsafeCode = true
				finish()

				break
			}

			csName := convertToCSTypeName(v.getFullyQualifiedTypeName(rhsType, false))

			// The GoType attribute is consumed by the generated `<X>.g.cs`, which has no file-local
			// `using` aliases. unsafe.Pointer (a *types.Basic, a C# keyword) renders via the
			// `@unsafe` alias; rewrite it to the alias-free package class so it resolves there.
			// A Δ collision-renamed leading namespace segment must revert to the canonical
			// qualifier for the same reason (see canonicalizeQualifierRename).
			csName = strings.ReplaceAll(csName, "@unsafe.", "unsafe_package.")
			csName = canonicalizeQualifierRename(csName)

			access := v.consumePendingTypeAccess()

			// A defined type over a FOREIGN named type declared inside a function body — reflect's
			// `type MyBuffer bytes.Buffer` in set_test.go's TestImplicitMapConversion. C# forbids a
			// type declaration in a method body, and this was the ONE local type-declaration kind
			// that did not take the lift: the `[GoType] partial struct` landed inline in the block
			// it was written in, and that single site cost 73 parse diagnostics — the whole file,
			// and the whole package's suite behind it. Take the same hoist the StarExpr arm above
			// and visitIdent/visitStructType/visitInterfaceType already take. The GoType STRING is
			// unaffected: it names the wrapped foreign type, which the generated `<X>.g.cs` resolves
			// identically wherever the declaration itself sits (the corpus already emits exactly this
			// rendering for the package-level form — flag's `[GoType("time_package.Duration")]`).
			name, target, finish := v.liftLocalTypeDecl(name, identType)

			if !v.inFunction {
				target.WriteString(v.newline)
			}
			v.writePendingTypeDoc(target)

			// Cross-package twin of visitIdent's stamp: a defined type over a struct carrying
			// fixed-size ARRAY fields needs the forwarded `Clone()` (see wrapperValueCloneAttr).
			localName, localNameRecord := v.recordedLocalName(identType, getSanitizedIdentifier(name))
			// A GENERIC defined type over an instantiation (`type P[T any] pair[T]`) declares its own type
			// parameters and constraints, as every other generic defined kind does (visitArrayType,
			// visitMapType); the GoType string names the instantiation in those parameters' terms.
			typeParams, constraints := v.getGenericDefinition(identType)
			typeParams = v.liftedDeclTypeParams(identType, typeParams)
			inlineAttrs := v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord+v.goTypeArgsAttr(identType)+v.definedShapeAttr(identType)+wrapperValueCloneAttr(rhsType)+v.tiedPromotionAttrs(identType))

			// cmd/cgo writes a C struct no preamble defines as a type over runtime/cgo's Incomplete (cmd/cgo gcc.go,
			// `incomplete`), a zero-size type Go only ever holds by pointer. A converted package does not reference
			// runtime/cgo, so wrapping it named a package the build cannot see (CS0234 in each struct's generated part,
			// go-sqlite3's sqlite3, sqlite3_stmt and the rest). The opaque struct is emitted as Go's struct{} is, a plain
			// empty struct of the package's own (COORD's ruling of 2026-11-29T05:01:51Z, cut (b)).
			if cgoRouteActive && cgoIsIncomplete(rhsType) {
				v.writeString(target, "%s%s%spartial struct %s {%s}", localName, inlineAttrs, access, getSanitizedIdentifier(name), v.newline)
				v.writePendingTypeComment(target, identType)
				target.WriteString(v.newline)
				finish()

				return
			}

			goTypeAttr, goTypeComment := goTypeMarker(rootGoTypeDescriptor(csName))
			v.writeString(target, "%s%s%s%s%spartial struct %s%s%s%s;", localName, goTypeAttr, inlineAttrs, overNamedDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
			v.writePendingTypeComment(target, identType)
			target.WriteString(v.newline)
			finish()
		} else {
			v.outputBuilder.WriteString(v.convExpr(typeSpecType, nil))
		}
	case *ast.StarExpr:
		{
			// A defined POINTER type — `type dequeueNil *struct{}` (sync/poolqueue). The bare
			// converted star-type text (`ж<EmptyStruct>`) is not a declaration (CS1585 — sync's
			// wave-1 error); emit the `[GoType("ж<T>")] partial class` forward declaration whose
			// Pointer template go2cs-gen implements (the generator matches a CLASS declaration
			// for ж<-prefixed definitions — a named pointer is reference-like).
			access := v.consumePendingTypeAccess()

			// A pointer type declared inside a function body (`type Rec ***Rec`, gob's
			// codec_test.go) cannot be a method-body statement in C#; hoist it to member level
			// (see liftLocalTypeDecl). The lift is taken BEFORE the pointer text is rendered so a
			// SELF-referential declaration resolves its own name through liftedTypeMap to the
			// lifted name. A package-level declaration is unaffected — target is v.outputBuilder and
			// finish() is a no-op.
			name, target, finish := v.liftLocalTypeDecl(name, identType)

			pointerTypeName := v.convStarExpr(typeSpecType, DefaultStarExprContext())

			if !v.inFunction {
				target.WriteString(v.newline)
			}
			v.writePendingTypeDoc(target)

			localName, localNameRecord := v.recordedLocalName(identType, getSanitizedIdentifier(name))
			typeParams, constraints := v.namedPointerGenericDefinition(identType)
			v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord+v.goTypeArgsAttr(identType)+v.definedShapeAttr(identType))
			// A defined POINTER-TO-ARRAY type carries the array's dims on the wrapper as TYPE-level descriptor
			// cargo (increment E3 follow-up 7g): `[GoType("ж<array<byte>>")]` spells the pointee's managed type
			// and nothing of its length, so a nil and a live value of `type P *[0]byte` synthesized two
			// descriptors. The dims are read off the RHS pointer literal (undefined, so nilArrayPtrDims answers);
			// any other pointee stamps nothing (census: production 0 named pointer-to-array types).
			dimsAttr := ""

			// As the dims comment (dimsComment), which go2cs-gen re-emits as [GoArrayDims] on a generated
			// partial of the wrapper, where golib's TypeStampedDims reads it.
			if dims := nilArrayPtrDims(v.info.TypeOf(typeSpecType)); len(dims) > 0 {
				dimsAttr = dimsComment(dims)
			}

			goTypeAttr, goTypeComment := goTypeMarker(rootGoTypeDescriptor(pointerTypeName))
			v.writeString(target, "%s%s%s%spartial struct %s%s%s%s;", localName, goTypeAttr, dimsAttr, access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
			v.writePendingTypeComment(target, identType)
			target.WriteString(v.newline)
			usesUnsafeCode = true
			finish()
		}
	case *ast.StructType:
		v.visitStructType(typeSpecType, v.info.Defs[typeSpec.Name].Type(), name, doc, v.inFunction, nil)
	default:
		panic(fmt.Sprintf("@visitTypeSpec - Unexpected TypeSpec type: %#v", v.getPrintedNode(typeSpecType)))
	}

	v.emitDefinedTypePromotedForwarders(typeSpec, identType)
}

// writePendingTypeDoc writes the doc comment visitTypeSpec left for a forward-declaration type kind, once,
// at that kind's declaration line in target (the member-level builder of a lifted local type, or the
// output). With no pending doc it writes nothing, so a type without a doc emits what it always did.
func (v *Visitor) writePendingTypeDoc(target *strings.Builder) {
	doc := v.pendingTypeDoc

	if doc == nil {
		return
	}

	v.pendingTypeDoc = nil
	v.writeDocString(target, doc, v.pendingTypeDocPos)
}

// writePendingTypeComment writes the trailing comment visitTypeSpec left for declaredType, once, at the end of
// that type's declaration line in target: after the code and any /*fact*/ block, before the line break the
// caller writes. With no pending comment, or one left for another type, it writes nothing.
func (v *Visitor) writePendingTypeComment(target *strings.Builder, declaredType types.Type) {
	comment := v.pendingTypeComment

	if comment == nil || v.pendingTypeCommentType != declaredType {
		return
	}

	v.pendingTypeComment = nil
	v.writeCommentString(target, comment, v.pendingTypeCommentAnchor)
}

// liftLocalTypeDecl prepares a forward-declaration type-kind (array/slice, map, channel) for
// emission when it is declared INSIDE a function body. C# forbids a type declaration in a method
// body, so a `type X []T` / `type X map[K]V` / `type X chan T` written inside a function is renamed
// with the enclosing-function prefix, registered in liftedTypeMap (so every later reference resolves
// to the lifted name), redirected to a member-level builder, and emitted at indent 0. The returned
// finish closure flushes that builder into currentFuncPrefix — which the function's prefix marker
// emits ahead of the method — and restores the indent level. At package scope it is a no-op: the
// returned target is v.outputBuilder and finish() does nothing, so the emitted bytes are unchanged.
// Mirrors the identical in-function hoisting inlined by visitIdent/visitStructType/visitInterfaceType.
func (v *Visitor) liftLocalTypeDecl(name string, identType types.Type) (liftedName string, target *strings.Builder, finish func()) {
	if !v.inFunction {
		return name, v.outputBuilder, func() {}
	}

	target = &strings.Builder{}

	preLiftIndentLevel := v.indentLevel
	v.indentLevel = 0

	name = v.liftLocalTypeDeclName(name)

	// A lift out of a GENERIC function registers the CONSTRUCTED spelling, as visitStructType's lift does: every use
	// resolves through liftedTypeMap and must name a bound type (`localSlice_ts<T>` for `type ts []T`), while the
	// declaration keeps the bare name and writes the parameters itself (liftedDeclTypeParams). A local type that
	// references none of the enclosing parameters registers the bare name, exactly as before.
	// A generic one registers its bare name too: each use writes the arguments (localGenericOuterParams).
	if identType != nil {
		v.liftedTypeMap[identType] = name

		if !declaresTypeParams(identType) {
			v.liftedTypeMap[identType] = name + liftedTypeParamList(v.localTypeUsedTypeParams(identType))
		}
	}

	return name, target, func() {
		if v.currentFuncPrefix.Len() > 0 {
			v.currentFuncPrefix.WriteString(v.newline)
		}

		v.currentFuncPrefix.WriteString(target.String())
		v.indentLevel = preLiftIndentLevel
	}
}

// liftedDeclTypeParams is the type-parameter list a declaration liftLocalTypeDecl lifted writes: its own
// (getGenericDefinition's typeParams) where it has one, else the enclosing function's parameters the local type
// references, the list liftLocalTypeDecl registered on the constructed spelling. A lifted local type declares no
// parameters of its own, so before this `type ts []T` inside `func f[T any]` lifted as a non-generic `f_ts` over an
// unbound T (CS0246). Constraints stay empty, as for a lifted struct: the enclosing function's clause governs. At
// package scope, or over a local type that references none, it is typeParams unchanged.
func (v *Visitor) liftedDeclTypeParams(identType types.Type, typeParams string) string {
	if typeParams != "" || !v.inFunction || identType == nil || declaresTypeParams(identType) {
		return typeParams
	}

	return liftedTypeParamList(v.localTypeUsedTypeParams(identType))
}

// namedPointerGenericDefinition is the type-parameter list and the constraint clauses the declaration of a defined
// POINTER type writes, as the array, slice and map shells do: its own (`type ref[T any] *T` is `partial struct ref<T>
// /*ж<T>*/`), or, for a type a generic function declares, the function's (liftedDeclTypeParams). A type with neither
// gets "" for both.
func (v *Visitor) namedPointerGenericDefinition(identType types.Type) (typeParams string, constraints string) {
	typeParams, constraints = v.getGenericDefinition(identType)

	return v.liftedDeclTypeParams(identType, typeParams), constraints
}

// liftLocalTypeDeclName is the NAMING half of liftLocalTypeDecl: it prefixes a function-local type
// declaration with its enclosing function and runs the result through getUniqueLiftedTypeName's ᴛN
// disambiguation, so two functions declaring the same local type name never claim one C# name.
//
// It is shared with visitTypeSpec's type-ALIAS branch, which needs exactly this uniqueness but not
// the member-level builder redirection — a `global using` is emitted at file scope either way.
func (v *Visitor) liftLocalTypeDeclName(name string) string {
	if !strings.HasPrefix(name, v.currentFuncName+"_") {
		name = fmt.Sprintf("%s_%s", v.currentFuncName, name)
	}

	return v.getUniqueLiftedTypeName(name)
}

// localNameAttrFor renders the `[GoLocalName("<name>")] ` stamp for a lifted FUNCTION-LOCAL named
// type declaration, or "" at package scope — where the C# identifier IS the Go name and the stamp
// would be noise. The attribute is what lets golib's GoTypeName answer Go's OWN name for a lifted
// type: goBareTypeName already prefers goLocalNameOf for ANY type, so the receiving half has been
// in place since the dyn-lift sites (visitStructType/visitInterfaceType) established the pattern —
// the NAMED local-type lift branches simply never joined it. Without the stamp every such type
// reported the lifted `<Func>_<name>` identifier as its Go name, whose first rune is the enclosing
// FUNCTION's: reflect's TestExported read `type p *P` as exported off the 'T' in
// `TestExported_p`, and TestSliceOf's String() printed `[]reflect_test.TestSliceOf_T` where Go
// prints `[]reflect_test.T`. Shared by every lift-emitting branch (visitIdent's wrapper kinds,
// visitTypeSpec's SelectorExpr/StarExpr, visitArrayType, visitChanType, visitMapType), mirroring
// the dyn sites' composition verbatim.
// recordedLocalName splits localNameAttrFor's stamp between the declaration and its accessibility record:
// where recordTypeAccessibility writes a record for identifier the stamp rides it (recorded), and the
// declaration carries nothing; elsewhere (a hand-owned file, the -tests bridge unit) the declaration keeps it
// (inline). Reflection reads it from the TYPE, through every partial declaration
// (docs/PLAN-marker-comment-parity.md, section 11).
func (v *Visitor) recordedLocalName(identType types.Type, identifier string) (inline string, recorded string) {
	stamp := v.localNameAttrFor(identType)

	if v.typeAccessibilityAbsorbs(identifier) {
		return "", stamp
	}

	return stamp, ""
}

func (v *Visitor) localNameAttrFor(identType types.Type) string {
	// A C type cmd/cgo declared is declared under its C name in the pseudo-package (cgoPseudoPackage.go), and keeps
	// its Go name for reflection: Go prints C.int's type as main._Ctype_int.
	if named, ok := identType.(*types.Named); ok && !v.inFunction {
		if _, isCgo := cgoPseudoPackageNames[named.Obj().Name()]; isCgo {
			return fmt.Sprintf("[GoLocalName(\"%s\")] ", named.Obj().Name())
		}
	}

	// A package-level type whose Go name starts with Δ keeps that name for reflection in a [GoName] stamp:
	// golib removes one leading Δ from an unstamped name, the converter's rename marker.
	if !v.inFunction {
		if named, ok := identType.(*types.Named); ok {
			return goNameAttr(named.Obj().Name(), getSanitizedIdentifier(named.Obj().Name()))
		}

		return ""
	}

	if named, ok := identType.(*types.Named); ok {
		return v.goLocalNameStamp(named)
	}

	return ""
}

// goTypeMarker renders a converted Go type declaration's marker in its face-lift form
// (docs/PLAN-marker-comment-parity.md §5.2 and §5.3): the ATTRIBUTE written ahead of the declaration,
// and the COMMENT written right after its name, or after its type-parameter list when it has one.
//
// A plain Go type (definition "") carries neither. go2cs-gen's TypeGenerator recognizes a type declared
// directly inside a `*_package` class of a converted file as a Go type (Common.IsConvertedGoTypeDeclaration)
// and puts `[GoType]` on its own generated part, so reflection reads exactly what it read before. A
// defined type's definition (`num:int64`, `dyn`, `chan T`, `ж<T>`, ...) moves into the comment, the same
// text the attribute argument held: `partial struct Duration /*num:int64*/;`. The generator reads it back
// (Common.GetDefinitionComment) and re-emits the attribute with it. A definition no block comment can
// hold, one carrying `/*` or `*/`, keeps the attribute, which the generator reads first.
//
// Every declaration this converter writes is directly inside the package class (a function-local type
// is lifted to member level) and in a converted file, which is the shape the generator's rule admits.
// The returned attribute carries its trailing space; the comment carries its leading one.
func goTypeMarker(definition string) (attribute string, comment string) {
	if definition == "" {
		return "", ""
	}

	if strings.Contains(definition, "/*") || strings.Contains(definition, "*/") {
		return fmt.Sprintf("[GoType(\"%s\")] ", definition), ""
	}

	return "", " /*" + definition + "*/"
}

// liftedTypeDeclaredBy reports whether t is the type the given declaration INTRODUCES, rather than
// a type it merely names. It gates registering a lifted name against t in liftedTypeMap, where a
// wrong key renames every reference to an unrelated type: `type X = Header` inside a function binds
// the declaration's object to the *existing* Header named type (and, without materialized aliases,
// `type X = int` binds it to plain int), so keying the lift on it would rewrite every Header — or
// every int — in the file. Only a *types.Named or *types.Alias whose own Obj IS this declaration
// qualifies; anything else registers nothing and simply renders as it does today.
func liftedTypeDeclaredBy(t types.Type, declared types.Object) bool {
	if t == nil || declared == nil {
		return false
	}

	switch typed := t.(type) {
	case *types.Named:
		return typed.Obj() == declared
	case *types.Alias:
		return typed.Obj() == declared
	}

	return false
}

// samePackageTypeQualifier returns the prefix that qualifies a SAME-PACKAGE type name with its
// emitted package CLASS (`<pkg>_package`) for a `global using` alias RHS, which sits outside both
// `namespace go` and that class.
//
// For a package in a NESTED namespace (internal/fuzz → `go.@internal`, io/fs → `go.io`) the class
// alone roots the name one segment too shallow: a bare `fuzz_package/CorpusEntryᴛ1` renders
// `go.fuzz_package.CorpusEntryᴛ1`, but the lifted type lives at
// `go.@internal.fuzz_package.CorpusEntryᴛ1` → CS0234 at the `global using` line and every use
// (internal/fuzz's CorpusEntry, ×60). Prepend the namespace segments between the root and the class
// (`@internal`, `io`), taken from the SAME packageNamespace that emitted the `namespace …;`
// declaration so the two always agree. A top-level package's namespace is exactly RootNamespace,
// leaving no prefix segments, so the name stays `<pkg>_package/…`.
func samePackageTypeQualifier() string {
	return samePackageTypeQualifierIn(getSanitizedImport(fmt.Sprintf("%s%s", packageName, PackageSuffix)))
}

// samePackageTypeQualifierIn is samePackageTypeQualifier for a named emission class. Under the white-box test
// model a type declared in a _test.go file (a function-local type inside a Test func, lifted to `TestF_T`) lives
// in the test variant's class, not `<pkg>_package`, so its alias RHS names that class (packageScopeClassName).
func samePackageTypeQualifierIn(classQualifier string) string {
	nsSegments := strings.TrimPrefix(strings.TrimPrefix(packageNamespace, RootNamespace), ".")

	if nsSegments == "" {
		return classQualifier + "/"
	}

	return nsSegments + "." + classQualifier + "/"
}

// DescriptorCarrierSuffix marks a converter-minted DESCRIPTOR CARRIER - the uninhabited interface
// that holds the Go name of a defined-over-interface type the emission erased to a `using` alias.
// U+1D05 LATIN LETTER SMALL CAPITAL D, chosen to sit in the same small-capital family as the
// existing temp (U+1D1B) and value-adapter (U+1D20) markers.
const DescriptorCarrierSuffix = "\u1D05"

// interfaceAliasRHS reports whether a DEFINED type's declaration RHS makes it a `global using` alias
// rather than a nested C# type: its underlying type is an interface, and the RHS is either a NAMED
// type (`type Token any`, `type Reader io.Reader`) or an inline EMPTY interface (`type I interface{}`).
// The empty interface is `any`'s type set, so every Go value belongs to it; as a nested C# interface
// no primitive or converted struct implements it, and every assignment was CS0029. Any other inline
// interface definition is a real nested C# interface. visitTypeSpec, descriptorCarrierFor and
// usingAliasTargetType (foreignTypeAliases.go) all ask this one question, so a declaration, its
// descriptor carrier and an importer's alias always agree.
//
// An INSTANTIATED named interface (`type RateLimiter TypedRateLimiter[any]`, client-go workqueue) is a
// named type too, with the same method set, and takes the same alias: as a struct wrapper, the
// conversions go2cs-gen generates between the wrapper and the interface are CS0552 (a user-defined
// conversion to or from an interface). A `using` alias declares no type parameters, so the
// instantiation must be CLOSED: a generic declaration (`type L[T any] TypedLimiter[T]`) and a type
// declared inside a generic function over its parameter are refused by name before emission
// (GO2CS2024, genericDefinedInterfaceRefusal.go), and this predicate answers false for both. A generic
// declaration over the EMPTY interface answers true, is written as a comment, and is `any` at each use.
func interfaceAliasRHS(rhs ast.Expr, declared types.Type) bool {
	iface, isInterface := declared.Underlying().(*types.Interface)

	if !isInterface {
		return false
	}

	switch rhs.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return true
	case *ast.IndexExpr, *ast.IndexListExpr:
		if named, isNamed := declared.(*types.Named); isNamed && named.TypeParams().Len() > 0 {
			return false
		}

		return !mentionsTypeParam(iface, map[types.Type]bool{}) && !instantiationArgsMentionTypeParam(rhs, declared)
	case *ast.InterfaceType:
		return iface.Empty()
	}

	return false
}

// instantiationArgsMentionTypeParam reports whether the type ARGUMENTS of a defined type's instantiated RHS name a
// type parameter, which only a type declared inside a generic function can see. The interface's method set is not
// enough to ask: `type L I[T]` over `type I[T any] interface{ M() string }` mentions T in no method, yet renders
// `I<T>`, which a `global using` alias cannot name. The arguments are resolved in the declaring scope, so the
// question needs no type info and answers alike for a declaration and for its importer. An argument names the
// parameter directly (`I[T]`, `I[[]T]`) or through a local type that carries it (`type A = []T; type L I[A]`, or
// `type E struct{ v T }; type L I[E]`, which the converter lifts as a generic `E<T>`). Only identifiers in a type
// position are resolved: a selector's package-qualified name (`lib.TI`), a struct field's name and a func parameter's
// name are names of other things that may be spelled like a type parameter.
func instantiationArgsMentionTypeParam(rhs ast.Expr, declared types.Type) bool {
	named, isNamed := declared.(*types.Named)

	if !isNamed || named.Obj().Pkg() == nil {
		return false
	}

	scope := named.Obj().Parent()
	pkgScope := named.Obj().Pkg().Scope()

	if scope == nil || scope == pkgScope {
		return false
	}

	var args []ast.Expr

	switch index := ast.Unparen(rhs).(type) {
	case *ast.IndexExpr:
		args = []ast.Expr{index.Index}
	case *ast.IndexListExpr:
		args = index.Indices
	}

	found := false

	var visit func(ast.Node) bool

	visit = func(node ast.Node) bool {
		if found {
			return false
		}

		switch n := node.(type) {
		case *ast.SelectorExpr:
			// `lib.TI`: only the package name is resolved here; TI is a member of lib.
			ast.Inspect(n.X, visit)
			return false
		case *ast.Field:
			// A field's or a parameter's name is not a type; only its type is.
			ast.Inspect(n.Type, visit)
			return false
		case *ast.Ident:
			if _, obj := scope.LookupParent(n.Name, n.Pos()); obj != nil {
				if typeName, ok := obj.(*types.TypeName); ok {
					found = localTypeCarriesTypeParam(typeName.Type(), pkgScope, 0)
				}
			}
		}

		return !found
	}

	for _, arg := range args {
		ast.Inspect(arg, visit)
	}

	return found
}

// localTypeCarriesTypeParam reports whether t is a type parameter or is built from one, looking through aliases and
// into the structure of the named types declared inside a function (pkgScope is their package's scope; a package-level
// or imported named type carries a type parameter only in its type arguments). Bounded, since a local type can name
// itself.
func localTypeCarriesTypeParam(t types.Type, pkgScope *types.Scope, depth int) bool {
	if t == nil || depth > 8 {
		return false
	}

	next := func(inner types.Type) bool { return localTypeCarriesTypeParam(inner, pkgScope, depth+1) }

	switch shape := t.(type) {
	case *types.TypeParam:
		return true
	case *types.Alias:
		return next(shape.Rhs())
	case *types.Pointer:
		return next(shape.Elem())
	case *types.Slice:
		return next(shape.Elem())
	case *types.Array:
		return next(shape.Elem())
	case *types.Chan:
		return next(shape.Elem())
	case *types.Map:
		return next(shape.Key()) || next(shape.Elem())
	case *types.Struct:
		for i := range shape.NumFields() {
			if next(shape.Field(i).Type()) {
				return true
			}
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{shape.Params(), shape.Results()} {
			for i := range tuple.Len() {
				if next(tuple.At(i).Type()) {
					return true
				}
			}
		}
	case *types.Interface:
		for i := range shape.NumEmbeddeds() {
			if next(shape.EmbeddedType(i)) {
				return true
			}
		}

		for i := range shape.NumExplicitMethods() {
			if next(shape.ExplicitMethod(i).Type()) {
				return true
			}
		}
	case *types.Named:
		for i := range shape.TypeArgs().Len() {
			if next(shape.TypeArgs().At(i)) {
				return true
			}
		}

		if parent := shape.Obj().Parent(); parent != nil && parent != pkgScope && parent != types.Universe {
			return len(localTypeEnclosingParams(shape)) > 0 || next(shape.Underlying())
		}
	}

	return false
}

// descriptorCarrierFor returns the fully-qualified C# name of the descriptor carrier for t, or ""
// when t needs none. This is the SAME predicate usingAliasTargetType applies (foreignTypeAliases.go)
// and it is deliberately the same three questions in the same order:
//
//  1. a Go type ALIAS gets NO carrier. Go reports the TARGET's name for one, so a carrier would
//     invent a wrong name rather than restore a lost one. Measured: 30 descriptor positions in the
//     corpus are aliases (os.FileInfo, os.DirEntry, net/http.http2timer).
//  2. a type whose underlying is not an interface gets none - it is emitted as a real named type
//     and already carries its name.
//  3. a DEFINED type over an interface gets one ONLY when interfaceAliasRHS accepts the declaration's
//     RHS: a NAMED interface type, or an inline EMPTY interface. Any other inline definition
//     (`type X interface{...}`) is a real nested C# interface and needs nothing; that distinction
//     lives only in the RHS syntax, which is why the declaring package's handle is consulted. A
//     package loaded without syntax yields "" rather than a guess.
func (v *Visitor) descriptorCarrierFor(t types.Type) string {
	if t == nil {
		return ""
	}

	named, isNamed := t.(*types.Named)

	if !isNamed {
		return ""
	}

	// A generic type over the empty interface is `any` at each use (genericAliasTarget), and declares no carrier.
	if named.TypeParams().Len() > 0 {
		return ""
	}

	obj := named.Obj()

	// One declared in a function has no carrier, and one of the same name at package level is another type's.
	if obj == nil || obj.Pkg() == nil || obj.IsAlias() || obj.Parent() != obj.Pkg().Scope() {
		return ""
	}

	if _, isInterface := obj.Type().Underlying().(*types.Interface); !isInterface {
		return ""
	}

	handle := descriptorCarrierPackage(obj.Pkg())

	if handle == nil {
		return ""
	}

	if !interfaceAliasRHS(definedTypeSpecRHS(handle, obj.Name()), obj.Type()) {
		return ""
	}

	// The carrier's C# name is the one the DECLARATION used. A defined type whose name is also a
	// method name in its own package keeps its Go name (encoding/xml declares `type Token any`
	// beside `(*Decoder).Token()`; the alias and its carrier are Token/Tokenᴅ). One with a name that
	// the declaring package renames, `type error interface{}`, has it in the carrier too (Δerrorᴅ).
	if obj.Pkg() == v.pkg {
		return getSanitizedIdentifier(obj.Name()) + DescriptorCarrierSuffix
	}

	aliasName := getCoreSanitizedIdentifier(obj.Name())

	if foreignNameCollides(handle, obj.Name()) {
		aliasName = getCollisionAvoidanceIdentifier(obj.Name())
	}

	// Another package's carrier is spelled from the root namespace, so it takes `global::` where a
	// `go` namespace in this package's closure or chain would capture the leading `go` (spf13/viper's
	// record for its decodeHook field, typed by go-viper/mapstructure's DecodeHookFunc, beside the
	// go.yaml.in/yaml/v3 import: CS0234).
	//
	// The class is the one the declaring package is emitted in (packageClassPath), not one named for the import
	// path's last element: gopkg.in/inf.v0 is `package inf`, class inf_package in namespace go.gopkg.@in.inf.v0, and
	// the path alone spelled go.gopkg.@in.inf_package.v0_package (CS0234 in its test project's records).
	qualified := getSanitizedImport(packageClassPath(obj.Pkg().Path(), obj.Pkg().Name())+PackageSuffix) + "." + aliasName + DescriptorCarrierSuffix

	return globalQualifyRooted(RootNamespace + "." + convertToCSTypeName(qualified))
}

// namesInterfaceCarrier reports whether t is an unnamed type built over a type that has a descriptor carrier: []Any,
// map[string]Any and *Any for `type Any interface{}`. The carrier's own type is not one: a value is never of it.
func (v *Visitor) namesInterfaceCarrier(t types.Type) bool {
	inner := func(elem types.Type) bool {
		elem = types.Unalias(elem)
		return v.descriptorCarrierFor(elem) != "" || v.namesInterfaceCarrier(elem)
	}

	switch shape := types.Unalias(t).(type) {
	case *types.Slice:
		return inner(shape.Elem())
	case *types.Array:
		return inner(shape.Elem())
	case *types.Pointer:
		return inner(shape.Elem())
	case *types.Chan:
		return inner(shape.Elem())
	case *types.Map:
		return inner(shape.Key()) || inner(shape.Elem())
	case *types.Signature:
		for _, tuple := range []*types.Tuple{shape.Params(), shape.Results()} {
			for i := range tuple.Len() {
				if inner(tuple.At(i).Type()) {
					return true
				}
			}
		}
	}

	return false
}

// descriptorCarrierPackage resolves the loaded handle whose SYNTAX the predicate above reads - the
// package under conversion, or one of its imports.
func descriptorCarrierPackage(pkg *types.Package) *packages.Package {
	if pkg == nil {
		return nil
	}

	if currentPackageSource != nil && currentPackageSource.Types == pkg {
		return currentPackageSource
	}

	packageLock.Lock()
	handle := importedPackages[pkg.Path()]
	packageLock.Unlock()

	return handle
}

// golibAliasSafeNames maps the golib csproj-level `<Using Alias="...">` names to equivalents
// that resolve inside a `using` alias directive's RHS. C# resolves a using directive's target
// without reference to other using directives - aliases are not visible to one another - so a
// rendered `uint64`, valid everywhere else, fails CS0246 inside `global using X = ...;`.
// C# keywords (byte, bool, nint, nuint) and `go.`-qualified golib types (go.@string,
// go.complex64) are already safe and are not mapped.
var golibAliasSafeNames = map[string]string{
	"uint8":      "byte",
	"uint16":     "ushort",
	"uint32":     "uint",
	"uint64":     "ulong",
	"int8":       "sbyte",
	"int16":      "short",
	"int32":      "int",
	"int64":      "long",
	"float32":    "float",
	"float64":    "double",
	"complex128": "System.Numerics.Complex",
	"rune":       "int",
	"any":        "object",
	"GoBigConst": "System.Numerics.BigInteger",
}

// Matches a golib csproj-alias name standing alone as an identifier: at string start or after a
// type-syntax delimiter (`<`, `(`, `,`, space) - deliberately NOT after `.`, so a package-
// qualified user type that happens to share a builtin name is left untouched.
var golibAliasNameExpr = regexp.MustCompile(`(^|[<(, ])(uint8|uint16|uint32|uint64|int8|int16|int32|int64|float32|float64|complex128|rune|any|GoBigConst)\b`)

// typeSpecBaseIdent returns the identifier naming the named type a defined type is written over, through an
// instantiation's type arguments: `Sel` of `lib.T`, `ID` of `ID[T]`, `Sel` of `lib.Key[K, V]`. It is nil for
// any other right-hand side.
func typeSpecBaseIdent(rhs ast.Expr) *ast.Ident {
	switch expr := rhs.(type) {
	case *ast.IndexExpr:
		rhs = expr.X
	case *ast.IndexListExpr:
		rhs = expr.X
	}

	switch expr := rhs.(type) {
	case *ast.Ident:
		return expr
	case *ast.SelectorExpr:
		return expr.Sel
	}

	return nil
}

// getUsingAliasSafeTypeName rewrites golib csproj-alias type names inside a rendered C# type
// name into forms that resolve in a `using` alias RHS. Applied ONLY when emitting
// `global using <name> = <type>;` type-alias declarations - code-body renderings keep the
// Go-visual alias names.
func getUsingAliasSafeTypeName(typeName string) string {
	return golibAliasNameExpr.ReplaceAllStringFunc(typeName, func(match string) string {
		sub := golibAliasNameExpr.FindStringSubmatch(match)
		return sub[1] + golibAliasSafeNames[sub[2]]
	})
}

// oneLineDeclaration joins a printed multi-line declaration into the one line Go would write for it, so a comment
// that keeps it reads as Go: `interface {` and its elements become `interface { ~int; String() string }`.
func oneLineDeclaration(printed string) string {
	var joined strings.Builder

	previous := ""

	for _, line := range strings.Split(printed, "\n") {
		line = strings.TrimSpace(line)

		if len(line) == 0 {
			continue
		}

		if joined.Len() > 0 {
			if strings.HasSuffix(previous, "{") || strings.HasPrefix(line, "}") {
				joined.WriteString(" ")
			} else {
				joined.WriteString("; ")
			}
		}

		joined.WriteString(line)
		previous = line
	}

	return joined.String()
}

// writeBlankTypeComment writes a type declaration named `_` as one comment line, under its doc comment.
func (v *Visitor) writeBlankTypeComment(typeSpec *ast.TypeSpec, doc *ast.CommentGroup) {
	declaration := *typeSpec
	declaration.Doc = nil

	if !v.inFunction {
		if v.options.includeComments && doc != nil {
			v.outputBuilder.WriteString(v.newline)
		}

		v.writeDoc(doc, typeSpec.Pos())
	}

	v.writeDeclarationComment(strings.ReplaceAll(oneLineDeclaration(v.getPrintedNode(&declaration)), "\t", " "))
	v.discardStandAloneComments(typeSpec.Pos(), typeSpec.End())
}

// writeDeclarationComment writes the one-line `// type <declaration>` comment that stands for a type declaration with
// no C# form (a generic alias, an alias of a constraint-only interface). In a function body it opens its own line,
// as every statement does; written as a line of its own there, the first one landed on the function's opening line
// (`local() {    // type N = Number`). At package scope it is a line of its own, as before.
func (v *Visitor) writeDeclarationComment(declaration string) {
	if v.inFunction {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("// type %s", declaration)
		return
	}

	v.writeOutputLn("// type %s", declaration)
}
