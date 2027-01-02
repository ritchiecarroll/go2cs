// visitInterfaceType.go - Gbtc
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

	"github.com/ritchiecarroll/hashset"
)

const InterfaceTypeAttributeMarker = ">>MARKER:INTERFACE_TYPE_ATTRS<<"
const InterfacePostAtributeMarker = ">>MARKER:POST_INTERFACE_ATTRS<<"
const InterfaceDefinitionCommentMarker = ">>MARKER:INTERFACE_DEFINITION_COMMENT<<"
const InterfaceInheritanceMarker = ">>MARKER:INHERITED_INTERFACES<<"
const InterfaceConstraintMarker = ">>MARKER:INTERFACE_CONSTRAINTS<<"

// For interface types with generic constraints, we will be adding a C# type parameter to the
// converted Go interface to handle operators. Since methods in interfaces can have their own
// type constraints, we mark the type so that it will not conflict with generic method types
const TypeT = ShadowVarMarker + "T"

// Handles interface types in context of a TypeSpec
func (v *Visitor) visitInterfaceType(interfaceType *ast.InterfaceType, identType types.Type, name string, doc *ast.CommentGroup, lifted bool, target *strings.Builder) (interfaceTypeName string) {
	// A lift can arrive with an empty name, as a struct's can (visitStructType): the operand of a built-in, `make(chan
	// interface{ Close() error })`, is the argument of a parameter without one. It declared `partial interface  {`.
	if lifted && name == "" {
		name = "type"
	}

	// Consume any pending publicized-type access modifier — an unexported interface used in an
	// exported signature (e.g. testing's `func MainStart(deps testDeps, …)`) is recorded by the
	// accessibility pre-pass and must emit `public` or it defaults to `internal` and is less
	// accessible than the exported member that references it (CS0051). Every other top-level
	// type-kind emitter consumes v.pendingTypeAccess (see visitStructType); the interface emitter
	// was the sole one dropping it. Read and clear at ENTRY: only the top-level declaration carries
	// it, so the lifted/anonymous interfaces visited recursively in the method-scan loop below (and
	// any nested struct/interface lifts) correctly see an empty value.
	access := v.pendingTypeAccess
	v.pendingTypeAccess = ""

	// A type parameter's constraint written in place (liftTypeParamConstraints). Its `where` clause, constraint proxy and
	// shape witness name the lift of its own declaration, so it reuses no lift of another assembly, and none at all where
	// a shape witness was given its name ahead of the visit (registerShapeWitnessInlineConstraint).
	constraintLift := v.pendingConstraintLift
	v.pendingConstraintLift = false
	witnessLift := false

	if iface, ok := identType.(*types.Interface); constraintLift && ok {
		_, witnessLift = shapeWitnessPredictedLifts[iface]
	}

	// A lifted ANONYMOUS interface in an exported signature — go-cmp's `func Reporter(r interface{…})
	// Option` — is recorded by the publicize pre-pass (collectSignatureTypes interns the anonymous
	// type, since a lift has no *types.Object) and must emit `public`, exactly as the struct twin does
	// (liftedIsPublicized in visitStructType). Unconsulted, the lift fell to the function-local
	// `internal` below and was less accessible than the public method taking it (CS0051).
	if access == "" && lifted && (sharedAnonTypeIsPublic(v.info.TypeOf(interfaceType)) || isPublicizedLiftedType(identType) || isPublicizedLiftedType(v.info.TypeOf(interfaceType)) || constraintLift && equalInlineConstraintIsPublic(identType)) {
		access = "public "
	}

	// A FUNCTION-LOCAL interface (declared, or lifted anonymously, inside a function body) has no Go
	// exportedness to read a modifier out of — see the struct twin in visitStructType and the rule in
	// localTypeAccess. Pin it internal so it agrees with the sibling types the same function declares.
	if access == "" {
		access = v.localTypeAccess()
	}

	for _, field := range interfaceType.Methods.List {
		// Check if this is an actual method (has a function type)
		if funcType, ok := field.Type.(*ast.FuncType); ok {
			var indentOffset int

			if v.inFunction {
				indentOffset = 1
			} else {
				indentOffset = -1
			}

			// Loop through function results to check if any are structs
			if funcType.Results != nil {
				for index, resultField := range funcType.Results.List {
					var fieldName string

					if resultField.Names == nil {
						fieldName = fmt.Sprintf("%sR%d", name, index)
					} else {
						fieldName = fmt.Sprintf("%s_%s", name, resultField.Names[0].Name)
					}

					// Check if the return type is a struct or pointer to a struct
					if structType, exprType := v.extractStructType(resultField.Type); structType != nil && !v.liftedTypeExists(structType) {
						v.indentLevel += indentOffset
						v.visitStructType(structType, exprType, fieldName, resultField.Comment, true, target)
						v.indentLevel -= indentOffset
					}

					// Check if the return type is an anonymous interface
					if interfaceType, exprType := v.extractInterfaceType(resultField.Type); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
						// The declaration of an interface begins with its indent, which a package level one has none of to give up.
						savedIndentLevel := v.indentLevel
						v.indentLevel = max(savedIndentLevel+indentOffset, 0)
						v.visitInterfaceType(interfaceType, exprType, fieldName, resultField.Comment, true, target)
						v.indentLevel = savedIndentLevel
					}
				}
			}

			// Loop through function parameters to check if any are structs
			if funcType.Params != nil {
				for _, paramField := range funcType.Params.List {
					for _, paramName := range paramField.Names {
						// Check if the parameter type is a struct or pointer to a struct
						if structType, exprType := v.extractStructType(paramField.Type); structType != nil && !v.liftedTypeExists(structType) {
							v.indentLevel += indentOffset
							v.visitStructType(structType, exprType, fmt.Sprintf("%s_%s", name, paramName.Name), paramField.Comment, true, target)
							v.indentLevel -= indentOffset
						}

						// Check if the parameter type is an anonymous interface
						if interfaceType, exprType := v.extractInterfaceType(paramField.Type); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
							savedIndentLevel := v.indentLevel
							v.indentLevel = max(savedIndentLevel+indentOffset, 0)
							v.visitInterfaceType(interfaceType, exprType, fmt.Sprintf("%s_%s", name, paramName.Name), paramField.Comment, true, target)
							v.indentLevel = savedIndentLevel
						}
					}
				}
			}
		}
	}

	var preLiftIndentLevel int

	// The type parameters a LIFTED interface closes over (liftCapturedTypeParams): crypto/x509's
	// `type constraints[T, V any] struct { permitted interface{ query(V) (T, bool) } }` lifts its field
	// type out of the generic struct, so the lift must carry `<T, V>` or both names are unbound (CS0246,
	// Go 1.26 H7 class E).
	var capturedTypeParams []*types.TypeParam

	// Intra-function type declarations are not allowed in C#
	if lifted {
		// A FUNCTION-LOCAL named interface (`type getter interface{ Get() T }` in a generic function) closes over the
		// enclosing function's parameters as an anonymous one does (`localIface_getter<T>`), and so does one that
		// reaches them only through the local interfaces it embeds: the walk goes through local named types.
		// An interface written in place where no name declares it (`a.(interface{ Get() T })`) has no identType: its own
		// type is what the walk reads.
		if identType != nil {
			capturedTypeParams = liftCapturedTypeParams(identType)
		} else {
			capturedTypeParams = liftCapturedTypeParams(v.getType(interfaceType, false))
		}

		// Structurally IDENTICAL anonymous interfaces are ONE Go type — the interface twin of
		// visitStructType's dedup (that function's own anonLiftKey/lookupDynamicTypeName block),
		// which this type never had. Without it, two occurrences of the same anonymous interface
		// shape each mint their OWN nominally-distinct C# type, and passing one where the other
		// is expected fails even though Go calls them one type. Concretely: runtime's
		// `ifaceHash(i interface{ F() }, seed uintptr)` (alg.go, production) and hash_test.go's
		// `IfaceKey.i interface{ F() }` field share this exact shape; hash_test.go calls the
		// production function through the export_test.go bridge (`IfaceHash(k.i, 0)`), so
		// `k.i`'s field type must BE `ifaceHash_i`, not a second `IfaceKey_i` (CS1503).
		// Checked in order: the same-pass registry (lookupDynamicTypeName — a within-pass reuse
		// interfaces never had either, mirroring the struct side), then production's registry
		// (lookupProductionDynamicTypeName — the reference-model `-tests` case: a later test
		// pass adopting a name PRODUCTION already lifted and published via GoDynamicTypeLift;
		// see seedProductionDynamicTypeLifts). A hit means an equivalent type already compiles
		// somewhere reachable, so no new declaration is emitted at all — return its name.
		//
		// C#'s rule is TYPE accessibility >= MEMBER accessibility, so a reuse is only unsafe when
		// the member this lift names (liftNameNeedsPublicType — the segment after the lift name's
		// last underscore, i.e. the actual field/param Go declared) is EXPORTED. AnonymousInterfaces'
		// `WithInlineField.R` (exported field, so the "R" segment needs public) reusing
		// `takesReader_r` (internal by name — first character 't' — for an unrelated unexported
		// param) is exactly the case this correctly refuses: CS0050/CS0051/CS0052 if it didn't. An
		// unexported member — hash_test.go's `IfaceKey.i` field, the "i" segment — never conflicts
		// with ANY reuse: internal is C#'s accessibility floor, so `ifaceHash_i` (also internal) is
		// always safe for it, even though the COMBINED name "IfaceKey_i" itself reads public by
		// first character (an earlier, wrong version of this check compared combined names and
		// rejected that exact reuse). A FUNCTION-LOCAL lift needs no check at all: localTypeAccess
		// writes an EXPLICIT `internal` there, overriding name inference entirely, so reuse is
		// always safe regardless of case. Falling through to a fresh mint when the check fails is
		// always safe — it only forgoes a dedup opportunity, never breaks one.
		//
		// The struct twin's account of the THIRD disjunct, moved here verbatim from
		// visitStructType.go on 2026-11-20 (it holds for both visitors):
		// A THIRD disjunct used to also allow reuse whenever generatedTypeScope(existing) read
		// "public" — trusting the CANDIDATE's own name-based accessibility guess as a stand-in for
		// its real recorded accessibility. That guess cannot see localTypeAccess's override: a
		// package-wide-registered function-local type is ALWAYS internal regardless of what its
		// mangled name's capitalization suggests (localTypeAccess's own doc comment), so the guess
		// reads "public" for any such type whose enclosing function happens to be exported —
		// exactly reflect's `TestTypeFieldOutOfRangePanic_i` (all_test.go, function-local, always
		// internal) reused by `Δtypeᴛ37`'s public field `A` (visiblefields_test.go): CS0052/50/51.
		// 0d6549ae5 widened package-wide registration to call-boundary function-local lifts, which
		// is what first let a name-mangling-inherits-the-enclosing-function registrant reach this
		// check at all — the guess itself was always unsound here, just never exercised against
		// one before. Removed rather than repaired: a truthful check needs the candidate's REAL
		// recorded accessibility, which means seeing past this file's own visit (cross-file,
		// concurrent, no barrier here the way deferredDynamicTypeName's marker path has), and the
		// fallback is unconditionally safe regardless. Measured before removing it (the
		// cross-tier census, 2026-09-01): 0 hits in the whole `-stdlib` corpus, 2 in reflect's own
		// `-tests` (both false — guess public, actual internal), 0 in the five reflect-importer
		// canaries' `-tests` — this removal costs no currently-safe dedup anywhere measured.
		//
		// The disjunct is now RESTORED on the truthful fact the removal said was missing:
		// liftDeclaredPublic reads the access modifier the lift was actually DECLARED with
		// (recordLiftDeclaredPublic, below), not a guess from its name. File visits within a
		// package are sequential, so the record is complete for every earlier file. Without it, an
		// exported field whose type repeats an exported signature's anonymous interface minted a
		// second, identical lift (AnonLiftOnePerType guards it).
		// (The pointer this paragraph replaced read: "the struct twin's comment (visitStructType.go)
		// has the full account", with the census of 2026-09-01: 0 hits `-stdlib`-wide, 2 in reflect's
		// own `-tests`, both false, 0 in the five reflect-importer canaries' `-tests`.)
		// A lift that closes over type parameters is never reused or registered by signature: its
		// signature text names `T`/`V`, which mean something different in every generic declaration.
		// Nor does `type near interface{ N() }` in a function reuse the lift of `interface{ N() }`, or lend it its own: a
		// declared type is identical to no other.
		_, declared := identType.(*types.Named)

		if signatureType := v.getType(interfaceType, false); signatureType != nil && len(capturedTypeParams) == 0 && !declared && !witnessLift {
			signature := liftSignature(signatureType)
			existing := lookupDynamicTypeName(signature)
			admissible := existing != "" && (v.inFunction || !liftNameNeedsPublicType(name) || liftDeclaredPublic(existing) || v.liftMayBeInternal(name, signatureType))

			// The PRODUCTION-registry arm carries an accessibility question the same-pass arm above
			// cannot have: its candidate may live in ANOTHER assembly, and this arm emits no
			// declaration at all. 2026-09-01, bisected to 5442b402e — `errors`' external suite (all
			// four of its test files are `package errors_test`, so its production csproj carries no
			// InternalsVisibleTo) adopted production's internal `is_typeᴛ1` for join_test.go's
			// function-local `interface{ Unwrap() []error }`: `join_test.cs(49,48): error CS0122:
			// 'errors_package.is_typeᴛ1' is inaccessible due to its protection level`. A
			// cross-assembly reuse is admissible only when the reused declaration is REACHABLE from
			// the assembly doing the reusing — see productionLiftReuseReachable, which is why
			// neither `v.inFunction` nor liftNameNeedsPublicType may ESCAPE the check here the way
			// they legitimately do above (both reason within ONE assembly, so they are conjoined
			// with the reachability rule, not replaced by it). Falling through to a fresh mint is
			// exactly what this emission did before 5442b402e.
			if existing == "" {
				existing = lookupProductionDynamicTypeName(signature)
				admissible = productionLiftReuseReachable(existing, v.options) &&
					(v.inFunction || !liftNameNeedsPublicType(name) || v.productionLiftFitsLiteral(name, signature, signatureType))
			}

			// An IMPORTED package's public lift of an identical interface (importedIdenticalInterfaceLift), the twin of
			// visitStructType's imported arm: Go calls the two one type, so this package declares none of its own. The
			// name is public in its own assembly, so no accessibility test of this package's applies.
			if !admissible {
				if iface, ok := signatureType.(*types.Interface); ok {
					if imported := v.importedIdenticalInterfaceLift(iface); imported != "" {
						existing, admissible = imported, true
					}
				}
			}

			if admissible && !(constraintLift && strings.Contains(existing, ".")) {
				if identType != nil {
					v.liftedTypeMap[identType] = existing
				}

				v.liftedTypeMap[signatureType] = existing

				return existing
			}
		}

		if v.inFunction {
			if target == nil {
				target = &strings.Builder{}
			}

			if !strings.HasPrefix(name, v.currentFuncName+"_") {
				name = fmt.Sprintf("%s_%s", v.currentFuncName, name)
			}

			preLiftIndentLevel = v.indentLevel
			v.indentLevel = 0
		}

		// Within the declaration that owns the captured parameters, one signature is one Go type
		// (crypto/x509's `permitted` and `excluded`): reuse the first lift, never across declarations.
		capturedKey := ""

		if len(capturedTypeParams) > 0 && !declaresTypeParams(identType) {
			capturedKey = capturedLiftKey(capturedTypeParams, v.getType(interfaceType, false))

			if existing, ok := v.capturedLiftNames[capturedKey]; ok {
				v.registerCapturedInterfaceLift(v.getType(interfaceType, false), existing, access)
				reference := existing + liftedTypeParamList(capturedTypeParamNames(capturedTypeParams))
				v.liftedTypeMap[identType] = reference
				v.liftedTypeMap[v.getType(interfaceType, false)] = reference

				if v.inFunction {
					v.indentLevel = preLiftIndentLevel
				}

				return existing
			}
		}

		interfaceTypeName = v.getUniqueLiftedTypeName(name)
		liftedReference := interfaceTypeName

		if capturedKey != "" {
			if v.capturedLiftNames == nil {
				v.capturedLiftNames = map[string]string{}
			}

			v.capturedLiftNames[capturedKey] = interfaceTypeName
		}

		// A generic one keeps its bare name here: each use writes the arguments (localGenericOuterParams).
		if len(capturedTypeParams) > 0 && !declaresTypeParams(identType) {
			liftedReference += liftedTypeParamList(capturedTypeParamNames(capturedTypeParams))
			v.registerCapturedInterfaceLift(v.getType(interfaceType, false), interfaceTypeName, access)
		}

		v.liftedTypeMap[identType] = liftedReference
		v.liftedTypeMap[v.getType(interfaceType, false)] = liftedReference

		// Lifted interfaces are shared across the package so other files can resolve
		// cross-file references to the anonymous type — INCLUDING function-scoped lifts,
		// which hoist to file level and are referenced from other files' CALL sites
		// (internal/trace's `readBatch(r interface{io.Reader; io.ByteReader})`, cast at
		// generation.go's `readBatch(r)`: the GoImplement attribute and the adapter class
		// name need the lifted name — the raw Go literal's `}` breaks the assembly
		// attribute parse, CS1730 cascade). Mirrors the lifted anonymous-struct
		// registration (visitStructType); see convertToInterfaceType for the resolution.
		// A witness's own lift beside an earlier one of the same Go type leaves that one the type's name.
		shared := len(capturedTypeParams) == 0 && !declaresTypeParams(identType) && !(witnessLift && identType != nil && lookupDynamicTypeName(liftSignature(identType)) != "")

		if identType != nil && shared {
			registerDynamicTypeName(liftSignature(identType), interfaceTypeName)
		}

		if t := v.getType(interfaceType, false); t != nil && shared {
			if !declared {
				registerDynamicTypeName(liftSignature(t), interfaceTypeName)
			}

			access = publicMemberLiftAccess(t, interfaceTypeName, access)
			recordLiftDeclaredPublic(interfaceTypeName, access)
		}
	} else {
		interfaceTypeName = name
	}

	if target == nil {
		target = v.outputBuilder

		if !v.inFunction {
			target.WriteString(v.newline)
		}
	}

	v.writeDocString(target, doc, interfaceType.Pos())

	var structuralBases []string
	var canonicalStructuralBases []string
	structuralCovered := map[string]string{}
	var structuralSupplied map[string]bool
	var structuralSplit map[string][2]types.Type

	// Structural (non-embedded) satisfaction of an imported interface is emitted as C#
	// interface inheritance: Go converts fs.File to io.Reader implicitly because the method
	// set suffices, but C# interfaces are nominal, so the declaration site must carry the
	// link (os's CopyFS passes an fs.File to io.Copy — CS1503). Inheritance is
	// identity-preserving (no adapter wrapper — the dynamic value flows through type asserts)
	// and free at every downstream conversion site. Skipped for lifted/dyn interfaces
	// (reflection-implemented) and for constraint interfaces (generic machinery).
	if !lifted && identType != nil {
		hasConstraint := false

		for _, method := range interfaceType.Methods.List {
			if len(method.Names) == 0 && method.Type != nil {
				if isConstraint, _ := v.isTypeConstraint(method.Type); isConstraint {
					hasConstraint = true
					break
				}
			}
		}

		if !hasConstraint {
			structuralBases, canonicalStructuralBases, structuralCovered, structuralSupplied, structuralSplit = v.getStructuralInterfaceBases(interfaceType, identType)
		}
	}

	demandedBases := slices.DeleteFunc(v.demandedConstraintBases(interfaceType, identType), func(demand constraintDemand) bool {
		_, canonical := v.demandedBaseNames(demand)
		return slices.Contains(canonicalStructuralBases, canonical)
	})

	result := &strings.Builder{}
	inheritedInterfaces := []string{}
	canonicalInheritedInterfaces := []string{}
	typeConstraints := hashset.HashSet[ConstraintType]{}
	var operatorSets hashset.HashSet[OperatorSet]
	outerIndent := v.indent(v.indentLevel)

	// A GENERIC interface — one whose own Go type parameter is USED in its member signatures
	// (crypto/elliptic's `nistPoint[T]`, whose `Add(T, T) T` / `SetBytes([]byte) (T, error)`
	// mention T) — must carry its `<T>` type parameters (and any constraints) in C#, exactly
	// like a generic struct. Without them the declaration is arity-0 `interface nistPoint`, yet
	// a type-parameter constraint that references it renders the instantiated arity-1 name
	// `where Point : nistPoint<Point>` (getGenericDefinition/getAliasQualifiedTypeName spell it that way) — an
	// arity mismatch (CS0308) — and every bare `T` in a member is undefined (CS0246). Go's
	// OPERATOR constraint interfaces (`Ordered`) are arity-0 in Go, so getGenericDefinition
	// yields nothing for them and the separate `<ΔT>` operator machinery below is untouched.
	// Skipped for lifted/anonymous interfaces (reflection-implemented, never generic here), except a GENERIC
	// interface declared in a function: it is lifted, and its parameters are its own.
	genericTypeParams := ""
	genericConstraints := ""

	if identType != nil && (!lifted || declaresTypeParams(identType)) {
		genericTypeParams, genericConstraints = v.getGenericDefinition(identType)
	} else if len(capturedTypeParams) > 0 {
		genericTypeParams = liftedTypeParamList(capturedTypeParamNames(capturedTypeParams))
	}

	// A parameter named like a method of the interface is renamed in this declaration, its record included.
	shadowed := typeParamsNamedLikeMethods(genericTypeParams, v.getType(interfaceType, false))
	genericTypeParams = renameTypeParams(genericTypeParams, shadowed)

	result.WriteString(outerIndent)
	result.WriteString(fmt.Sprintf("%s%spartial interface %s%s%s%s%s{", InterfaceTypeAttributeMarker, InterfacePostAtributeMarker, getSanitizedIdentifier(interfaceTypeName), genericTypeParams, InterfaceDefinitionCommentMarker, InterfaceInheritanceMarker, InterfaceConstraintMarker))
	result.WriteString(v.newline)

	v.indentLevel++
	innerIndent := v.indent(v.indentLevel)

	// The methods the emitted C# bases supply: a Go EMBED's full method set, and every structural
	// base's. A member the interface also declares is re-declared below and HIDES the inherited
	// slot, so it takes `new` (CS0108 without it). Go allows the duplicate when the signatures
	// match, which they must for the program to type-check.
	baseSupplied := v.embeddedInterfaceMethodNames(interfaceType)

	for name := range structuralSupplied {
		baseSupplied[name] = true
	}

	// An unnamed interface the package spells with other embeds too has those as its bases (unitedInterfaceLifts.go).
	var united *unitedInterface

	if lifted && len(capturedTypeParams) == 0 {
		if iface, ok := v.getType(interfaceType, false).(*types.Interface); ok && spellsNamedEmbeds(iface) {
			united = unitedInterfaceOf(iface)
		}
	}

	demandedMembers := map[string]bool{}

	for _, base := range demandedBases {
		for method := range base.base.Underlying().(*types.Interface).Methods() {
			demandedMembers[method.Name()] = true
		}
	}

	for _, method := range interfaceType.Methods.List {
		if len(method.Names) == 1 {
			// A declared member covered by a structural base is inherited, not re-declared —
			// redeclaring would HIDE the base member (distinct C# members, implementers would
			// need both). Its signature is guaranteed compatible: the base was only chosen
			// because types.Implements matched the full method set.
			//
			// The member's Go doc still belongs here, at its Go position: the doc verbatim, then one line naming
			// the method as Go spells it and the base that now supplies it. Without that line the doc would read
			// as the doc of the member after it (net.Conn's Read, Write and Close, supplied by io.ReadWriteCloser).
			if base, covered := structuralCovered[method.Names[0].Name]; covered {
				if method.Doc != nil && v.options.includeComments {
					v.writeDocString(result, method.Doc, method.Pos())
					goSpec := method.Names[0].Name + strings.TrimPrefix(strings.Join(strings.Fields(v.getPrintedNode(method.Type)), " "), "func")
					result.WriteString(fmt.Sprintf("%s// %s is provided by %s%s", innerIndent, goSpec, base, v.newline))
				}

				continue
			}

			v.writeDocString(result, method.Doc, method.Pos())

			goMethodName := method.Names[0].Name
			csMethodName := getSanitizedFunctionName(goMethodName)
			typeLenDeviation := token.Pos(len(csMethodName) - len(goMethodName))
			methodType := v.info.ObjectOf(method.Names[0]).(*types.Func)

			if methodType == nil {
				panic("@visitInterfaceType - Failed to find interface method \"" + goMethodName + "\" in the type info")
			}

			signature := methodType.Signature()
			resultSignature := v.generateResultSignature(signature)
			parameterSignature, _ := v.generateParametersSignature(signature, false)

			typeLenDeviation += token.Pos(len(parameterSignature) - v.getSourceParameterSignatureLen(signature))
			typeLenDeviation += token.Pos(len(resultSignature) - v.getSourceResultSignatureLen(signature))

			// A dyn lift's member may redeclare a member it later inherits (dynamicInterfaceBase.go):
			// the marker resolves to `new ` exactly then, and to nothing everywhere else.
			memberModifier := ""

			if demandedMembers[goMethodName] || united != nil && united.supplies(goMethodName) {
				memberModifier = "new "
			} else if lifted && len(capturedTypeParams) == 0 {
				memberModifier = dynamicNewMarker(interfaceTypeName)
			} else if !lifted && baseSupplied[goMethodName] {
				memberModifier = "new "
			}

			// A method whose Go name starts with Δ keeps it for golib's method-set matching in a [GoName] stamp, and a
			// method's array results state their dims on its return value, which golib reads for Method(i).Type.Out(i).
			goNameStamp := goNameAttr(goMethodName, csMethodName) + returnSigDimsAttribute(signature)
			typeLenDeviation += token.Pos(len(goNameStamp))

			result.WriteString(fmt.Sprintf("%s%s%s%s %s(%s);", innerIndent, goNameStamp, memberModifier, resultSignature, csMethodName, parameterSignature))
			v.writeCommentString(result, method.Comment, method.Type.End()+typeLenDeviation)
			result.WriteString(v.newline)
		} else if method.Type != nil {
			if isConstraint, methodCount := v.isTypeConstraint(method.Type); isConstraint {
				// Collapse multi-line constraint unions (e.g. "~int | ... | ~string" spanning
				// several source lines) onto a single comment line; otherwise the continuation
				// lines are emitted as raw, uncompilable C# inside the interface body.
				constraintText := strings.Join(strings.Fields(v.getPrintedNode(method.Type)), " ")
				result.WriteString(fmt.Sprintf("%s//  Type constraints: %s%s", innerIndent, constraintText, v.newline))
				typeConstraints.UnionWithSet(v.getConstraintTypeSetFromExpr(method.Type))
				operatorSets = getOperatorSet(typeConstraints)

				// Lines that restrict one another leave the operators of the types they have in common.
				if narrowed := v.constraintNarrowedTo(interfaceType, method); narrowed != nil {
					operatorSets = getOperatorSet(v.getConstraintTypeSetFromType(narrowed))
				}

				result.WriteString(fmt.Sprintf("%s// Derived operators: %s%s", innerIndent, getOperatorSetAsString(operatorSets), v.newline))

				// If type constraint constains any methods, add it to the inherited interfaces
				if methodCount > 0 {
					implementer := fmt.Sprintf("<%s>", TypeT)

					if embed, ok := v.getType(method.Type, false).Underlying().(*types.Interface); ok && interfaceTermsAreFuncs(embed) {
						implementer = ""
					}

					inheritedInterfaces = append(inheritedInterfaces, v.convExpr(method.Type, nil)+implementer)
				}
			} else {
				// Go's built-in `comparable` is not a C# base. It admits every ==-able type, a set no
				// C# interface describes — golib's `comparable<T>` CRTP is implemented by NOTHING,
				// which is exactly why the bare-constraint arm emits no C# constraint for it
				// (constraintOperations.go). Embedded, it was appended to the inheritance list as a
				// bare `comparable`, which is that unimplementable generic named with no type
				// argument: CS0305 on net/netip's `type netipTypeCmp interface{ comparable; netipType }`.
				// It contributes no methods, so dropping it leaves the interface's C# surface exact —
				// and leaves it a method set, which is the form the constraint side can express.
				if embedType := v.getType(method.Type, false); embedType != nil && (isPredeclaredComparable(embedType) || isEmptyMethodSet(embedType)) {
					continue
				}

				isDynamicInterface := v.isDynamicInterface(method.Type)

				// Go's embed moves to the C# base list, but its Go doc stays in the body at the embed's Go position,
				// followed by one line naming the embed as Go spells it, so the doc does not read as the next
				// member's (hash.Hash's `io.Writer`).
				if method.Doc != nil && v.options.includeComments && !isDynamicInterface {
					v.writeDocString(result, method.Doc, method.Pos())
					result.WriteString(fmt.Sprintf("%s// %s is inherited%s", innerIndent, strings.Join(strings.Fields(v.getPrintedNode(method.Type)), " "), v.newline))
				}

				if isDynamicInterface {
					v.indentLevel--
					v.removeLastLineFeed(result)
					v.removeLastLineFeed(v.outputBuilder)
				}

				// A LIFTED interface EMBEDDED in another interface must name the lifted
				// declaration. reflect's TestMethodPkgPath declares `type I interface{…}` and
				// then `type i interface{ I; … }` in the same function body: both hoist to
				// member level, but the embed rendered the bare Go name `I`, which exists
				// nowhere after the hoist — CS0246, with the rest of all_test.cs behind it.
				// Re-resolve through liftedNameFor first: the same hoist-aware lookup
				// visitArrayType / visitChanType / visitMapType already make for their element,
				// key and value types. A package-level embed is not in the map and renders
				// exactly as before, so nothing else in the corpus moves.
				embedName := ""

				if embedType := v.getType(method.Type, false); embedType != nil {
					if liftedEmbed, ok := v.liftedNameFor(embedType); ok {
						embedName = getSanitizedIdentifier(liftedEmbed)
					}
				}

				if embedName == "" {
					embedName = v.rootedForeignFileEmbed(method.Type, v.convExpr(method.Type, nil))
				}

				inheritedInterfaces = append(inheritedInterfaces, embedName)

				// Track the CANONICAL (full-name) render too: the duplicate-implementation
				// prune keys interfaceImplementations by getFullyQualifiedTypeName (a FOREIGN embed
				// records `go.io.fs_package.FileInfo`), so the alias render alone
				// (`fs.FileInfo`) never matches and both the derived and base impls emit
				// the same explicit members (zip headerFileInfo : fileInfoDirEntry +
				// fs.FileInfo, CS8646 ×6/CS0111 ×2).
				if embedType := v.getType(method.Type, false); embedType != nil {
					canonicalName := convertToCSTypeName(v.getFullyQualifiedTypeName(embedType, false))

					if canonicalName != "" {
						canonicalInheritedInterfaces = append(canonicalInheritedInterfaces, canonicalName)
					}
				}

				if isDynamicInterface {
					v.indentLevel++
					v.outputBuilder.WriteString(v.newline)
				}
			}
		} else {
			panic("@visitInterfaceType - Unexpected method declaration in interface: %s" + v.getPrintedNode(method))
		}
	}

	// Go merges a method two or more embedded interfaces declare into ONE method of this interface (identical
	// signatures, Go 1.14). C# keeps each embed as a base interface and the method declared only there, so every
	// lookup on this interface finds two members and is ambiguous (CS0121): the calls the converter writes, which
	// overlappingInterfaceMethodOwner casts, but also a generated adapter forwarding to a value of this interface,
	// a call on a type parameter it constrains, a method value, and hand-written C#, which no cast reaches.
	// The interface redeclares each such method once: the redeclaration hides the inherited members, and every
	// implementer fills it with the method that fills them.
	v.writeMergedEmbeddedMethods(result, interfaceType, innerIndent)

	// A member a declared embed and a structural base supply through different C# declarations is the same ambiguity
	// (getStructuralInterfaceBases), re-declared the same way unless the interface already declares it.
	v.writeStructuralSplitMethods(result, interfaceType, structuralSplit, innerIndent)
	v.writeDemandedMethods(result, interfaceType, demandedBases, structuralSplit, innerIndent)

	if united != nil {
		iface := v.getType(interfaceType, false).(*types.Interface)
		own, _ := namedEmbedsOf(iface)

		for _, embed := range united.embeds {
			if !holdsType(own, embed) {
				inheritedInterfaces = append(inheritedInterfaces, v.getCSharpTypeName(embed))
				canonicalInheritedInterfaces = append(canonicalInheritedInterfaces, convertToCSTypeName(v.getFullyQualifiedTypeName(embed, false)))
			}
		}

		v.writeUnitedMethods(result, iface, united, innerIndent)
	}

	v.indentLevel--
	result.WriteString(v.indent(v.indentLevel))
	result.WriteRune('}')
	result.WriteString(v.newline)

	// Structural bases follow declared embeds, deduplicated against them
	for _, base := range structuralBases {
		if !slices.Contains(inheritedInterfaces, base) {
			inheritedInterfaces = append(inheritedInterfaces, base)
		}
	}

	for _, base := range demandedBases {
		if name, canonical := v.demandedBaseNames(base); !slices.Contains(inheritedInterfaces, name) {
			inheritedInterfaces = append(inheritedInterfaces, name)
			canonicalInheritedInterfaces = append(canonicalInheritedInterfaces, canonical)
		}
	}

	inheritedResult := ""

	// The CRTP `<ΔT>` marker list serves Go's ARITY-0 constraint interfaces (`Ordered`,
	// `Number`) — a GENERIC constraint interface (`PtrOf[T any] interface{ *T }`) already
	// carries its own `<T>` list above, and appending both produced a malformed double list
	// (`PtrOf<T><ΔT>`, CS1003). It is the declaration's type-parameter list, so the definition
	// comment follows it (go2cs-gen reads the comment after the list's `>`).
	crtpTypeParams := ""

	if iface, ok := v.info.TypeOf(interfaceType).(*types.Interface); len(typeConstraints) > 0 && genericTypeParams == "" && !(ok && iface.NumMethods() > 0 && interfaceTermsAreFuncs(iface)) {
		crtpTypeParams = fmt.Sprintf("<%s>", TypeT)
	}

	interfaceAttrs := ""
	postAttrs := " "

	if lifted {
		// Add "dyn" implementation attribute to lifted types since
		// they cannot be directly implemented in C# code. For these
		// types, a reflection based type implementation is used when
		// type assertions and comparisons are needed.
		interfaceAttrs = "dyn"
	}

	// The generated operator machinery, like the `<ΔT>` marker list above, serves ARITY-0
	// constraint interfaces — for a GENERIC constraint interface (`PtrOf[T any] interface{ *T }`)
	// the go2cs-gen InterfaceTypeTemplate would reference the marker parameter the declaration
	// no longer carries (CS0246 on ΔT in the .g.cs).
	if len(operatorSets) > 0 && genericTypeParams == "" {
		if len(interfaceAttrs) > 0 {
			interfaceAttrs += "; "
		}

		interfaceAttrs += fmt.Sprintf("operators = %s", getOperatorSetAttributes(operatorSets))
		postAttrs = v.newline
	}

	// The definition (`dyn`, `operators = …`) rides the declaration's name as its face-lift comment
	// (goTypeMarker), so no attribute precedes the declaration and nothing separates it from
	// `partial interface`. A definition no comment can hold keeps the attribute and its separator.
	goTypeAttr, goTypeComment := goTypeMarker(interfaceAttrs)

	if goTypeAttr == "" {
		postAttrs = ""
	} else {
		goTypeAttr = strings.TrimSuffix(goTypeAttr, " ")
	}

	// The declaration's type-parameter list for the package_info.cs accessibility section: a
	// GENERIC interface carries its own `<T…>`, while an arity-0 CONSTRAINT interface carries the
	// CRTP `<ΔT>` marker the inheritance slot supplies above (the two are mutually exclusive by the
	// same condition used there). The section's part must repeat the list verbatim — partial
	// declarations of a generic type agree on parameter names.
	declaredTypeParams := genericTypeParams

	if len(typeConstraints) > 0 && genericTypeParams == "" {
		declaredTypeParams = fmt.Sprintf("<%s>", TypeT)
	}

	// The internal white-box test bridge writes no accessibility record, so a package-level lift there stayed bare: a
	// private nested type until go2cs-gen's own part joins it, which the generator cannot see. An assembly-level record
	// naming an instantiation of a private generic interface (`GoImplement<ints, own_src<nint>>`) then reads as its
	// DEFINITION, and the implementation was written over the interface's own T (CS0246). The declaration carries the
	// scope the generator would give it.
	if access == "" && v.options.testInlineTypeAccess && declaredTypeParams != "" {
		access = generatedTypeScope(getSanitizedIdentifier(interfaceTypeName)) + " "
	}

	// Inject the publicized access modifier (if any) into the slot ahead of `partial interface`:
	// after the attribute and its separator (" ", or a newline when operator sets are present) when
	// one is written, else at the start of the declaration. Empty when not publicized — no churn.
	postAttrs += access

	// A lifted function-local NAMED interface carries its original Go name, exactly as
	// visitStructType stamps a lifted function-local struct. Without it the pair is asymmetric —
	// 68 stamped struct lifts against 0 stamped interface lifts corpus-wide — and go2cs-gen's
	// embedded-interface promotion cannot see the embed at all: it identifies an embedded interface
	// field by matching the FIELD name to the interface type's simple name, and a function-local
	// lift renames the TYPE to `<Func>_<name>` while the field keeps `<name>`. For
	// `func TestCallPanic() { type T1 interface{…}; type T2 struct { T1 } }` the field is `T1` and
	// the type is `TestCallPanic_T1`, the match fails, and promotion falls back to naming the TYPE
	// as the accessor — `recvᴛ.TestCallPanic_T1.Y()`, a member that does not exist (CS1061/CS0120,
	// reflect's all_test).
	//
	// Anonymous lifts have no Go name to stamp, matching the struct side's condition.
	var localNameAttr string

	if lifted && v.inFunction {
		if named, ok := identType.(*types.Named); ok {
			localNameAttr = v.goLocalNameStamp(named)
		}
	} else if !v.inFunction {
		// A package-level interface whose Go name starts with Δ keeps it in a [GoName] stamp (localNameAttrFor).
		localNameAttr = v.localNameAttrFor(identType)
	}

	// In the internal white-box test bridge (testInlineTypeAccess) no metadata file receives the record:
	// recordTypeAccessibility hands its attributes back to be written on the declaration itself, which is
	// where the struct side already writes its stamp. Discarding them left a function-local interface in an
	// internal _test.go file with no [GoLocalName], so go2cs-gen could not find the struct field embedding it
	// and forwarded to `recvᴛ.<Func>_<name>.F()` (CS0120/CS1061, BurntSushi/toml's encode test). Outside
	// that mode the record is written to package_info.cs and nothing comes back.
	if inlineAttrs := v.recordTypeAccessibility("interface", getSanitizedIdentifier(interfaceTypeName), declaredTypeParams, access, localNameAttr); inlineAttrs != "" {
		postAttrs = strings.TrimSuffix(postAttrs, access) + inlineAttrs + access
	}

	if len(inheritedInterfaces) > 0 {
		inheritedResult += " :" + v.newline

		for i, inheritedInterface := range inheritedInterfaces {
			if i > 0 {
				inheritedResult += "," + v.newline
			}

			inheritedResult += innerIndent + inheritedInterface
		}

		inheritedResult += v.newline + outerIndent

		// Track which interfaces this interface inherits from so duplicate interface
		// implementations can be avoided. The set carries BOTH the alias render (emission
		// form) and the canonical full-name render — the prune's implementation-map keys
		// are canonical, so the alias form alone never matched a foreign base (zip's
		// headerFileInfo implemented fs.FileInfo twice, CS8646 x6).
		trackedInheritances := append([]string{}, inheritedInterfaces...)
		trackedInheritances = append(trackedInheritances, canonicalInheritedInterfaces...)
		trackedInheritances = append(trackedInheritances, canonicalStructuralBases...)

		packageLock.Lock()
		interfaceInheritances[interfaceTypeName] = hashset.NewHashSet(trackedInheritances)
		packageLock.Unlock()
	} else {
		inheritedResult += " "
	}

	target.WriteString(renameTypeParams(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(result.String(),
		InterfaceTypeAttributeMarker, goTypeAttr),
		InterfacePostAtributeMarker, postAttrs),
		InterfaceDefinitionCommentMarker, crtpTypeParams+goTypeComment),
		InterfaceInheritanceMarker, inheritedResult),
		InterfaceConstraintMarker, genericConstraints), shadowed))

	if lifted && v.inFunction {
		if v.currentFuncPrefix.Len() > 0 {
			v.currentFuncPrefix.WriteString(v.newline)
		}

		v.currentFuncPrefix.WriteString(target.String())
		target.Reset()
		v.indentLevel = preLiftIndentLevel
	}

	return
}

// getStructuralInterfaceBases finds EXPORTED method interfaces from directly imported packages
// whose method sets are STRICT subsets of the declared interface's — Go satisfies such
// conversions structurally, so the C# declaration inherits them and skips re-declaring the
// covered members. The strict-subset guard also rules out inheritance cycles (equal method
// sets can never inherit each other). Candidates already covered by a declared EMBED are
// skipped (the embed emission handles those, and a second differently-rendered base of the
// same type would be a duplicate-interface error). Returns the rendered base type names, the
// covered method names (each supplied by exactly one base, so not re-declared), and every method
// name any listed base supplies (a re-declared one of those hides the inherited slot: `new`).
func (v *Visitor) getStructuralInterfaceBases(interfaceType *ast.InterfaceType, identType types.Type) ([]string, []string, map[string]string, map[string]bool, map[string][2]types.Type) {
	named, ok := identType.(*types.Named)

	if !ok {
		return nil, nil, nil, nil, nil
	}

	iface, ok := named.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 {
		return nil, nil, nil, nil, nil
	}

	var embeddedTypes []types.Type

	for _, method := range interfaceType.Methods.List {
		if len(method.Names) == 0 && method.Type != nil {
			if embedType := v.getType(method.Type, false); embedType != nil {
				if _, isIface := embedType.Underlying().(*types.Interface); isIface {
					embeddedTypes = append(embeddedTypes, embedType)
				}
			}
		}
	}

	bases := structuralInterfaceBaseSet(named, v.pkg, embeddedTypes)

	if len(bases) == 0 {
		return nil, nil, nil, nil, nil
	}

	baseNames := make([]string, 0, len(bases))
	canonicalBaseNames := make([]string, 0, len(bases))
	coveredCounts := map[string]int{}
	coveredBy := map[string]string{}

	// A base as Go spells it from this package (`io.ReadWriteCloser`), for the line that names it in the body
	goSpelling := func(p *types.Package) string {
		if p == v.pkg {
			return ""
		}

		return p.Name()
	}

	for _, candidate := range bases {
		candidateIface := candidate.Underlying().(*types.Interface)

		// Reference through the file-local package ALIAS (`CrossPkgLib.Labeled`, user-ruled
		// style, mirroring the foreign-adapter references): getAliasQualifiedTypeName both yields the
		// aliased form and registers the file-local using — needed because the declaring
		// Go FILE may not import the candidate's package (fs.go declares File without
		// importing io).
		baseNames = append(baseNames, convertToCSTypeName(v.getAliasQualifiedTypeName(candidate, false)))

		// The CANONICAL (full-name) render feeds the duplicate-implementation prune,
		// which keys interfaceImplementations by getFullyQualifiedTypeName (see visit tracking).
		canonicalBaseNames = append(canonicalBaseNames, convertToCSTypeName(v.getFullyQualifiedTypeName(candidate, false)))

		// The base's FULL method set (embedded members included) is inherited
		for k := 0; k < candidateIface.NumMethods(); k++ {
			coveredCounts[candidateIface.Method(k).Name()]++
			coveredBy[candidateIface.Method(k).Name()] = types.TypeString(candidate, goSpelling)
		}
	}

	// A member covered by exactly ONE listed base is inherited and skipped. A member covered
	// by TWO OR MORE bases (interfaces that share a method without subsuming each other) is
	// RE-DECLARED instead: the redeclaration hides both inherited slots, so a call through
	// this interface stays unambiguous (CS0121) — Go needs only one method to satisfy all.
	//
	// A member a declared EMBED and a structural base supply through DIFFERENT C# declarations is the same diamond
	// one level over: ShakeHash embeds hash.Hash and inherits hash.XOF, and BlockSize and Reset are declared in both,
	// so a call through ShakeHash binds two members (CS0121). It is re-declared too, from the method's own signature.
	// A member both reach through ONE declaration (Write, declared once in io.Writer) is no diamond and stays inherited.
	split := structuralEmbedSplitMembers(bases, embeddedTypes)
	covered := map[string]string{}
	supplied := map[string]bool{}

	for name, count := range coveredCounts {
		supplied[name] = true

		if _, isSplit := split[name]; count == 1 && !isSplit {
			covered[name] = coveredBy[name]
		}
	}

	return baseNames, canonicalBaseNames, covered, supplied, split
}

// structuralEmbedSplitMembers returns each member a structural base and a declared embed supply through different C#
// declarations, with the two declaring interfaces (the embed's first, then the base's).
func structuralEmbedSplitMembers(bases []*types.Named, embeddedTypes []types.Type) map[string][2]types.Type {
	split := map[string][2]types.Type{}

	for _, base := range bases {
		baseIface := base.Underlying().(*types.Interface)

		for k := 0; k < baseIface.NumMethods(); k++ {
			name := baseIface.Method(k).Name()

			if _, found := split[name]; found {
				continue
			}

			baseDeclarer := interfaceMemberCSDeclarer(base, name)

			for _, embedType := range embeddedTypes {
				embedNamed, isNamed := types.Unalias(embedType).(*types.Named)

				if !isNamed {
					continue
				}

				if obj, _, _ := types.LookupFieldOrMethod(embedNamed.Underlying(), false, nil, name); obj == nil {
					continue
				}

				if embedDeclarer := interfaceMemberCSDeclarer(embedNamed, name); embedDeclarer != baseDeclarer {
					split[name] = [2]types.Type{embedDeclarer, baseDeclarer}
					break
				}
			}
		}
	}

	return split
}

// structuralInterfaceBaseSet selects the structural C# bases of a named Go interface: the exported, non-generic method-set
// interfaces of pkg's imports whose method sets are STRICT subsets of named's, that named implements and no declared
// embed already implements, pruned to the minimal covering set (a base another chosen base implements is dropped:
// fs.File satisfies io.Reader, io.Closer AND io.ReadCloser, and only ReadCloser is listed; equal-sized sets tie-break by
// index so mutual implementers cannot drop each other both ways). It is the one definition both the declaration and
// interfaceMemberCSDeclarer read, so the C# declaration a member resolves to is the one the emission wrote.
func structuralInterfaceBaseSet(named *types.Named, pkg *types.Package, embeddedTypes []types.Type) []*types.Named {
	iface, ok := named.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 || pkg == nil {
		return nil
	}

	var bases []*types.Named

	for _, imported := range pkg.Imports() {
		scope := imported.Scope()

		for _, name := range scope.Names() {
			typeName, ok := scope.Lookup(name).(*types.TypeName)

			if !ok || !typeName.Exported() || typeName.IsAlias() {
				continue
			}

			candidate, ok := typeName.Type().(*types.Named)

			if !ok || candidate.TypeParams().Len() > 0 {
				continue
			}

			candidateIface, ok := candidate.Underlying().(*types.Interface)

			if !ok || candidateIface.NumMethods() == 0 || candidateIface.NumMethods() >= iface.NumMethods() || !candidateIface.IsMethodSet() {
				continue
			}

			if !types.Implements(named, candidateIface) {
				continue
			}

			// A declared embed that implements the candidate already carries its members
			coveredByEmbed := false

			for _, embedType := range embeddedTypes {
				if types.Implements(embedType, candidateIface) {
					coveredByEmbed = true
					break
				}
			}

			if !coveredByEmbed {
				bases = append(bases, candidate)
			}
		}
	}

	var kept []*types.Named

	for i, candidate := range bases {
		candidateIface := candidate.Underlying().(*types.Interface)
		subsumed := false

		for j, other := range bases {
			if i == j {
				continue
			}

			otherIface := other.Underlying().(*types.Interface)

			if (otherIface.NumMethods() > candidateIface.NumMethods() ||
				(otherIface.NumMethods() == candidateIface.NumMethods() && j < i)) &&
				types.Implements(other, candidateIface) {
				subsumed = true
				break
			}
		}

		if !subsumed {
			kept = append(kept, candidate)
		}
	}

	return kept
}

// interfaceMemberCSDeclarer names the interface whose C# declaration holds member name as reached through named: an
// explicit Go method that exactly one structural base covers is inherited from that base and not re-declared, any other
// explicit method is declared in named, and a method an embed supplies resolves through the embed.
func interfaceMemberCSDeclarer(named *types.Named, name string) types.Type {
	iface, ok := named.Underlying().(*types.Interface)

	if !ok {
		return named
	}

	var embeddedTypes []types.Type

	for e := 0; e < iface.NumEmbeddeds(); e++ {
		if embedType := iface.EmbeddedType(e); types.IsInterface(embedType) {
			embeddedTypes = append(embeddedTypes, embedType)
		}
	}

	for k := 0; k < iface.NumExplicitMethods(); k++ {
		if iface.ExplicitMethod(k).Name() != name {
			continue
		}

		var cover []*types.Named
		bases := structuralInterfaceBaseSet(named, named.Obj().Pkg(), embeddedTypes)

		for _, base := range bases {
			if obj, _, _ := types.LookupFieldOrMethod(base.Underlying(), false, nil, name); obj != nil {
				cover = append(cover, base)
			}
		}

		// A member an embed also supplies through another declaration is re-declared (structuralEmbedSplitMembers)
		if _, isSplit := structuralEmbedSplitMembers(bases, embeddedTypes)[name]; len(cover) == 1 && !isSplit {
			return interfaceMemberCSDeclarer(cover[0], name)
		}

		return named
	}

	for _, embedType := range embeddedTypes {
		embedNamed, isNamed := types.Unalias(embedType).(*types.Named)

		if !isNamed {
			continue
		}

		if obj, _, _ := types.LookupFieldOrMethod(embedNamed.Underlying(), false, nil, name); obj != nil {
			return interfaceMemberCSDeclarer(embedNamed, name)
		}
	}

	return named
}

// embeddedInterfaceMethodNames returns the full method set of every method-set interface the
// declared interface embeds: the methods its emitted C# embed bases supply.
func (v *Visitor) embeddedInterfaceMethodNames(interfaceType *ast.InterfaceType) map[string]bool {
	names := map[string]bool{}
	ifaceType := v.getType(interfaceType, false)

	if ifaceType == nil {
		return names
	}

	iface, isInterface := ifaceType.Underlying().(*types.Interface)

	if !isInterface {
		return names
	}

	for i := 0; i < iface.NumEmbeddeds(); i++ {
		embedded, isInterface := iface.EmbeddedType(i).Underlying().(*types.Interface)

		if !isInterface || !embedded.IsMethodSet() {
			continue
		}

		for k := 0; k < embedded.NumMethods(); k++ {
			names[embedded.Method(k).Name()] = true
		}
	}

	return names
}

// writeMergedEmbeddedMethods redeclares, as `new` members of the interface being written, each method the interface
// reaches through two or more DISTINCT declaring interfaces and does not declare itself (see the call site). The
// spelling is the one go/types gives the merged method. The predicate is overlappingInterfaceMethodOwner's, so a
// call site is cast exactly where its receiver's interface redeclares: one declaring interface reached by two embed
// paths is no overlap, and neither is a method the interface declares itself. A constraint with types beside its methods
// (`interface{ *T; one; two }`) is asked for them through a type parameter, and is as ambiguous.
func (v *Visitor) writeMergedEmbeddedMethods(result *strings.Builder, interfaceType *ast.InterfaceType, indent string) {
	ifaceType := v.getType(interfaceType, false)

	if ifaceType == nil {
		return
	}

	iface, isInterface := ifaceType.Underlying().(*types.Interface)

	if !isInterface {
		return
	}

	// A declarer as Go spells it from this package (`fs.FileInfo`), for the line that names it in the body
	goSpelling := func(p *types.Package) string {
		if p == v.pkg {
			return ""
		}

		return p.Name()
	}

	for i := 0; i < iface.NumMethods(); i++ {
		method := iface.Method(i)
		declarers := interfaceMethodDeclarers(ifaceType, iface, method.Name())

		if len(declarers) < 2 {
			continue
		}

		// lib's seal and this package's are two methods of one name, and C# has one member of it (CS0111): this package's,
		// the only one it can call. The other package's stays the member of the interface that declares it.
		if method.Pkg() != v.pkg && hasMethodOfSameName(iface, method) {
			continue
		}

		if v.options.includeComments {
			names := make([]string, len(declarers))

			for j, declarer := range declarers {
				names[j] = types.TypeString(declarer, goSpelling)
			}

			result.WriteString(fmt.Sprintf("%s// %s is declared by %s and %s%s", indent, method.Name(), strings.Join(names[:len(names)-1], ", "), names[len(names)-1], v.newline))
		}

		signature := method.Signature()
		parameterSignature, _ := v.generateParametersSignature(signature, false)

		result.WriteString(fmt.Sprintf("%s%s%snew %s %s(%s);%s", indent, goNameAttr(method.Name(), getSanitizedFunctionName(method.Name())), returnSigDimsAttribute(signature), v.generateResultSignature(signature), getSanitizedFunctionName(method.Name()), parameterSignature, v.newline))
	}
}

// hasMethodOfSameName reports whether iface has another method of method's name: an unexported one of another package.
func hasMethodOfSameName(iface *types.Interface, method *types.Func) bool {
	for i := 0; i < iface.NumMethods(); i++ {
		if other := iface.Method(i); other.Name() == method.Name() && other.Id() != method.Id() {
			return true
		}
	}

	return false
}

// writeStructuralSplitMethods redeclares, as `new` members, each member of split the interface neither declares itself
// nor already redeclares through writeMergedEmbeddedMethods, in go/types' method order and from the method's own signature.
func (v *Visitor) writeStructuralSplitMethods(result *strings.Builder, interfaceType *ast.InterfaceType, split map[string][2]types.Type, indent string) {
	if len(split) == 0 {
		return
	}

	ifaceType := v.getType(interfaceType, false)

	if ifaceType == nil {
		return
	}

	iface, isInterface := ifaceType.Underlying().(*types.Interface)

	if !isInterface || !iface.IsMethodSet() {
		return
	}

	goSpelling := func(p *types.Package) string {
		if p == v.pkg {
			return ""
		}

		return p.Name()
	}

	for i := 0; i < iface.NumMethods(); i++ {
		method := iface.Method(i)
		declarers, isSplit := split[method.Name()]

		if !isSplit || len(interfaceMethodDeclarers(ifaceType, iface, method.Name())) != 1 {
			continue
		}

		explicit := false

		for k := 0; k < iface.NumExplicitMethods(); k++ {
			if iface.ExplicitMethod(k).Name() == method.Name() {
				explicit = true
				break
			}
		}

		if explicit {
			continue
		}

		if v.options.includeComments {
			result.WriteString(fmt.Sprintf("%s// %s is declared by %s and %s%s", indent, method.Name(), types.TypeString(declarers[0], goSpelling), types.TypeString(declarers[1], goSpelling), v.newline))
		}

		signature := method.Signature()
		parameterSignature, _ := v.generateParametersSignature(signature, false)

		result.WriteString(fmt.Sprintf("%s%snew %s %s(%s);%s", indent, goNameAttr(method.Name(), getSanitizedFunctionName(method.Name())), v.generateResultSignature(signature), getSanitizedFunctionName(method.Name()), parameterSignature, v.newline))
	}
}

func (v *Visitor) getSourceParameterSignatureLen(signature *types.Signature) int {
	parameters := signature.Params()

	if parameters == nil {
		return 0
	}

	result := 0

	for i := 0; i < parameters.Len(); i++ {
		param := parameters.At(i)

		if i > 0 {
			result += 2
		}

		result += len(v.getAliasQualifiedTypeName(param.Type(), false))

		if param.Name() != "" {
			result += 1 + len(param.Name())
		}
	}

	return result
}

func (v *Visitor) getSourceResultSignatureLen(signature *types.Signature) int {
	results := signature.Results()

	if results == nil {
		return 0
	}

	if results.Len() == 1 {
		return len(v.getAliasQualifiedTypeName(results.At(0).Type(), false))
	}

	result := 2

	for i := 0; i < results.Len(); i++ {
		if i > 0 {
			result += 2
		}

		result += len(v.getAliasQualifiedTypeName(results.At(i).Type(), false))
	}

	return result
}
