// visitStructType.go - Gbtc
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
	"strconv"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

const StructPrefixMarker = ">>MARKER:STRUCT_%s_PREFIX<<"

// promotedInterfaceForwarder is one pointer-receiver extension a DUAL-embed struct owes: a method the
// struct's *T method set obtains ONLY through an embedded-interface field (the pointer-only
// satisfaction arm below). Collected during the embed walk, emitted right after the struct's
// declaration closes.
type promotedInterfaceForwarder struct {
	structName    string
	structAccess  string // the struct's own access (structGoAccess)
	embedName     string
	method        *types.Func
	valueReceiver bool
	promotedFrom  string // a [GoPromotedFrom] attribute naming the method's interface, or ""
	deep          bool   // reached through an interface embedded below a struct embed (deepPromotedInterfaces)
	unwritten     bool   // a method of a struct embed that go2cs-gen does not forward (unwrittenPromotions)
}

func (v *Visitor) visitStructType(structType *ast.StructType, identType types.Type, name string, doc *ast.CommentGroup, lifted bool, target *strings.Builder) (structTypeName string) {
	// The struct's OWN type, captured before the embed loop shadows `identType` with each field's —
	// the promoted-pair guard below asks go/types whether the STRUCT implements the embedded
	// interface, and it must ask about the right side.
	declaredStructType := identType

	// Re-entrancy mark: a field's anonymous type can recurse into visitStructType, and each
	// invocation must emit exactly the forwarders its own embed walk collected.
	forwarderMark := len(v.promotedInterfaceForwarders)

	var preLiftIndentLevel int
	var structPrefix *strings.Builder
	var liftedIsPublicized bool
	var genericLift *genericStructLift
	registeredLift := "" // a fresh lift this call registered for reuse (recordLiftDeclaredPublic, after its access is known)

	// Intra-function type declarations are not allowed in C#
	if lifted {
		// The struct is declared outside the function, where the function's array-dims companions do not exist: a field
		// `a [2]V` that named one failed to build (CS0246 on Vᴀ). Its elements are the plain zero, as in any generic struct.
		companions := v.currentFuncArrayDimsNames
		v.currentFuncArrayDimsNames = nil

		defer func() { v.currentFuncArrayDimsNames = companions }()

		// A lift can arrive with an EMPTY name — an anonymous struct in a call-argument slot
		// whose parameter is unnamed (builtin `new(struct{ types.Type })`, go/internal/
		// gccgoimporter's reserved). An empty name would declare `partial struct  {` and
		// register "" for every reference to the type — a whole-package syntax cascade. Fall
		// back to the generic "type" the other anonymous-type call sites pass
		// (convStructType/convStarExpr).
		if name == "" {
			name = "type"
		}

		structSignatureType := v.getType(structType, false)

		// A field's unnamed struct over its generic declaration's type parameters is the lift of that shape, and a
		// struct of the same shape written elsewhere names it (genericStructLift.go).
		genericLift = genericStructLiftDeclaration(structType)

		if genericLift == nil {
			if existing := v.genericStructLiftName(structSignatureType); existing != "" {
				return existing
			}
		} else if existing := reusableGenericStructLift(genericLift, name); existing != "" {
			recordGenericStructLift(genericLift, existing)
			return v.genericStructLiftName(structSignatureType)
		}

		// A package-level lift of a struct a function above it is waiting on records the name it took,
		// whichever return below takes it, for that function's deferred marker to resolve to
		// (recordDeclaredAnonStructLift ignores every other struct expression).
		if !v.inFunction && structSignatureType != nil {
			defer func() {
				recordDeclaredAnonStructLift(structType, liftSignature(structSignatureType), structTypeName)
			}()
		}

		// Structurally IDENTICAL anonymous struct types are ONE Go type: repeated textual
		// occurrences of `struct{ A Struct }` inside a function must lift to a SINGLE C# type,
		// or reflect.Type identity splits per occurrence (encoding/binary's TestSizeStructCache
		// counts descriptor-cache entries — Go adds ONE for four occurrences). The SAME rule at
		// PACKAGE level: two package vars over one written anonymous struct are one Go type, and
		// splitting them makes their C# types un-unifiable where Go unifies freely —
		// internal/reflectlite's `append(assignableTests, implementsTests...)` could not type
		// (CS9244 + CS8130 ×2), because each var's slice element had lifted to its own nominal
		// struct. A NAMED declaration keeps per-declaration identity and never dedupes. The
		// key's scope discriminator is EXPLICIT ("" at package level) rather than
		// v.currentFuncName, which is never reset after a FuncDecl and would leak the previous
		// function's name onto a package var declared below it. Scopes stay separate (a
		// function-local lift never unifies with a package-level one) and the map is
		// per-visitor, so the residual narrows to the cross-FILE and cross-SCOPE splits.
		var anonLiftKey string

		// The anonymity test falls back to structSignatureType when there is no identType at
		// all. convStructType's no-ident branch — a TYPE ASSERTION's anonymous struct operand,
		// `v0.Interface().(struct{ X, Y int })` — passes identType == nil, so asking only
		// `identType.(*types.Struct)` answered "not anonymous" for the one shape that is
		// anonymous BY CONSTRUCTION (a nil identType means no *types.Object names this type).
		// Both dedupe channels were then skipped and a SECOND name was minted for a type the
		// registry already held: reflect's TestAddr lifted `TestAddr_p` for `var p struct{ X, Y
		// int }` and `TestAddr_type` for the assertion, which Go calls one type and C# would
		// not convert (CS0029). The pointer spelling of the same assertion was always fine —
		// convStarExpr sources a real *types.Struct — which is what localizes this to the one
		// path.
		isAnonStruct := false

		if identType != nil {
			_, isAnonStruct = identType.(*types.Struct)
		} else {
			_, isAnonStruct = structSignatureType.(*types.Struct)
		}

		if isAnonStruct && structSignatureType != nil && genericLift == nil {
			anonLiftKey = v.anonStructLiftKey(structSignatureType)

			if existing, ok := v.liftedAnonStructNames[anonLiftKey]; ok {
				// A lift out of a generic function is used by its CONSTRUCTED spelling, as the minting site
				// registers it (liftedUseName below): `entries_R0<K, V>`. The bare name here was CS0305 at every
				// later site writing the same shape (`new slice<entries_R0>`, `new entries_R0(k, v)`).
				existing = v.liftedUseReference(existing, structSignatureType)

				// Never key the map on a nil identType: liftedNameFor is pointer-keyed, so a
				// nil entry would answer for any later site whose getType returns nil.
				if identType != nil {
					v.liftedTypeMap[identType] = existing
				}

				v.liftedTypeMap[structSignatureType] = existing
				// What is inside this literal is not visited: it takes its names here.
				v.nameStructsInside(structSignatureType, false)

				return existing
			}
		}

		// The SAME rule one scope wider, and the residual that comment names: a function-local lift
		// of an anonymous struct the PACKAGE has already lifted is a lift of a type that already has
		// a C# name. encoding/xml's read_test.go declares `type Child struct { G struct{ I int } }`
		// — package-level, lifted `Child_G` and registered — and then writes the very same anonymous
		// type as a composite literal inside TestUnmarshalEmptyValues, which minted a SECOND type
		// `TestUnmarshalEmptyValues_type`. Go says those are one type and assigns one to the other;
		// C# saw two structs and refused (CS1503 ×6, the package's only remaining build error and
		// all 386 of its verdicts).
		//
		// The registry is the authority and needs no widening: it is package-scoped (so an
		// unexported field name can only mean this package's, keeping signature equality equivalent
		// to Go type identity) and its key is the full types.String() including field TAGS, which is
		// exactly what Go's own struct identity compares. Reuse is one-directional — a function-local
		// lift adopts a package-level name, never the reverse — so no package-level lift is ever
		// renamed by this and the shared registry keeps its single deterministic winner.
		//
		// The residual that remains is ORDERING, not scope: the package-level declaration must have
		// been visited already for its name to be registered, which is guaranteed within one file
		// (declaration order) and not across files. A cross-file instance still splits, exactly as
		// before.
		//
		// Guarded the same way visitInterfaceType's twin block is: C#'s rule is TYPE accessibility
		// >= MEMBER accessibility, so a reuse is only unsafe when the member this lift names
		// (liftNameNeedsPublicType — the segment after the lift name's last underscore, i.e. the
		// actual field/param Go declared) is EXPORTED. An unexported member never conflicts with
		// any reuse — internal is C#'s accessibility floor — even when the COMBINED lift name
		// reads public by first character alone (comparing combined names, this block's first
		// version, wrongly rejected safe reuses on that basis; see visitInterfaceType's twin
		// comment for the concrete hash_test.go/IfaceKey case that caught it). A FUNCTION-LOCAL
		// lift needs no check: localTypeAccess writes an EXPLICIT `internal` there, overriding
		// name inference, so reusing any name is safe. Falling through to a fresh mint when the
		// check fails is always safe — it only forgoes a dedup opportunity, never breaks one.
		//
		// A THIRD disjunct used to also allow reuse whenever generatedTypeScope(existing) read
		// "public": a guess from the candidate's NAME, which cannot see localTypeAccess's override (a
		// package-wide-registered function-local type is always internal), so reflect's
		// `TestTypeFieldOutOfRangePanic_i` reused by a public field was CS0052/50/51. It was removed
		// 2026-09-01. Its full account and census moved verbatim to visitInterfaceType's twin comment
		// on 2026-11-20, which keeps this file's later lines at the places the docs cite.
		//
		// RESTORED on the truthful fact: liftDeclaredPublic reads the access modifier each lift was
		// DECLARED with (recordLiftDeclaredPublic, once `access` is known below), so the override is
		// seen. File visits within a package are sequential (conversionDriver), so a lift from an
		// earlier file is recorded before this check runs. Without it an exported field repeating an
		// exported signature's anonymous struct minted a second, identical lift; AnonLiftOnePerType
		// guards the one-lift result.
		// This disjunct never admits a candidate with no record (declared internal, or not yet seen).
		if anonLiftKey != "" {
			existing := lookupDynamicTypeName(liftSignature(structSignatureType))
			admissible := existing != "" && (v.inFunction || !liftNameNeedsPublicType(name) || liftDeclaredPublic(existing) || noPublicMemberNames(structSignatureType) || v.noTestDeclarationNames(structSignatureType))

			// The literal of a package variable's value, `&struct{ N int }{1}`, has no name for that rule to read. A type
			// that an assertion names too (collectSharedAnonTypes) is public already where an exported declaration needs it.
			if existing != "" && name == "type" && isSharedAnonType(structSignatureType) {
				admissible = true
			}

			// The reference-model `-tests` sibling of the same-pass check above: a name
			// PRODUCTION already lifted and published via GoDynamicTypeLift for this exact
			// signature (see seedProductionDynamicTypeLifts and visitInterfaceType's twin of
			// this block, added for hash_test.go's IfaceKey/ifaceHash pair). Interfaces needed
			// it to compile at all; structs had no failing case yet, but the gap is the same
			// architectural hole, so closed identically rather than left latent.
			//
			// And it carries the same cross-ASSEMBLY question its interface twin does, for the same
			// reason: the candidate may live in another assembly and this arm emits no declaration
			// at all, so what decides the outcome is the candidate's accessibility THERE. Measured
			// on the interface side (2026-09-01, bisected to 5442b402e — `errors`' external suite
			// adopting production's internal `is_typeᴛ1`, `join_test.cs(49,48): error CS0122:
			// 'errors_package.is_typeᴛ1' is inaccessible due to its protection level`); the struct
			// arm reaches production's registry through the identical path and is gated identically
			// rather than left to produce the same defect under a shape nobody has hit yet. A
			// cross-assembly reuse is admissible only when the reused declaration is REACHABLE from
			// the assembly doing the reusing — see productionLiftReuseReachable; `v.inFunction` and
			// liftNameNeedsPublicType reason within ONE assembly, so they are conjoined with it
			// rather than allowed to escape it. Falling through to a fresh mint is always safe.
			if existing == "" {
				existing = lookupProductionDynamicTypeName(liftSignature(structSignatureType))
				admissible = productionLiftReuseReachable(existing, v.options) &&
					(v.inFunction || !liftNameNeedsPublicType(name) || v.productionLiftFitsLiteral(liftSignature(structSignatureType), structSignatureType))
			}

			// An IMPORTED package's public lift of an identical struct (importedStructLift): Go calls the
			// two one type, so this package declares none of its own. The name is public in its own
			// assembly, so no accessibility test of this package's applies.
			if !admissible {
				if st, ok := structSignatureType.(*types.Struct); ok {
					if imported := v.importedStructLift(st); imported != "" {
						existing, admissible = imported, true
					}
				}
			}

			// The ORDERING residual this block's comment names, closed for the declared-type shapes: the
			// package-level declaration that lifts this struct is in a file of this conversion and has
			// not been visited yet. Its lift is the one Go's single type takes, so this site writes the
			// deferred marker and declares nothing; the marker resolves to that lift after the
			// file-visit barrier, exactly as if the declaration had come first.
			// collectPendingPackageAnonStructLifts says which shapes, and why only those. A lift at a call
			// boundary keeps its own route: it publishes a name of its own, and its accessibility
			// follows the signature it serves.
			if !admissible && v.inFunction && !v.liftAtCallBoundary {
				if signature := liftSignature(structSignatureType); pendingPackageAnonStructLift(signature) {
					marker := dynamicTypeMarker(declaredAnonStructLiftKey(signature))

					if identType != nil {
						v.liftedTypeMap[identType] = marker
					}

					v.liftedTypeMap[structSignatureType] = marker
					v.liftedAnonStructNames[anonLiftKey] = marker
					// What is inside this literal is not visited: it takes its names here.
					v.nameStructsInside(structSignatureType, true)

					return marker
				}
			}

			if admissible {
				// The constructed spelling for a lift out of a generic function (see the reuse above).
				existing = v.liftedUseReference(existing, structSignatureType)

				if identType != nil {
					v.liftedTypeMap[identType] = existing
				}

				v.liftedTypeMap[structSignatureType] = existing
				v.liftedAnonStructNames[anonLiftKey] = existing
				// What is inside this literal is not visited: it takes its names here.
				v.nameStructsInside(structSignatureType, false)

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

		structTypeName = v.getUniqueLiftedTypeName(name)

		// A lift out of a GENERIC function registers the CONSTRUCTED spelling — every use site
		// resolves through liftedTypeMap and must name a bound type (`doBlockingWithCtx_result<T>`),
		// while the DECLARATION below keeps the bare identifier and carries the parameter list
		// separately. The two spellings are the same type; only the declaration may write the
		// parameters as a binding. See localTypeUsedTypeParams for the used-only scoping.
		//
		// A generic one registers its bare name: each use writes the arguments (localGenericOuterParams).
		liftedUseName := structTypeName

		if !declaresTypeParams(identType) {
			liftedUseName += liftedTypeParamList(v.localTypeUsedTypeParams(identType))
		}

		if genericLift != nil {
			recordGenericStructLift(genericLift, getSanitizedIdentifier(structTypeName))
			registeredLift = getSanitizedIdentifier(structTypeName)
			liftedUseName = v.genericStructLiftName(structSignatureType)
		}

		if identType != nil {
			v.liftedTypeMap[identType] = liftedUseName
		}

		v.liftedTypeMap[structSignatureType] = liftedUseName

		if anonLiftKey != "" {
			v.liftedAnonStructNames[anonLiftKey] = structTypeName
		}

		// Package-level lifted structs are shared across the package so other files
		// can resolve cross-file references to this anonymous type (an ordinary function-local
		// lift is file/function-scoped and stays out of the shared registry) — EXCEPT a lift at a
		// call boundary (see liftAtCallBoundary's doc comment): its type is externally significant
		// across function scopes the same way a package-level declaration's is, so it publishes
		// too, letting whichever side of a matching signature/call-argument pair is visited first
		// win the name and the second side simply reuse it via the wide lookup below. So does a shape the package asserts or
		// passes as a type argument (isSharedAnonType), but not from a function's own type declaration: `type local struct{ A int }`
		// is a type of its own, and an unnamed `struct{ A int }` in a later function must not take its name.
		_, declaredType := types.Unalias(identType).(*types.Named)

		if structSignatureType != nil && genericLift == nil && (!v.inFunction || v.liftAtCallBoundary || isSharedAnonType(structSignatureType) && !declaredType) {
			registerDynamicTypeName(liftSignature(structSignatureType), structTypeName)
			registeredLift = structTypeName
		}

		// A lifted anonymous struct referenced by a PUBLICIZED interface method (or an exported
		// method/func/delegate) signature must itself be emitted `public`, or it is less accessible
		// than the public member (CS0050/CS0051 — testing's `type corpusEntry = struct{…}` alias
		// lifts to `corpusEntryᴛ1`, referenced by the public `testDeps` fuzzing methods). The lift
		// has no *types.Object, so the publicize pre-pass records the anonymous type itself.
		liftedIsPublicized = sharedAnonTypeIsPublic(structSignatureType) || isPublicizedLiftedType(identType) || isPublicizedLiftedType(structSignatureType)
	} else {
		structTypeName = name
	}

	if target == nil {
		target = v.outputBuilder

		// Under `-comments` a struct visitValueSpec lifts ahead of its var opens a line only when the
		// current one is not already empty: after the line break the spec writes, or after its doc,
		// another made a run of blank lines before the struct, or separated the doc from it
		// (docs/PLAN-comment-and-spacing-parity.md, class L). A type declaration keeps its line break,
		// which is what separates it from the declaration before it.
		if !v.inFunction && !(v.options.includeComments && v.inValueSpec && v.currentLine() == "") {
			target.WriteString(v.newline)
		}
	}

	structTypeName = getSanitizedIdentifier(structTypeName)
	typeParams, constraints := v.getGenericDefinition(identType)
	// A LIFTED function-local type declares no type parameters of its own — they belong to the
	// enclosing function — so getGenericDefinition returns empty for it and the lift emitted a
	// struct whose fields name unbound parameters: net's `doBlockingWithCtx[T any]` declares
	// `type result struct { res T; err error }`, which became `partial struct
	// doBlockingWithCtx_result` with a `T` field and no `<T>` (CS0246 on the declaration and in
	// every go2cs-gen record over it — the second darwin census's remaining errors).
	//
	// Only the parameters the local type ACTUALLY REFERENCES are threaded (coordinator scoping
	// directive, 2026-08-23): a local type using none lifts exactly as before, which is every
	// existing lift site in the corpus — one that had needed a parameter could not have compiled —
	// so emission stays byte-identical wherever this bug does not bite. Constraints stay empty:
	// the enclosing function's own constraint clause governs the call, and a lifted struct binding
	// `<T>` needs no independent bound to be legal C#.
	if lifted && typeParams == "" {
		typeParams = liftedTypeParamList(v.localTypeUsedTypeParams(identType))

		if genericLift != nil {
			typeParams = liftedTypeParamList(capturedTypeParamNames(genericLift.params))
		}
	}

	if len(constraints) == 0 {
		constraints = " "
	} else {
		constraints = fmt.Sprintf("%s%s%s", constraints, v.newline, v.indent(v.indentLevel))
	}

	if !v.inFunction {
		structPrefix = &strings.Builder{}
	}

	structPrefixMarker := fmt.Sprintf(StructPrefixMarker, structTypeName)
	target.WriteString(structPrefixMarker)
	v.writeDocString(target, doc, structType.Pos())

	var dynamic string

	if lifted {
		dynamic = "dyn"
	}

	// A lifted function-local NAMED type carries its original Go name so the reflection
	// bridge's %T / Type.String() prints Go's `binary.Person`, never the function-prefixed
	// lifted identifier (encoding/binary's TestNoFixedSize asserts the exact error text). A
	// separate attribute, never a [GoType] definition token — the TypeGenerator matches the
	// definition slot by exact string (I2.R R-8). Anonymous lifts have no Go name to stamp.
	var localNameAttr string

	if lifted && v.inFunction {
		if named, ok := identType.(*types.Named); ok {
			localNameAttr = v.goLocalNameStamp(named)
		}
	} else if cgoEmittingPseudoPackage || !v.inFunction {
		// A C struct, declared under its C name in the pseudo-package, keeps its Go name the same way
		// (localNameAttrFor, cgoPseudoPackage.go), as does a package-level struct whose Go name starts with
		// Δ, in a [GoName] stamp.
		localNameAttr = v.localNameAttrFor(identType)
	}

	// Consume any pending publicized-type access modifier (an unexported type used as an
	// exported field). Only the top-level type declaration carries it; nested/anonymous lifts do
	// not, so read and clear before visiting fields (which may recurse into this function).
	access := v.pendingTypeAccess
	v.pendingTypeAccess = ""

	// A lifted anonymous type carries no pendingTypeAccess (only a top-level TypeSpec sets it), so a
	// lift reached through a public surface is publicized here instead (see liftedIsPublicized).
	if liftedIsPublicized && access == "" {
		access = "public "
	}

	// A FUNCTION-LOCAL lift that is neither publicized nor carrying a TypeSpec's modifier would be
	// emitted BARE, leaving go2cs-gen to scope it from the hoisted `<Func>_<name>` identifier — whose
	// leading case belongs to the enclosing function, not to a type Go ever made visible. Pin it
	// internal instead, so the local declarations of one function share one accessibility
	// (localTypeAccess).
	if access == "" {
		access = v.localTypeAccess()
	}

	if registeredLift != "" && genericLift == nil {
		access = publicMemberLiftAccess(v.getType(structType, false), registeredLift, access)
	} else if genericLift != nil {
		access = publicMemberGenericLiftAccess(genericLift, registeredLift, access)
	}

	recordLiftDeclaredPublic(registeredLift, access)

	// A struct carrying FIXED-SIZE ARRAY fields (directly, or through another such struct) is not
	// completely copied by a plain C# struct assignment — `array<T>` is a struct over a shared T[]
	// backing, so the copy's array writes reach back into the source. Name those fields for
	// go2cs-gen, which generates the struct's IGoValueClone `Clone()`; every Go by-value copy site
	// appends it (typeNeedsValueClone / arrayCloneOperations.go). A struct that needs nothing is
	// unstamped and unchanged.
	var valueCloneAttr string

	if cloneFields := structValueCloneFields(identType, structTypeName); len(cloneFields) > 0 {
		quotedFields := make([]string, len(cloneFields))

		for i, fieldName := range cloneFields {
			quotedFields[i] = fmt.Sprintf("%q", fieldName)
		}

		valueCloneAttr = fmt.Sprintf("[GoValueClone(%s)] ", strings.Join(quotedFields, ", "))
	}

	// A struct with a pointer field that C or a system call lays out carries the cgo marker (foreignLayoutMarker): go2cs-gen
	// gives those fields GET/SET properties over the C word. Movable like the clone stamp, so it joins it below.
	valueCloneAttr += foreignLayoutMarker(declaredStructType)

	// Both stamps are MOVABLE: their consumers read them off the TYPE (go2cs-gen resolves the
	// symbol's declarations, golib's reflection bridge reads the runtime Type), and C# unions the
	// attributes of every partial declaration — so they belong on the package_info.cs accessibility
	// record, out of the reader's way, and the `[GoType]` declaration keeps only what identifies it.
	// The record is written after the fields, since the fields add member records to it
	// (memberRecords); where no record is written they stay inline (recordTypeAccessibility).
	recordAbsorbs := v.typeAccessibilityAbsorbs(structTypeName)
	inlineAttrs := localNameAttr + valueCloneAttr

	if recordAbsorbs {
		inlineAttrs = ""
	}

	// The member records the fields add to the type's accessibility record: facts about a field the
	// converter alone knows and converted code does not show (docs/PLAN-marker-comment-parity.md,
	// section 11), each naming its field by the field's CLR name.
	var memberRecords strings.Builder

	// A struct carrying a ZERO-SIZE Go field is LARGER in C# than in Go unless it is laid out
	// explicitly at Go's own offsets — see zeroSizeFieldLayout.go for why that matters (Reinterpret's
	// size guard) and for the two limits that bound it (unmanaged only; zero-size fields readonly).
	// A struct that needs nothing, or cannot take it, is unstamped and emitted exactly as before.
	zeroSizeLayout, hasZeroSizeLayout := v.structZeroSizeLayout(v.underlyingStruct(identType), identType)
	var structLayoutAttr string

	if hasZeroSizeLayout {
		structLayoutAttr = zeroSizeLayout.structLayoutAttribute()
		v.addRequiredUsing("System.Runtime.InteropServices")
	}

	goTypeAttr, goTypeComment := goTypeMarker(dynamic)
	v.writeString(target, "%s%s%s%spartial struct %s%s%s%s{", goTypeAttr, inlineAttrs, structLayoutAttr, access, structTypeName, typeParams, goTypeComment, constraints)
	v.writePendingTypeComment(target, declaredStructType)
	target.WriteString(v.newline)
	v.indentLevel++

	var prevNameDiscardedCount int

	// The FLAT go/types field index, which is what indexes the layout's offsets — the AST walks
	// GROUPS (`a, b int` is one group, two fields), so the two orders only agree if this advances
	// once per NAME rather than once per group.
	var layoutFieldIndex int

	for _, field := range structType.Fields.List {
		v.writeDocString(target, field.Doc, field.Pos())

		// The field's Go struct tag rides in a comment at the end of each line that declares the field
		// (structTagComment), ahead of any comment carried from the Go source, whose padding then counts
		// from the tag as Go's does. An empty tag is Go's untagged field and writes nothing.
		var tagComment string

		if field.Tag != nil {
			if tag, err := strconv.Unquote(field.Tag.Value); err == nil && tag != "" {
				tagComment = " " + structTagComment(tag)
			}
		}

		goCommentPos := func(afterType token.Pos) token.Pos {
			if tagComment != "" {
				return field.Tag.End()
			}

			return afterType
		}

		// The array dims this field's type reaches through a hop no zero instance can measure — a
		// POINTER's pointee, a MAP's key or element (see fieldDimsCargo.go). The element dims ride a
		// comment directly before the field's type on every line that declares it; a map key's ride a
		// comment directly before the map's key type argument, written into the type below
		// (withMapKeyDims).
		keyDimsComment, fieldDimsComment := emitFieldDims(v.getType(field.Type, false))

		// The DESCRIPTOR CARRIER for a field whose Go type is a defined-over-interface type the
		// emission erased to a `using` alias: the field's C# type is `object` (or the target
		// interface), which carries no Go name, so reflect.Type.Field(i).Type.Name() answered ""
		// where Go answers the declared name. Same rule and same reason as the dims cargo directly
		// above — the datum cannot live in the managed type, so it travels as a stamp. Only the
		// field's OWN type is stamped here; what Elem()/Key() hand down needs the carrier on the
		// DESCRIPTOR rather than at the access, which is a descriptor-shape change sequenced after
		// this one.
		//
		// The carrier rides the type's accessibility record as [GoMemberRecord(field, Descriptor,
		// typeof(carrier))], out of the converted code: the field is already spelled with the Go type's
		// name, and only the converter knows the carrier that name stands for. An embedded field's record
		// is added where its member name is settled (embedCarrier). Where no record is written (a
		// hand-owned file, the -tests bridge unit), or a blank field's renamed member cannot be named, the
		// field keeps the [GoDescriptorType] attribute a hand-written field uses.
		var embedCarrier string

		if carrier := v.fieldCarrier(v.getType(field.Type, false)); carrier != "" {
			switch {
			case recordAbsorbs && len(field.Names) == 0:
				embedCarrier = carrier
			case recordAbsorbs && !hasBlankFieldName(field.Names):
				for _, ident := range field.Names {
					fieldName := getCoreSanitizedIdentifier(ident.Name)

					if structFieldDeclCollides(ident.Name, declaredStructType, structTypeName) {
						fieldName = typeCollidingFieldName(fieldName)
					}

					memberRecords.WriteString(descriptorMemberRecord(fieldName, carrier))
				}
			default:
				v.writeString(target, "[GoDescriptorType(Self = typeof(%s))]", carrier)
				target.WriteString(v.newline)
			}
		}

		var indentOffset int

		if v.inFunction {
			indentOffset = 1
		} else {
			indentOffset = -1
		}

		// Lift the anonymous struct/interface the FIELD's declared type reaches, at ANY depth of its
		// composition — `struct{…}`, `*struct{…}` and `[N]struct{…}`, and equally the composed
		// `[N]*struct{…}`, `[]*struct{…}`, `map[K]struct{…}` and `chan struct{…}` — so the field
		// declaration resolves to a named type (`array<Composed_Ptrs>`) instead of the raw,
		// un-compilable Go `struct{…}` text. This arm used to peel the field type BY HAND, one
		// container level per kind, which is the same one-level shallowness that produced net's
		// CS1031 cascade at the declaration sites; it now shares those sites' recursive descent
		// (extractStructType / extractInterfaceType, both of which already exclude the empty
		// struct/interface — an empty `interface{}` field must map to `any`, never to a marker
		// interface nothing implements). getAliasQualifiedTypeName resolves each composed element through
		// liftedTypeMap. Struct is probed first, matching the previous arm order.
		//
		// A field type carrying an anonymous literal always NAMES the field (an embedded field is a
		// type name by the Go spec, never a literal), so the name guard only skips cases that cannot
		// arise — it is what lets the lift name stay `<struct>_<field>` for every shape.
		if len(field.Names) > 0 {
			if subStructType, subStructIdentType := v.extractStructType(field.Type); subStructType != nil && !v.liftedTypeExists(subStructType) {
				v.indentLevel += indentOffset
				v.visitStructType(subStructType, subStructIdentType, fmt.Sprintf("%s_%s", structTypeName, field.Names[0].Name), field.Comment, true, structPrefix)
				v.indentLevel -= indentOffset

				if structPrefix != nil {
					structPrefix.WriteString(v.newline)
				}

				// Sub-struct tracking (addImplicitSubStructConversions) describes the field's OWN
				// declared type, so it records the two DIRECT shapes it has always recorded: the
				// field IS the anonymous struct, or a pointer straight to it. A struct reached
				// through a slice/array/map/chan element is not the field's type and is not tracked.
				var trackedType types.Type

				if _, isDirect := field.Type.(*ast.StructType); isDirect {
					trackedType = subStructIdentType
				} else if ptrType, isPointer := field.Type.(*ast.StarExpr); isPointer && ptrType.X == ast.Expr(subStructType) {
					trackedType = v.getExprType(ptrType)
				}

				if trackedType != nil {
					v.subStructTypes[identType] = append(v.subStructTypes[identType], trackedType)
				}
			} else if interfaceType, interfaceIdentType := v.extractInterfaceType(field.Type); interfaceType != nil && !v.liftedTypeExists(interfaceType) {
				v.indentLevel += indentOffset
				liftedName := v.visitInterfaceType(interfaceType, interfaceIdentType, fmt.Sprintf("%s_%s", structTypeName, field.Names[0].Name), field.Comment, true, structPrefix)

				// A lift that closes over this generic struct's type parameters: each concrete
				// instantiation's shape takes the closed generic as a base (dynamicInterfaceBase.go).
				if len(liftCapturedTypeParams(interfaceIdentType)) > 0 {
					v.writeLiftedInterfaceBaseMarkers(structPrefix, identType, field.Names[0].Name, liftedName)
				}

				v.indentLevel -= indentOffset

				if structPrefix != nil {
					structPrefix.WriteString(v.newline)
				}
			}

			// A struct inside a FUNC type of the field's type, `f func(struct{…})` (see liftFuncTypeAnonStructs).
			v.indentLevel += indentOffset
			liftedUnderFunc := v.liftFuncTypeAnonStructs(field.Type, fmt.Sprintf("%s_%s", structTypeName, field.Names[0].Name), structPrefix)
			v.indentLevel -= indentOffset

			if liftedUnderFunc && structPrefix != nil {
				structPrefix.WriteString(v.newline)
			}
		}

		// The other literals of a type that names several, `m map[struct{ K T }]struct{ V T }`, and those of an embedded
		// one, `Box[struct{ V T }]`, where they are over the struct's own type parameters: only its declaration can name
		// those. liftUnplacedAnonTypes declares the rest.
		for _, literal := range composedAnonTypes(field.Type) {
			literalType := v.getType(literal, false)

			if v.liftedTypeExists(literal) || !mentionsTypeParam(literalType, map[types.Type]bool{}) || assertedUnnamed(literalType) {
				continue
			}

			liftName := fmt.Sprintf("%s_%s", structTypeName, declaredFieldName(field))
			prefixLen := 0

			if structPrefix != nil {
				prefixLen = structPrefix.Len()
			}

			v.indentLevel += indentOffset

			switch literal := literal.(type) {
			case *ast.StructType:
				v.visitStructType(literal, literalType, liftName, field.Comment, true, structPrefix)
			case *ast.InterfaceType:
				v.visitInterfaceType(literal, literalType, liftName, field.Comment, true, structPrefix)
			}

			v.indentLevel -= indentOffset

			// One that takes an earlier declaration's lift (reusableGenericStructLift) writes nothing.
			if structPrefix != nil && structPrefix.Len() > prefixLen {
				structPrefix.WriteString(v.newline)
			}
		}

		fieldType := v.getType(field.Type, false)
		goTypeName := v.getAliasQualifiedTypeName(fieldType, false)
		goFullTypeName := v.getFullyQualifiedTypeName(fieldType, false)
		csFullTypeName := convertToCSTypeName(goFullTypeName)

		// The fully-qualified form for emission INTO this source file's body. csFullTypeName is a
		// RELATIVE dotted name (`io.fs_package.FS`); when its leading segment is also imported as a
		// package alias in this file (`using io = io_package;`) C# binds it to that TYPE alias, so the
		// name resolves to the nonexistent nested type `io_package.fs_package.FS` (CS0426). Root-qualify
		// (`go.io.fs_package.FS`) so the leading segment resolves as the child NAMESPACE it names. The
		// unqualified csFullTypeName is kept below as the promotedInterfaceImplementations map KEY, which
		// feeds generator-consumed strings that live in alias-less files (where the relative form
		// resolves and the key must stay stable).
		csEmitTypeName := v.qualifyEmbeddedType(csFullTypeName, fieldType)

		// A POINTER embed's name is `ж<io.fs_package.PathError>`, whose leading segment reads `ж<io`, so neither capture
		// guard above fires and the element stays relative: `io` then binds to `using io = io_package;` (CS0426,
		// x/crypto/ssh's `*dsa.PrivateKey` under `using crypto = crypto_package;`) or to an enclosing namespace
		// segment (CS0234/CS0426, x/crypto/sha3's `*sha3.SHAKE` inside `go.golang.org.x.crypto`). Qualify the ELEMENT,
		// so the pointer embed is rooted exactly as its value-embed twin is.
		if element, ok := strings.CutPrefix(csFullTypeName, PointerPrefix+"<"); ok && strings.HasSuffix(element, ">") {
			elementType := fieldType

			if pointer, isPointer := types.Unalias(fieldType).(*types.Pointer); isPointer {
				elementType = pointer.Elem()
			}

			csEmitTypeName = PointerPrefix + "<" + v.qualifyEmbeddedType(strings.TrimSuffix(element, ">"), elementType) + ">"
		}

		// For the actual NAMED-field declaration, prefer the readable file-local package alias
		// (`atomic.Int32` over `sync.atomic_package.Int32`) when this file imports the type's
		// package — keeping the emitted field visually close to the Go source. The fully-qualified
		// csFullTypeName is retained for promotion/interface registration below, which feeds
		// generator-consumed strings that live in alias-less files. (Embedded fields keep the full
		// form for their promoted accessors; only the named-field branch uses the display name.)
		goDisplayTypeName := v.getScopeCheckedTypeName(fieldType)
		csDisplayTypeName := convertToCSTypeName(goDisplayTypeName)

		// A func-typed field whose signature names a type from a MULTI-SEGMENT import path
		// (`Values func([]reflect.Value, *rand.Rand)`, where `rand` is `math/rand`) must be
		// rendered structurally as an Action/Func delegate via getCSharpTypeName. The string-based
		// getAliasQualifiedTypeName/convertToCSTypeName path stringifies the signature as
		// `func([]reflect.Value, *math/rand.Rand)` and then feeds the slash-bearing import path to
		// convertImportPathToNamespace, which splits on '/' and emits the dotted `math.rand.Rand` —
		// but `math` aliases to `math_package`, so `math.rand` resolves to the non-existent
		// `math_package.rand` (CS0426). getCSharpTypeName recurses through the signature per element,
		// qualifying each named type by its package NAME (`rand.Rand`), the alias the file imports.
		//
		// A VARIADIC func-typed field reroutes too: the string path cannot render a variadic
		// signature at all — getAliasQualifiedTypeName's '..' strip reduces the ellipsis of
		// `JoinPath func(elem ...string) string` (go/build's Context) to `.string`, emitting the
		// unparseable `Func<.@string, @string>` (CS1031 + CS1003 ×2), and even unstripped it has
		// no variadic lowering. Structurally the field renders the golib variadic delegate family
		// (`Funcꓸꓸꓸ<@string, @string>` — see iifeDelegateType), which loose-arg, empty and spread
		// calls through the field all bind.
		//
		// Every other signature keeps the display path: a func field with no cross-package import —
		// `func(string) (importPath string, ok bool)` — preserves its named tuple elements
		// (structural rendering drops them). Compiling correctness for the broken cases is worth
		// the lost tuple names in the rare rerouted field.
		if sig, isSignature := fieldType.(*types.Signature); isSignature && (sig.Variadic() || strings.Contains(goDisplayTypeName, "/")) {
			csDisplayTypeName = v.getCSharpTypeName(fieldType)
		}

		displayLenDeviation := token.Pos(len(csDisplayTypeName) - len(goDisplayTypeName))
		typeLenDeviation := token.Pos(len(csFullTypeName) - len(goFullTypeName))

		// The map KEY dims go inside the type, after the deviations above are taken, so a Go comment
		// carried after the field is placed as it was before, as the element dims comment leaves it. A
		// type that spells no map (an alias's name) keeps the [GoMapKeyDims] attribute line, which
		// covers the whole group since every name in it shares field.Type.
		if keyDimsComment != "" {
			if keyed, ok := withMapKeyDims(csDisplayTypeName, keyDimsComment); ok {
				csDisplayTypeName = keyed
			} else {
				_, keyDims := fieldCargoDims(fieldType)
				v.writeString(target, "[GoMapKeyDims(%s)]", renderDimsList(keyDims))
				target.WriteString(v.newline)
			}
		}

		// The Go ZERO of a field whose managed default is not already it: a fixed-size array's
		// length and a directional channel's direction are both parts of the Go TYPE that the
		// emitted C# type cannot hold, so both are carried as an initializer the generated
		// parameterless constructor runs. At most one applies to any field.
		var fieldInitializer string

		// Unparen: `x ([32]int32)` declares the same fixed-size array field as `x [32]int32`
		// (Go's grammar admits the parentheses; reflectlite's typeTests writes every entry that
		// way), and missing the wrapper silently dropped the `= new(N)` initializer — the zero
		// instance then carried a backing-less array and every dims read answered [0]N.
		if arrayType, ok := ast.Unparen(field.Type).(*ast.ArrayType); ok {
			if arrayType.Len != nil {
				lengthExpr := v.convExpr(arrayType.Len, nil)

				// A LIFTED struct (an anonymous type pulled out of its enclosing function to a
				// top-level declaration) can no longer see that function's own locals, so an array
				// length spelled as a bare identifier reference (`const n = ...; y [n]byte`) is not
				// just unresolvable -- it can silently rebind to an unrelated same-named C# member
				// elsewhere in the shared partial-class package (runtime's gc_test.go `const n`
				// inside TestHugeGCInfo bound to malloc_test.go's unrelated package-level `var n =
				// flag.Int(...)`, CS1503 on the type mismatch; a same-typed collision would have
				// compiled and silently used the WRONG value). Go's own grammar guarantees an array
				// length is always a compile-time constant, so folding it to a literal is never
				// wrong for a NON-lifted field either -- narrowed to lifted alone as the surgical
				// fix for the shape that actually breaks, leaving the general expression path
				// unchanged everywhere else.
				if lifted {
					if tv, ok := v.info.Types[arrayType.Len]; ok && tv.Value != nil {
						if folded, ok := constArrayLength(tv.Value); ok {
							lengthExpr = folded
						}
					}
				}

				fieldInitializer = fmt.Sprintf(" = new(%s)", v.pastFieldNil(declaredStructType, v.arrayZeroValueArgs(lengthExpr, fieldType)))
			}
		} else if _, isAlias := fieldType.(*types.Alias); isAlias {
			// The same field spelled through an ALIAS of an unnamed array (`FP TBF_key` with `type TBF_key =
			// [18]TBF_word`, libc's crypt_blowfish) is an array field all the same, and its Go zero carries the length
			// too. Without the initializer it kept default(array<T>), length 0: Go's c.FP[0] read an empty array, and
			// golib measured the field's dims as [0] (B2's probe: a decoded TBF_ctx with an empty FP). The length is
			// the alias's constant. A DEFINED array type is a go2cs-gen wrapper holding its own length: not this.
			if array, ok := types.Unalias(fieldType).(*types.Array); ok {
				fieldInitializer = fmt.Sprintf(" = new(%s)", v.pastFieldNil(declaredStructType, v.arrayZeroValueArgs(fmt.Sprintf("%d", array.Len()), fieldType)))
			}
		}

		// A DIRECTIONAL channel FIELD carries its direction the same way an array field carries its
		// length — as an initializer the generated parameterless constructor runs, which is where
		// GoReflect.FieldChanDir reads it back off a cached zero instance. This is the position
		// reflectlite's `struct{ x chan<- string }` row reads through Field(0).Type(): there is no
		// channel VALUE to measure and no attribute to consult, only the zero the field declares.
		if startValue := v.fieldStartValue(fieldType, lifted); startValue != "" {
			fieldInitializer = " = " + startValue
		}

		// An array field of a struct admitted to inline arrays (the layout arc's inline mode, zeroSizeFieldLayout.go):
		// a nonzero [N]T is the go.arrays member array<N><T>, held in the struct, so it takes no initializer; a [0]T is a
		// readonly primitive of T's alignment, an alignment carrier that names the array<T> it stands for.
		var carrierAttr string

		if hasZeroSizeLayout && zeroSizeLayout.inline {
			if array, ok := fieldType.Underlying().(*types.Array); ok {
				fieldInitializer = ""
				v.addRequiredUsing(globalQualifyRooted("go.golib"))

				if array.Len() == 0 {
					// The attribute names the Go field's type. For a [0][N]T, the element [N]T is named as the go.arrays
					// member arrayN<T>, the same type a nonzero [N]T field of this struct takes, because golib reads the
					// element's length from the member: array<array<T>> dropped N, so golib could not place the struct
					// (W15, COORD 2026-11-15: libc's in6 statics and sqlite's TBitvec, on every CREATE TABLE).
					//
					// Only an UNNAMED element is renamed (an alias is looked through): a named element (type V [4]T, a
					// field [0]V) keeps array<V>, so reflection still names it [0]V as Go does (P3's review of W15). A
					// second zero ([0][0]T, [0][0][N]T) keeps the old spelling too: its reflected dims stop at the
					// second zero, which holds no bytes, so the layout is unchanged.
					goType := csDisplayTypeName

					if inner, ok := types.Unalias(array.Elem()).(*types.Array); ok && inner.Len() > 0 {
						goType = fmt.Sprintf("array<%s>", v.inlineArrayTypeName(inner))
						v.addRequiredUsing(globalQualifyRooted("go.arrays"))
					}

					carrierAttr = fmt.Sprintf("[GoAlignmentCarrier(typeof(%s))] ", goType)
					csDisplayTypeName = v.alignmentCarrierType(array.Elem())
				} else {
					csDisplayTypeName = v.inlineArrayTypeName(array)
					carrierAttr = v.inlineArrayNameAttribute(fieldType)
					v.addRequiredUsing(globalQualifyRooted("go.arrays"))
				}

				displayLenDeviation = token.Pos(len(csDisplayTypeName) - len(goDisplayTypeName))
			}
		}

		if field.Names == nil {
			// An embed is a field the converter declares (owner ruling (A)), so under the zero-size layout arc's
			// explicit layout it carries its Go offset like any other field, and a ZERO-SIZE embed is readonly for
			// the same reason a zero-size named field is. One go/types field, so the flat index advances once,
			// before any path below that skips the embed.
			var embedOffsetAttr, embedReadOnly string

			if hasZeroSizeLayout {
				embedOffsetAttr = zeroSizeLayout.fieldOffsetAttribute(layoutFieldIndex)

				if zeroSizeLayout.fieldIsZeroSize(layoutFieldIndex) {
					embedReadOnly = "readonly "
				}
			}

			layoutFieldIndex++

			// Check for promoted fields
			var ident *ast.Ident
			var ok bool

			var isIdentFieldType bool
			var selectorType bool

			// A GENERIC embed (`node[K, V]` — internal/concurrent's entry) arrives as an
			// IndexExpr/IndexListExpr over the base type expression; unwrap it (in both the
			// plain and pointer forms below) so the embed emits — it was silently DROPPED
			// (the struct lost the field entirely, every promoted access CS0117).
			unwrapGeneric := func(expr ast.Expr) ast.Expr {
				switch index := expr.(type) {
				case *ast.IndexExpr:
					return index.X
				case *ast.IndexListExpr:
					return index.X
				}

				return expr
			}

			if ident, ok = unwrapGeneric(field.Type).(*ast.Ident); ok {
				isIdentFieldType = true
			} else if ptrType, ok := field.Type.(*ast.StarExpr); ok {
				if ident, ok = unwrapGeneric(ptrType.X).(*ast.Ident); ok {
					isIdentFieldType = true
				}
			}

			if !isIdentFieldType {
				if selectorExpr, ok := unwrapGeneric(field.Type).(*ast.SelectorExpr); ok {
					if ident, ok = selectorExpr.X.(*ast.Ident); ok {
						isIdentFieldType = true
						selectorType = true
					}
				} else if ptrType, ok := field.Type.(*ast.StarExpr); ok {
					if selectorExpr, ok := unwrapGeneric(ptrType.X).(*ast.SelectorExpr); ok {
						if ident, ok = selectorExpr.X.(*ast.Ident); ok {
							isIdentFieldType = true
							selectorType = true
						}
					}
				}
			}

			if !isIdentFieldType {
				continue
			}

			// A generic embed's MEMBER NAME is the base type name (Go promotes entry[K,V]'s
			// embedded node[K,V] through the selector `.node`), so strip the type arguments —
			// and do it BEFORE the selector dot-strip: the arguments may contain qualified
			// types whose dots otherwise win the LastIndex (uniqueMap's
			// `*concurrent.HashTrieMap[T, weak.Pointer[T]]` named its member `Pointer`).
			if bracketIndex := strings.Index(goTypeName, "["); bracketIndex != -1 {
				goTypeName = goTypeName[:bracketIndex]
			}

			// An embedded field's NAME is the UNQUALIFIED type name (Go spec), so strip any package
			// qualifier. A selector embed (`io.Writer`) carries it explicitly; a DOT-IMPORTED ident
			// embed does too once resolved — io_test's `import . "io"` + embedded `ReaderFrom` reaches
			// here as a bare *ast.Ident whose getAliasQualifiedTypeName still renders the (collision-renamed)
			// package qualifier `Δio.ReaderFrom`. Gating the strip on selectorType left that qualifier
			// in the field name (`Δio.ReaderFrom`), whose dot is a C# syntax error (CS1003/CS1026).
			// Strip whenever a qualifier survives, covering both forms; a same-package embed has no
			// dot, so this is a no-op there (byte-identical).
			if dotIndex := strings.LastIndex(goTypeName, "."); dotIndex != -1 {
				// Get the unqualified name of the embedded type
				goTypeName = goTypeName[dotIndex+1:]
			}

			// Lookup identity to determine if it's an interface — for a SELECTOR embed
			// (io.Writer) resolve the SEL, not the package ident: a cross-package
			// INTERFACE embed otherwise took the promoted-STRUCT property form, and the
			// generator tried to construct the interface (archive/tar's lifted
			// `struct{ io.Writer }`, CS0144 ×8 + CS1929 ×4).
			identObj := v.info.ObjectOf(ident)

			if selectorType {
				if selectorExpr, ok := unwrapGeneric(field.Type).(*ast.SelectorExpr); ok {
					identObj = v.info.ObjectOf(selectorExpr.Sel)
				} else if ptrType, ok := field.Type.(*ast.StarExpr); ok {
					if selectorExpr, ok := unwrapGeneric(ptrType.X).(*ast.SelectorExpr); ok {
						identObj = v.info.ObjectOf(selectorExpr.Sel)
					}
				}
			}

			if identObj == nil {
				continue // Could not find the object of ident
			}

			identType := identObj.Type().Underlying()

			// An EMBEDDED field is NAMED BY GO, not by the C# rendering of its type. The two coincide
			// for every ordinary embed — which is why the rendered name served for so long — but they
			// part company the moment the converter RENAMES the type: a function-local `type myInt int`
			// is hoisted to package scope as `TestAnonymousFields_myIntᴛ1`, and naming the member after
			// that left the declaration (and go2cs-gen's constructor and promotion, both read off it)
			// spelling one thing while every use site spelled the Go field name — `s.myInt` (CS1061) and
			// `new S3(embed1: …)` (CS1739) in encoding/json's suite. The Go object's OWN name is the
			// field name by definition (Go spec: an embedded field's name is the unqualified type name),
			// so it is authoritative where the rendered string is derived — and it settles the field's
			// EXPORTEDNESS too, which the hoisted name silently flipped (`embed1` is unexported; the
			// `TestUnmarshalEmbeddedUnexported_` prefix made the member public, the opposite of what the
			// test asserts about it). The bracket/dot stripping above is what this supersedes: a
			// generic embed's object is already the base type, and a qualified one is already
			// unqualified, so the stripping is left in place only for the unclaimed PkgName arm.
			switch identObj.(type) {
			case *types.Var, *types.TypeName:
				// A same-package embed resolves to the FIELD itself (*types.Var, whose name IS
				// the Go field name); a SELECTOR embed was re-resolved above to the embedded
				// type's own TypeName, which the spec makes the field name too. A *types.PkgName
				// — an unresolved selector — is deliberately not claimed: it would name the
				// member after the package.
				if name := identObj.Name(); name != "" {
					goTypeName = name
				}
			}

			// The embed's field takes Go's access for its Go name when an object named it (an embedded Δ-led
			// type is exported), and the emitted spelling's otherwise (getGoAccess, getAccess).
			embedAccess := getAccess(goTypeName)

			if _, ok := identObj.(*types.PkgName); !ok {
				embedAccess = getGoAccess(goTypeName)
			}

			// An EMBEDDED field's member name is the unqualified type name (Go spec), so it can
			// equal the ENCLOSING struct's own name — io_test.go's `type Buffer struct{
			// bytes.Buffer }` derives the member `Buffer` inside struct `Buffer`, which C# forbids
			// (CS0542). Apply the same disambiguation marker the NAMED-field path below uses: the
			// ACCESS sites already emit the renamed form (structFieldBoxName / convIdent run
			// typeCollidingFieldName for any field whose name equals its enclosing type, embedded
			// or not — `rb.of(Buffer.ᏑΔBuffer)`), so only this declaration was out of step.
			// Both sides compare RAW, mirroring the named-field compare.
			embedName := getCoreSanitizedIdentifier(goTypeName)

			if structFieldDeclCollides(goTypeName, declaredStructType, structTypeName) {
				embedName = typeCollidingFieldName(embedName)
			}

			if embedCarrier != "" {
				memberRecords.WriteString(descriptorMemberRecord(embedName, embedCarrier))
			}

			if ifaceType, ok := identType.(*types.Interface); ok {
				// Record the promoted pair ONLY when Go itself says the struct implements the
				// embedded interface — the samePackageImplements doctrine ("record what Go already
				// says is true") applied at the embed. An embedded interface CONTRIBUTES its
				// methods, but Go's promotion rule REMOVES a method with more than one equal-depth
				// provider, and a Go program can lean on that removal deliberately: io_test.go's
				// `Buffer` embeds `bytes.Buffer` AND the `ReaderFrom`/`WriterTo` interfaces
				// precisely so ReadFrom/WriteTo drop out of the method set and `io.Copy` cannot
				// take its fast paths — the interface fields stay nil by design. The unconditional
				// record re-asserted the pair anyway; go2cs-gen then faithfully amplified it into
				// a conformance member and a method-set twin, and the method Go had DELETED came
				// back at runtime, forwarding to the nil field (JOB-010 Shape C: eight io tests
				// nil-panicking inside a shell that should not exist).
				//
				// The VALUE form is what the record claims (the generated `partial struct T :
				// iface` makes the value satisfy in C#), so the value method set is what is
				// checked; a pair only *T satisfies is samePackageImplements' business, whose
				// pointer-form records carry their own realizability gates. A declared GENERIC struct is
				// asked through its self-instantiation (selfInstantiatedType below): typeContainsTypeParams
				// reads type ARGUMENTS only, so it is false for a declaration and the generic struct is
				// tested by types.Implements like any other.
				//
				// An EMPTY interface (a named `interface{}`, or `any`) records nothing in either form:
				// every type implements it, its C# side is `object`, and there is nothing to adapt — the
				// conversion paths refuse it for the same reason (interfaceConversion.go's
				// `!iface.Empty()`). Recorded, it reached ImplementGenerator as `GoImplement<S, object>`
				// (go-cmp's cmpopts). The embedded field itself is emitted as before.
				// go/types answers Implements over an UNINSTANTIATED generic definition by accident at best: a
				// pointer-receiver method's receiver type parameters are not the declaration's, so `*gx` read
				// false against `src[T]` where *gx[T] declares next() and promotes reset(). Instantiated at its
				// OWN type parameters, the type asks the question Go means: every gx[T], for every T.
				implementsSubject := selfInstantiatedType(declaredStructType)

				// An interface over the struct's OWN type parameters (`gx[T]{ src[T] }`) has no record that can
				// name it: the open form would read `typeof(src<T>)` with T unbound. The interface conversions
				// record each instantiation they meet (`GoImplement<gx<nint>, src<nint>>`), and the forwarders
				// below still give the box the promoted methods those records adapt. A LOCAL interface of a generic
				// function is such an interface: Go names no argument, its lift takes the function's parameters
				// (`embedLocal_getter<T>`, localTypeArgs).
				ownTypeParamEmbed := typeContainsTypeParams(fieldType) || len(v.localTypeArgs(fieldType)) > 0

				// The forwarders for the methods only this embedded interface provides (see the pointer-only arm).
				addForwarders := func() {
					for i := range ifaceType.NumMethods() {
						method := ifaceType.Method(i)

						// The forwarder exists only for a method whose *T-method-set provider IS
						// the interface promotion through this embed: an explicit method or a
						// struct-embed promotion already has its extension, and an equal-depth
						// collision resolves to nil (Go removed it; emitting would resurrect it —
						// the JOB-010 direction).
						provider, _, _ := types.LookupFieldOrMethod(declaredStructType, true, method.Pkg(), method.Name())

						providerFunc, isFunc := provider.(*types.Func)

						if !isFunc || providerFunc.Type().(*types.Signature).Recv() == nil {
							continue
						}

						if _, recvIsIface := providerFunc.Type().(*types.Signature).Recv().Type().Underlying().(*types.Interface); !recvIsIface {
							continue
						}

						// A VARIADIC method forwards too: emitPromotedInterfaceForwarders spells its last
						// parameter the way the interface declares it (`params ꓸꓸꓸT nameʗp`) and hands the
						// span straight on. The first cut skipped it with a warning, which left the method
						// out of the struct's surface: a method value did not compile (CS1061), and reflect
						// read NumMethod one short on BOTH forms while MethodByName missed it silently.
						// TypeScript's compiler hosts embed a CompilerHost whose Trace is variadic
						// (catalogue C3, EXPERIMENT-ts-readiness-2026-11-07.md). Guarded by
						// tests/Behavioral/VariadicPromotedForwarder.

						// An interface-promoted method that ALSO survives in the VALUE method set
						// (nothing shadows it — pointerOnly's Read, not its Write) is a value
						// method in Go, so its forwarder takes the value-receiver extension form
						// the generator's own Promoted path emits (no [GoRecv], no ref) — which is
						// what keeps reflect's NumMethod arithmetic matching Go on BOTH forms
						// (measured: ptr 2 / val 1 in Go; the all-ref first cut read val 0).
						promotedFrom, hasRoom := v.promotedFromMark(method, declaredStructType, fieldType)

						if !hasRoom {
							continue
						}

						valueReceiver := false
						valueMethodSet := types.NewMethodSet(declaredStructType)

						for j := range valueMethodSet.Len() {
							if valueMethodSet.At(j).Obj() == providerFunc {
								valueReceiver = true
								break
							}
						}

						v.promotedInterfaceForwarders = append(v.promotedInterfaceForwarders, promotedInterfaceForwarder{
							structName:    structTypeName,
							structAccess:  forwardedStructAccess(access, declaredStructType, structTypeName),
							embedName:     embedName,
							method:        method,
							valueReceiver: valueReceiver,
							promotedFrom:  promotedFrom,
						})
					}
				}

				if ifaceType.Empty() {
					// no record
				} else if typeContainsTypeParams(declaredStructType) || types.Implements(implementsSubject, ifaceType) {
					// The VALUE satisfies an interface over its own type parameters (`gy[T]{ src[T] }`, every method
					// promoted): the promotion is withheld below, so the value records the conversions meet forward to
					// methods the struct does not declare, and the pair does not build. Only this shape is warned; a
					// pointer-only pair (`gxa`, `gxb`: one method declared on *T) builds through go2cs-gen's pointer
					// adapter re-open.
					// The promotion itself cannot be recorded (no open record names `src<T>`), so the struct takes
					// value-receiver forwarders for the promoted methods instead: `Get<T>(this Wrapper<T> recv)`. Those are
					// Go methods over the open definition, which is what go2cs-gen's re-open reads when it widens the
					// conversions' closed records (`GoImplement<Wrapper<nint>, Getter<nint>>`) to
					// `partial struct Wrapper<T> : Getter<T>`. Without them the re-open found no Get, kept the closed
					// interface, and forwarded to a method the struct does not have (CS1929; P2's 3c, shape B).
					if ownTypeParamEmbed && types.Implements(implementsSubject, ifaceType) {
						addForwarders()
					}

					// A GENERIC struct records its DEFINITION, as the pointer-only arm below does: the bare
					// name `gv` is no type C# can resolve (CS0305), and an attribute's type argument cannot
					// be an unbound generic, so the record takes the open typeof form.
					promotedRecordName := structTypeName

					if recordName, ok := v.openGenericImplementRecordName(declaredStructType, structTypeName+"<>"); ok {
						promotedRecordName = recordName
					}

					if !ownTypeParamEmbed {
						packageLock.Lock()

						if promotions, exists := promotedInterfaceImplementations[csFullTypeName]; exists {
							promotions.Add(promotedRecordName)
						} else {
							promotedInterfaceImplementations[csFullTypeName] = hashset.NewHashSet([]string{promotedRecordName})
						}

						packageLock.Unlock()
						v.recordPromotedInterfaceMethods(promotedRecordName, declaredStructType, fieldType)
					}
				} else if types.Implements(types.NewPointer(implementsSubject), ifaceType) {
					// POINTER-ONLY satisfaction through a DUAL embed — the fakeDNSPacketConn shape
					// (net's dnsclient_unix_test.go:966): the struct embeds this interface AND a
					// struct, and an explicit pointer-receiver override (or a pointer-receiver
					// collision resolver) shadows the interface-promoted method OUT of the VALUE
					// method set, so the value-form check above is FALSE while *T implements. The
					// value-form Promoted record would be an OVER-CLAIM here — a VALUE stored into
					// `any` would assert true where Go says false (measured on the three-arm probe,
					// 2026-09-02) — so this arm mints the POINTER-form record instead, and emits a
					// `this ref` forwarder below for each method only the interface field provides,
					// which is what lets go2cs-gen's existing pointer-record adapter compose (under
					// the record alone the ImplementGenerator emitted NOTHING for the pair, silently
					// — the missing extension surface was why). Dispatch then matches Go: the box
					// satisfies, the value refuses, the explicit override wins, the field forwards
					// the rest. Guarded by tests/Behavioral/EmbeddedInterfaceWitness's dual-embed
					// arms; the reached corpus consumer is net's Linux DNS-client suite (35 verdicts
					// behind `c.(PacketConn)` selecting the STREAM arm on a UDP conn).
					//
					// KNOWN RESIDUAL, stated not silently narrowed: this arm walks DIRECT embeds, so
					// pointer-only satisfaction whose interface methods arrive at depth >= 2 (a
					// struct embed whose OWN embedded interface supplies them) mints nothing here —
					// no corpus consumer reaches that shape today, and the census that says so is
					// the two-seeded diff this cut banks with.
					pointerRecordName := PointerPrefix + "<" + structTypeName + ">"

					// A GENERIC struct (ants' `goWorkerWithFuncGeneric[T]{ worker; … }`) is recorded by its open
					// definition, `GoImplement(typeof(gw<>), typeof(worker), Pointer = true)`, the form the
					// interface-conversion path records an open generic target in (openGenericImplementRecordName).
					// The bare name `GoImplement<gw, worker>` named no type at all (CS0305).
					if recordName, ok := v.openGenericImplementRecordName(declaredStructType, structTypeName+"<>"); ok {
						pointerRecordName = PointerPrefix + "<" + recordName + ">"
					}

					if !ownTypeParamEmbed {
						packageLock.Lock()

						if implementations, exists := interfaceImplementations[csFullTypeName]; exists {
							implementations.Add(pointerRecordName)
						} else {
							interfaceImplementations[csFullTypeName] = hashset.NewHashSet([]string{pointerRecordName})
						}

						packageLock.Unlock()
					}

					addForwarders()
				} else {
					// PARTIAL promotion: neither T nor *T implements the embedded interface, because the struct declares
					// a method that shadows one of the interface's with a different signature, so no record is owed
					// (Go converts neither form to it). Promotion is per METHOD in Go, though: every method the
					// struct does not shadow is still promoted through the embed, and an interface the struct
					// implements THROUGH such a method needs its forwarder. modern-go/reflect2's
					// `safeType struct{ reflect.Type; … }` declares `(*safeType) Elem() Type` (reflect2's Type, not
					// reflect.Type), and its InterfaceType{ NumMethod() int } adapter forwarded to a NumMethod the
					// struct never got: CS1929, the wall in front of json-iterator. addForwarders already takes
					// exactly the methods whose provider IS this interface promotion; a shadowed one is skipped
					// there, so the struct's own method answers it.
					addForwarders()
				}

				// An embedded INTERFACE is emitted as a plain field named after its type, which nothing in
				// the emitted C# tells apart from a NAMED field of that type. The `/*embed*/` comment is the
				// difference (go2cs-gen's MemberRecordGenerator records it on the struct; face lift F): the reflection projection reports the field Anonymous, as Go does, and
				// go2cs-gen reads the interface's methods as PROVIDERS when it decides whether a name
				// promoted through another package's embed is unique in this struct's tree — an unmarked
				// io_test `Buffer{bytes.Buffer; ReaderFrom; WriterTo}` would otherwise be given the
				// embedded Buffer's ReadFrom and WriteTo, which Go drops as ambiguous.
				v.writeString(target, "%s%s %s %s%s %s;%s", embedOffsetAttr+fieldGoNameAttr(goTypeName, embedName), embedMarker, embedAccess, embedReadOnly, csEmitTypeName, embedName, tagComment)
			} else {
				var handled bool

				if _, ok := identObj.(*types.PkgName); !ok {
					if ptrType, ok := identType.(*types.Pointer); ok {
						if _, ok = ptrType.Elem().(*types.Named); !ok {
							// An embedded pointer to a PREDECLARED type has nothing to promote and is a plain field;
							// the `/*embed*/` comment is what lets the reflection projection report it Anonymous
							// (a field named after its type is otherwise indistinguishable from an embed).
							v.writeString(target, "%s%s %s %s%s %s;%s", embedOffsetAttr+fieldGoNameAttr(goTypeName, embedName), embedMarker, embedAccess, embedReadOnly, csEmitTypeName, embedName, tagComment)
							handled = true
						}
					} else if _, ok = identType.(*types.Struct); !ok {
						if _, ok := identObj.Type().(*types.Named); !ok {
							// An embedded PREDECLARED type (`struct{ int }`): the same plain-field emission, marked.
							v.writeString(target, "%s%s %s %s%s %s;%s", embedOffsetAttr+fieldGoNameAttr(goTypeName, embedName), embedMarker, embedAccess, embedReadOnly, csEmitTypeName, embedName, tagComment)
							handled = true
						}
					}
				}

				// An embed that PROMOTES (a defined type, or a pointer to one) is a FIELD declared here, in Go
				// declaration order, marked like every other embed: `/*embed*/ public T T;` or `/*embed*/ public
				// ж<T> T;`. The field is the embed's storage and its accessor, so go2cs-gen declares neither and
				// generates only the promoted members. Declaring it here is what puts it where Go lays it: storage
				// the generator declared in a later partial part was laid AFTER every field written here, so a
				// struct read at Go's layout (runtime's lfstack node, `struct{ LFNode; data int }`) found its
				// fields at the wrong offsets (owner ruling (A), 2026-10-16, uniform over value and pointer embeds).
				if !handled {
					v.writeString(target, "%s%s %s %s%s %s;%s", embedOffsetAttr+fieldGoNameAttr(goTypeName, embedName), embedMarker, embedAccess, embedReadOnly, csEmitTypeName, embedName, tagComment)
				}
			}

			v.writeCommentString(target, field.Comment, goCommentPos(field.Type.End()+typeLenDeviation))
			target.WriteString(v.newline)
		} else {
			// Match the Go source's line grouping for readability: when a single Go field
			// declaration groups multiple names (`x, y int`), emit one combined C# line
			// (`internal nint x, y;`). This is only safe when every name shares the same
			// access modifier and emitted type and none needs per-name special handling —
			// blank `_` (renamed per occurrence), a name colliding with the struct type
			// (Δ-marker rename), or a per-field array initializer (` = new(N)`). The names in
			// one field group already share field.Type/Tag/Comment, so only access and the
			// per-name renames can diverge. When any apply, fall back to one line per name.
			canCombine := len(field.Names) > 1 && fieldInitializer == ""

			if canCombine {
				groupAccess := getGoAccess(field.Names[0].Name)

				for _, ident := range field.Names {
					fieldName := getCoreSanitizedIdentifier(ident.Name)

					// A [GoName] stamp is per field, and one attribute list covers every name of a combined line.
					if fieldName == "_" || structFieldDeclCollides(ident.Name, declaredStructType, structTypeName) || fieldGoNameAttr(ident.Name, fieldName) != "" || getGoAccess(ident.Name) != groupAccess ||
						v.structFieldTwin(declaredStructType, ident) {
						canCombine = false
						break
					}
				}
			}

			// Explicit layout stamps each field with its OWN offset, so a combined `a, b int`
			// declaration — which can carry only one attribute list — cannot express it.
			if hasZeroSizeLayout {
				canCombine = false
			}

			if canCombine {
				fieldNames := make([]string, len(field.Names))

				for i, ident := range field.Names {
					fieldNames[i] = getCoreSanitizedIdentifier(ident.Name)
				}

				layoutFieldIndex += len(field.Names)

				v.writeString(target, "%s %s%s %s;%s", getGoAccess(field.Names[0].Name), fieldDimsComment, csDisplayTypeName, strings.Join(fieldNames, ", "), tagComment)
				v.writeCommentString(target, field.Comment, goCommentPos(field.Type.End()+displayLenDeviation))
				target.WriteString(v.newline)
			} else {
				for _, ident := range field.Names {
					fieldName := getCoreSanitizedIdentifier(ident.Name)

					if fieldName == "_" {
						for range prevNameDiscardedCount {
							fieldName = fieldName + "_"
						}

						// A field Go spells `__` keeps its name, so the blanks step over it.
						for declaresFieldNamed(structType, fieldName) {
							fieldName = fieldName + "_"
							prevNameDiscardedCount++
						}

						prevNameDiscardedCount++
					} else if structFieldDeclCollides(ident.Name, declaredStructType, structTypeName) {
						// C# forbids a member sharing its enclosing type's name (CS0542), so rename a
						// field whose name equals the struct type with the disambiguation marker. Field
						// accesses are renamed to match (see convSelectorExpr / convIdent). Both sides
						// compare RAW (escape/rename markers stripped): net parse.go's `type file
						// struct{ file *os.File }` renames the TYPE to Δfile (CS9056) and escapes the
						// FIELD to @file — the literal compare missed, declaring `@file` while every
						// access site emitted `Δfile` (CS1061 ×3).
						fieldName = typeCollidingFieldName(fieldName)
					}

					// Under explicit layout the field carries its Go offset, and a ZERO-SIZE field is
					// additionally readonly: it shares its offset with the field Go puts there, and a
					// C# write to it would put its one byte over that neighbour (Go's writes nothing).
					var offsetAttr, readOnly string

					if hasZeroSizeLayout {
						offsetAttr = zeroSizeLayout.fieldOffsetAttribute(layoutFieldIndex)

						if zeroSizeLayout.fieldIsZeroSize(layoutFieldIndex) {
							readOnly = "readonly "
						}
					}

					layoutFieldIndex++

					// A field closing a struct cycle .NET cannot load is stored as its layout twin (structTwinEmission.go).
					if v.structFieldTwin(declaredStructType, ident) {
						v.writeTwinField(target, declaredStructType, fieldType, ident, csDisplayTypeName, fieldName, fieldDimsComment, fieldInitializer, tagComment)
					} else {
						v.writeString(target, "%s%s%s %s%s%s %s%s;%s", offsetAttr, carrierAttr+fieldGoNameAttr(ident.Name, fieldName), getGoAccess(ident.Name), readOnly, fieldDimsComment, csDisplayTypeName, fieldName, fieldInitializer, tagComment)
					}

					v.writeCommentString(target, field.Comment, goCommentPos(field.Type.End()+displayLenDeviation))
					target.WriteString(v.newline)
				}
			}
		}
	}

	// An interface embedded deeper than this struct's own fields, reached through struct embeds (`outer{ wrap }`,
	// `wrap{ ifacelib.Hidden }`), contributes its methods to this struct's method set exactly as a direct embed's do.
	// When Go selects EVERY method of it through that field, it is recorded as the same Promoted pair: go2cs-gen then
	// makes the struct implement the interface through its promoted field accessor and mints the method-set twins, as
	// it does at depth one. When a shallower embed provides some of them (context's afterFuncCtx, whose cancelCtx
	// supplies Done/Err/Value over the Context it embeds), only the rest are the field's, so each of those gets a
	// forwarder of its own, the shape the pointer-only arm above emits.
	// A struct converted with no declared type (an unnamed struct lifted from a type assertion's
	// `i.(struct{ Hz int })`) has no method set to read here, so it is left out, as a generic struct is.
	if declaredStructType != nil && !typeContainsTypeParams(declaredStructType) {
		for _, deep := range deepPromotedInterfaces(declaredStructType, v.pkg) {
			if !v.takesForwarders(deep, declaredStructType, structTypeName, v.pkg) {
				ifaceName := convertToCSTypeName(v.getFullyQualifiedTypeName(deep.iface, false))
				recordedStructName := structTypeName

				// A generic struct is recorded by its definition, as at depth one: its bare name is no C# type (CS0305).
				if recordName, ok := v.openGenericImplementRecordName(declaredStructType, structTypeName+"<>"); ok {
					recordedStructName = recordName
				}

				packageLock.Lock()

				if promotions, exists := promotedInterfaceImplementations[ifaceName]; exists {
					promotions.Add(recordedStructName)
				} else {
					promotedInterfaceImplementations[ifaceName] = hashset.NewHashSet([]string{recordedStructName})
				}

				packageLock.Unlock()
				v.recordPromotedInterfaceMethods(structTypeName, declaredStructType, deep.iface)

				continue
			}

			// The forwarder reaches the interface through the member go2cs-gen declares on THIS struct for the promoted
			// field, which a C# struct cannot name after itself (CS0542): x/net's ipv4/ipv6 `PacketConn{…; payloadHandler}`
			// over `payloadHandler{net.PacketConn; …}` has it as `ΔPacketConn`, and `recvᴛ.PacketConn` bound nothing
			// (CS1929). The depth-1 embed above and the selector paths already take the same rename.
			deepEmbedName := getCoreSanitizedIdentifier(deep.fieldName)

			// The accessor has the field's name in the struct that declares it, renamed there as well: `Alias{ io.ReadWriter }`,
			// an alias of lib's struct ReadWriter, gives ΔReadWriter.
			if structFieldDeclCollides(deep.fieldName, declaredStructType, structTypeName) || fieldCollidesWithOwnerType(deep.fieldName, deep.owner) {
				deepEmbedName = typeCollidingFieldName(deepEmbedName)
			}

			for i, method := range deep.methods {
				embedName := deepEmbedName

				if deep.hops != nil {
					embedName = embedPathAccess(deep.hops[i], declaredStructType, structTypeName)
				}

				promotedFrom, hasRoom := v.promotedFromMark(method, declaredStructType, deep.iface)

				if !hasRoom {
					continue
				}

				v.promotedInterfaceForwarders = append(v.promotedInterfaceForwarders, promotedInterfaceForwarder{
					structName:    structTypeName,
					structAccess:  forwardedStructAccess(access, declaredStructType, structTypeName),
					embedName:     embedName,
					method:        method,
					valueReceiver: true,
					promotedFrom:  promotedFrom,
					deep:          true,
				})
			}
		}

		for _, promotion := range unwrittenPromotions(selfInstantiatedType(declaredStructType), v.pkg) {
			if slices.ContainsFunc(v.promotedInterfaceForwarders[forwarderMark:], func(fwd promotedInterfaceForwarder) bool { return fwd.method.Name() == promotion.method.Name() }) {
				continue
			}

			v.promotedInterfaceForwarders = append(v.promotedInterfaceForwarders, promotedInterfaceForwarder{
				structName:    structTypeName,
				structAccess:  forwardedStructAccess(access, declaredStructType, structTypeName),
				embedName:     embedPathAccess([]*types.Var{promotion.embed}, declaredStructType, structTypeName),
				method:        promotion.method,
				valueReceiver: promotion.valueReceiver,
				unwritten:     true,
			})
		}
	}

	v.indentLevel--
	v.writeStringLn(target, "}")

	if recordAbsorbs {
		v.recordTypeAccessibility("struct", structTypeName, typeParams, access, localNameAttr+v.goTypeArgsAttr(identType)+valueCloneAttr+memberRecords.String())
	}

	// A package-level struct's forwarders are its methods, so they go into its method holder beside the methods
	// Go declares on it. A lifted struct's stay beside it: Go declares no method on a function-local type.
	forwarderReceiver, _ := types.Unalias(declaredStructType).(*types.Named)

	v.emitPromotedInterfaceForwarders(target, forwarderMark, forwarderReceiver, lifted)

	if structPrefix == nil {
		v.replaceMarkerString(target, structPrefixMarker, "")
	} else {
		v.replaceMarkerString(target, structPrefixMarker, structPrefix.String())
	}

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

// structHasPromotedEmbeds reports whether the type's underlying struct carries at least one
// embedded field that go2cs-gen's constructors build (StructTypeTemplate's AppendZeroValueInitializers:
// a value embed by its own `new T(nil)`, a pointer embed as a nil `ж<T>` box). A `default`-valued
// instance leaves a pointer embed a raw null, so a promoted access throws NullReferenceException where
// Go panics — an uninitialized declaration must render `new T(nil)` instead of `default`. The decision
// follows the embedded-field emission above: an embed is a PROMOTING declared field (go2cs-gen
// keeps the constructor route for it) unless it is an interface, a builtin non-named embed
// (`int`), or a pointer to a non-named type. A CROSS-PACKAGE named embed answers true here even
// when it is an interface, which is conservative: it only selects the `new T(nil)` rendering.
func (v *Visitor) structHasPromotedEmbeds(t types.Type) bool {
	if t == nil {
		return false
	}

	st, ok := t.Underlying().(*types.Struct)

	if !ok {
		return false
	}

	for i := range st.NumFields() {
		field := st.Field(i)

		if !field.Anonymous() {
			continue
		}

		fieldType := field.Type()

		// Resolve the embed's named type, through one syntactic pointer (`*X`).
		named, _ := types.Unalias(fieldType).(*types.Named)

		if named == nil {
			if ptr, isPtr := types.Unalias(fieldType).(*types.Pointer); isPtr {
				named, _ = types.Unalias(ptr.Elem()).(*types.Named)
			}
		}

		// A cross-package embed always renders as a promoted box.
		if named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg() != v.pkg {
			return true
		}

		// Same-package `*X` embed: any named pointee promotes (struct underlying and named
		// non-struct both take the partial-ref path); `*int` (builtin pointee) stays plain.
		if ptr, isPtr := types.Unalias(fieldType).(*types.Pointer); isPtr {
			if _, isNamed := types.Unalias(ptr.Elem()).(*types.Named); isNamed {
				return true
			}

			continue
		}

		underlying := fieldType.Underlying()

		// A same-package interface embed renders as a plain interface field — no box.
		if _, isInterface := underlying.(*types.Interface); isInterface {
			continue
		}

		// A named-pointer-type embed (`type P *T`) promotes only when the pointee is named.
		if ptr, isPtr := underlying.(*types.Pointer); isPtr {
			if _, isNamed := types.Unalias(ptr.Elem()).(*types.Named); isNamed {
				return true
			}

			continue
		}

		// A value embed promotes when its underlying is a struct or the embed itself is a
		// named type (`type RCode int` embeds as a partial-ref box despite the basic core).
		if _, isStruct := underlying.(*types.Struct); isStruct {
			return true
		}

		if named != nil {
			return true
		}
	}

	return false
}

// structZeroValueNeedsConstruction reports whether a struct type's zero value default(T) is
// BROKEN — it has a promoted embed (constructor-built) or a fixed-size array field
// (`= new(N)` field initializer that default(T) skips), directly or through a nested value-struct
// field — so `var z T` must run the generated parameterless constructor (`new()`) rather than
// emit `default`. Mirrors go2cs-gen StructTypeTemplate.NeedsConstruction; a false result keeps the
// existing `default`/bare emission. The top-level promoted-embed case is routed to `new(nil)` by
// the caller's earlier structHasPromotedEmbeds check — this predicate still recurses for it so a
// NESTED field whose own type carries a promoted embed (or array) also constructs.
func (v *Visitor) structZeroValueNeedsConstruction(t types.Type) bool {
	return startsFromArrayCore(t) || v.structZeroValueNeedsConstructionRec(t, map[*types.Struct]bool{})
}

func (v *Visitor) structZeroValueNeedsConstructionRec(t types.Type, seen map[*types.Struct]bool) bool {
	if t == nil {
		return false
	}

	st, ok := t.Underlying().(*types.Struct)

	if !ok {
		return false
	}

	// Go forbids value-type embedding cycles (infinite size), so a cycle cannot actually occur —
	// the guard is purely defensive.
	if seen[st] {
		return false
	}

	seen[st] = true

	// Any promoted embed surfaces as a constructor-allocated `ж<T>` box — default leaves it null.
	if v.structHasPromotedEmbeds(t) {
		return true
	}

	for i := range st.NumFields() {
		field := st.Field(i)

		if field.Name() == "_" {
			continue
		}

		fieldType := field.Type()

		// A reference field keeps its nil zero value (correct — a nil pointer/slice/map/chan/func
		// matches Go), so it never forces construction; skipping it also stops the recursion from
		// descending through a self-referential pointer field.
		if isInherentlyHeapAllocatedType(fieldType) {
			continue
		}

		// A fixed-size array field (`[N]T` → golib array<T>) carries a `= new(N)` field initializer
		// that default(T) skips, leaving a null backing.
		if _, isArray := fieldType.Underlying().(*types.Array); isArray {
			return true
		}

		// A nested value-struct field whose own type needs construction.
		if v.structZeroValueNeedsConstructionRec(fieldType, seen) {
			return true
		}
	}

	return false
}

// emitPromotedInterfaceForwarders writes the pointer-receiver extensions collected since mark — one per
// method a DUAL-embed struct's *T method set obtains ONLY through an embedded-interface field —
// immediately after the struct declaration, so the extension surface is complete before go2cs-gen
// composes the pointer-form adapter the arm's `GoImplement<T, Iface>(Pointer = true)` record asks
// for (under the record alone the ImplementGenerator emits nothing, silently). Go's promotion
// makes such a method delegate to the field — nil-panicking if the field was never assigned,
// which is Go's own behavior for the shape and exactly what the forwarder reproduces. Emitted at
// the struct's own indent, so a function-local lift rides currentFuncPrefix to member level with
// its type. A variadic method takes its tail as the interface declares it: a params span, passed on.
//
// A forwarder of receiver, a package-level struct with a method holder (methodHolder.go), is one of the struct's
// methods and takes the suffix form as a Go method does: its body `<Name>⁔` stands here in the package class, and
// its Go-named extension method is a forwarder in the holder (package_info.cs), where go2cs-gen writes its
// pointer-receiver overload too. The Go name in the package class would share a class with the package's types,
// and a type of the method's name (Go's database/sql/driver Connector.Driver beside a type Driver) would be CS0102.
func (v *Visitor) emitPromotedInterfaceForwarders(target *strings.Builder, mark int, receiver *types.Named, lifted bool) {
	var holder string

	if len(v.promotedInterfaceForwarders) > mark && receiver != nil && !lifted {
		holder = v.suffixHolderOf(receiver)
	}

	if holder != "" {
		v.enterForwarderHolder(receiver)
		defer v.leaveHolder()
	}

	// A GENERIC struct's forwarders are generic methods over the struct's own type parameters, taking the
	// instantiated struct (`inputArg⁔<T>(goWorkerWithFuncGeneric<T> recvᴛ, …)`), as its declared methods are.
	var typeParams, constraints string

	if receiver != nil && receiver.TypeParams().Len() > 0 {
		typeParams, constraints = v.getGenericDefinition(receiver)
	} else if receiver != nil {
		// A local struct of a generic function is declared over the function's parameters, `embedLocal_holder<T>`.
		typeParams = liftedTypeParamList(capturedTypeParamNames(v.localTypeArgs(receiver)))
	}

	for _, fwd := range v.promotedInterfaceForwarders[mark:] {
		// The mark says how far below the struct Go reaches the method: go2cs-gen reads the forwarder as a method of the
		// struct, and unmarked it would rank as one the struct declares, wherever the struct is embedded.
		if receiver != nil {
			if _, index, _ := types.LookupFieldOrMethod(receiver, true, fwd.method.Pkg(), fwd.method.Name()); len(index) > 1 {
				fwd.promotedFrom = fmt.Sprintf("[global::%s.GoPromoted(Depth = %d)] ", RootNamespace, len(index)-1) + fwd.promotedFrom
			}
		}

		params, args, resultType := v.promotedForwarderSignature(fwd.method.Type().(*types.Signature))

		// The METHOD's spelling, as the interface declares it (visitInterfaceType) and as call sites read it:
		// a method that shares its name with a package type keeps its own name while the TYPE takes the Δ
		// (getCollisionAvoidanceIdentifier), so the collision-aware getSanitizedIdentifier would name the
		// forwarder after the type -- CS0102 beside the nested type, CS1929 against the interface member.
		methodName := getMethodName(fwd.method, fwd.method.Name())

		// C# forbids a method more accessible than its parameter types (CS0051), so an exported
		// interface method promoted onto an UNEXPORTED struct takes the struct's accessibility —
		// the same floor visitFuncDecl's explicit-method emission lands on.
		access := getGoAccess(fwd.method.Name())

		if fwd.structAccess == "internal" {
			access = "internal"
		}

		target.WriteString(v.newline)

		if fwd.unwritten {
			v.writeStringLn(target, "// Go method set entry for the promoted '%s.%s()'", fwd.embedName, methodName)
		} else if fwd.deep {
			v.writeStringLn(target, "// Go method set entry for the promoted '%s.%s()' - selected through an interface embedded", fwd.embedName, methodName)
			v.writeStringLn(target, "// below a struct embed of %s; the struct or a shallower embed supplies its other methods.", fwd.structName)
		} else {
			v.writeStringLn(target, "// Go method set entry for the promoted '%s.%s()' - provided ONLY by the embedded", fwd.embedName, methodName)
			v.writeStringLn(target, "// interface field in *%s's method set; see the pointer-only satisfaction record.", fwd.structName)
		}

		// The method survives in Go's VALUE method set (nothing shadows it), so the forwarder is a value method — the
		// generator's own Promoted-path extension form. Otherwise `this ref` is the pointer-receiver shape: golib reads
		// an unmarked by-ref receiver as a POINTER-set method (docs/PLAN-marker-comment-parity.md, 5.1).
		receiverParameter := fwd.structName + typeParams + " recvᴛ"

		if receiver != nil {
			if hidden := holderHiddenTypeName(receiver.Obj().Name()); hidden != "" {
				receiverParameter = hidden + typeParams + " recvᴛ"
			}
		}

		if !fwd.valueReceiver {
			receiverParameter = "ref " + receiverParameter
		}

		if holder != "" {
			v.writeStringLn(target, "internal static %s %s%s(/*this*/ %s%s)%s => recvᴛ.%s.%s(%s);", resultType, suffixBodyName(methodName), typeParams, receiverParameter, params, constraints, fwd.embedName, methodName, args)
			v.recordForwarderAttributed(receiver.Obj().Pos(), holder, access, false, resultType, methodName, fwd.method.Name(), typeParams, "this "+receiverParameter+params, constraints, fwd.method.Type().(*types.Signature), receiver.TypeParams(), fwd.promotedFrom, false)
		} else {
			v.writeStringLn(target, "%s%s%s static %s %s%s(this %s%s)%s => recvᴛ.%s.%s(%s);", fwd.promotedFrom, goNameAttr(fwd.method.Name(), methodName), access, resultType, methodName, typeParams, receiverParameter, params, constraints, fwd.embedName, methodName, args)
		}
	}

	v.promotedInterfaceForwarders = v.promotedInterfaceForwarders[:mark]
}

// namedTypeVisibleFrom reports whether package from can name the named type t: it is exported, or declared in from.
func namedTypeVisibleFrom(t types.Type, from *types.Package) bool {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok || named.Obj().Exported() || named.Obj().Pkg() == nil || from == nil {
		return true
	}

	return named.Obj().Pkg().Path() == from.Path()
}

// deepPromoted is a named interface a struct embeds below its own fields, with the methods of it Go selects through
// that embedded field and whether those are all of them.
type deepPromoted struct {
	iface     types.Type
	fieldName string
	owner     types.Type // the struct that declares the field
	methods   []*types.Func
	every     bool
	hops      [][]*types.Var // where fieldName does not reach the field: the embeds to the value each method is called on
	member    bool           // where fieldName reaches a struct that has the interface's methods, all of them hidden ones
}

// deepPromotedInterfaces returns the named, non-empty interfaces a struct embeds below its own fields, through
// embedded structs (value or pointer), that supply at least one method of the struct's VALUE method set. Go's
// promotion rule decides each method at its shallowest depth, and go/types' selection path says which field
// supplies it, so a method a shallower embed or the struct itself provides, or one ambiguous at its depth, is not
// counted. A direct embed is visitStructType's own business.
//
// An interface that from, the package being converted, cannot name (unexported, of another package) is not returned:
// neither the record nor a forwarder can name a type internal to that package's assembly (CS0122). The exported
// struct above the hidden embed promotes those methods with members go2cs-gen writes in its own package, and a call
// stops there (hiddenEmbedPromotion.go): `type Outer struct{ lib.Handle }` over lib's `Handle{ holder }`,
// `holder{ decoderI }`. The struct's own forwarder, which calls that member, is unwrittenPromotions'. An exported interface below a hidden embed is still returned: the struct reaches it through
// the promoted field accessor go2cs-gen declares on it, as it does lib's `Box{ mid }`, `mid{ Namer }`.
//
// The record and the forwarders reach the interface as a member of the struct by the field's name, so the name has to
// select that field from the package: not another field or a method of the struct, not one of two deep fields of the
// name, not an unexported field of another package (lib's `type B struct{ error }`). Go still promotes the methods where
// it does not: `Doc{ Reader }` over `Reader{ io.Reader; N int }`, whose name Reader is the struct. Such an interface is
// returned with hops, the way to the value that has each method: the struct's own embed that Go goes through, which has the
// method in its own method set, and for an unexported method of another package, which C# finds on the interface alone, every
// embed down to the interface (`Doc{ Sealed }` over `Sealed{ lib.Sealed }`). It is left out where from cannot name one of
// them. Where the interface has no other method and the name selects a struct embed that has it (go.opentelemetry.io's
// `span{ noop.Span }` over `Span{ embedded.Span }`), the record stands: go2cs-gen calls the methods on that member.
func deepPromotedInterfaces(structType types.Type, from *types.Package) []deepPromoted {
	st, ok := structType.Underlying().(*types.Struct)

	if !ok {
		return nil
	}

	methodSet := types.NewMethodSet(structType)

	var found []deepPromoted
	seen := map[types.Type]bool{}

	// An alias of a struct and a type defined over it (`type D X`) are other types with the struct's own fields, so the walk
	// can come to one field through each. The field is what the interface is reached by, and it counts once.
	seenField := map[*types.Var]bool{}

	var walk func(owner types.Type, st *types.Struct, depth int)

	walk = func(owner types.Type, st *types.Struct, depth int) {
		for i := range st.NumFields() {
			field := st.Field(i)

			if !field.Embedded() {
				continue
			}

			fieldType := field.Type()

			if pointer, ok := types.Unalias(fieldType).(*types.Pointer); ok {
				fieldType = pointer.Elem()
			}

			if seen[fieldType] {
				continue
			}

			seen[fieldType] = true

			switch underlying := fieldType.Underlying().(type) {
			case *types.Struct:
				walk(fieldType, underlying, depth+1)
			case *types.Interface:
				if depth == 0 || underlying.Empty() || !isNamedType(fieldType) || !namedTypeVisibleFrom(fieldType, from) {
					continue
				}

				// Another field of the same type can come later in the walk.
				seen[fieldType] = false

				if seenField[field] {
					continue
				}

				seenField[field] = true

				selected, _, _ := types.LookupFieldOrMethod(structType, true, from, field.Name())
				reached := selected == field

				if !reached && memberHasHiddenMethods(structType, selected, field, underlying, methodSet, from) {
					found = append(found, deepPromoted{iface: fieldType, fieldName: field.Name(), owner: owner, member: true})
					continue
				}

				var through []*types.Func
				var hops [][]*types.Var

				for j := range underlying.NumMethods() {
					method := underlying.Method(j)
					path := embedsTo(structType, field, methodSet.Lookup(method.Pkg(), method.Name()))

					if path == nil {
						continue
					}

					if !reached {
						if hasOnlyHiddenEntries(path[0], from) {
							continue
						}

						if method.Exported() || method.Pkg() == from {
							path = path[:1]
						} else if path = pastHiddenEmbeds(path, from); path == nil {
							continue
						}

						hops = append(hops, path)
					}

					through = append(through, method)
				}

				if len(through) > 0 {
					found = append(found, deepPromoted{iface: fieldType, fieldName: field.Name(), owner: owner, methods: through, every: len(through) == underlying.NumMethods(), hops: hops})
				}
			}
		}
	}

	walk(structType, st, 0)

	return found
}

// hasOnlyHiddenEntries reports whether hop, a struct's own embed, is of another package's unexported type defined over a
// struct (`type hidden Base`, embedded as an exported alias of it). Such a type has its promoted methods as entries of its
// own (emitDefinedTypePromotedForwarders), internal to its package, so a forwarder has nothing to call there (CS1929).
func hasOnlyHiddenEntries(hop *types.Var, from *types.Package) bool {
	named := promotionNamed(hop.Type())

	if named == nil || named.Obj().Exported() || named.Obj().Pkg() == nil || named.Obj().Pkg() == from {
		return false
	}

	declaring := definedTypeDeclaringStruct(named.Origin(), nil)

	return declaring != nil && declaring != named.Origin()
}

// memberHasHiddenMethods reports whether selected, what the name of the embedded interface field selects on structType, is a
// struct embedded by value that embeds the interface itself, on Go's way to every method of iface, and whether those are
// all unexported methods of other packages. A struct that has the interface further down can lack the methods in C#.
func memberHasHiddenMethods(structType types.Type, selected types.Object, field *types.Var, iface *types.Interface, methodSet *types.MethodSet, from *types.Package) bool {
	member, ok := selected.(*types.Var)

	if !ok || !member.Embedded() {
		return false
	}

	// go2cs-gen cannot select the member where it has the struct's own name, which the C# struct renames (takesForwarders).
	if named, ok := types.Unalias(structType).(*types.Named); ok && named.Obj().Name() == member.Name() {
		return false
	}

	if st, ok := member.Type().Underlying().(*types.Struct); !ok || !slices.Contains(slices.Collect(st.Fields()), field) {
		return false
	}

	for method := range iface.Methods() {
		selection := methodSet.Lookup(method.Pkg(), method.Name())

		if method.Exported() || method.Pkg() == from || embedsTo(structType, field, selection) == nil {
			return false
		}

		if path, _ := promotedPath(selection); !slices.Contains(path, member) {
			return false
		}
	}

	return true
}

// takesForwarders reports whether structType, declared in from, has the methods of deep as forwarders, each an extension of
// its own, and not as the members go2cs-gen writes for a record. A record names the field on the struct and leaves the
// selection of each method to go2cs-gen, so it stands for every method of the interface, reached by the field's name. No
// record can name an interface over the struct's own type parameters (`outer[T]{ wrap[T] }`, `wrap[T]{ Getter[T] }`), as at
// depth one (ownTypeParamEmbed); and go2cs-gen cannot select for a struct with the interface's own name, whose member is
// renamed, nor where a method has a second provider and another package's struct is on the way to one (GO2CS0003).
func (v *Visitor) takesForwarders(deep deepPromoted, structType types.Type, structTypeName string, from *types.Package) bool {
	return !deep.every && !deep.member || deep.hops != nil ||
		typeContainsTypeParams(deep.iface) || len(v.localTypeArgs(deep.iface)) > 0 ||
		structFieldDeclCollides(deep.fieldName, structType, structTypeName) ||
		hasSecondProviderBeyondPackage(structType, deep.methods, from)
}

// hasSecondProviderBeyondPackage reports whether one of methods is declared by more than one type embedded in structType,
// at any depth, one of them below a struct of a package other than from. go2cs-gen does not see the embeds of such a
// struct, so it cannot tell which of the two Go selects.
func hasSecondProviderBeyondPackage(structType types.Type, methods []*types.Func, from *types.Package) bool {
	providers := map[string]int{}
	beyond := map[string]bool{}
	path := map[types.Type]bool{}

	var walk func(t types.Type, isBeyond bool)

	walk = func(t types.Type, isBeyond bool) {
		st, ok := t.Underlying().(*types.Struct)

		if !ok || path[t] {
			return
		}

		path[t] = true
		defer delete(path, t)

		for field := range st.Fields() {
			if !field.Embedded() {
				continue
			}

			embed := types.Unalias(field.Type())

			if pointer, ok := embed.(*types.Pointer); ok {
				embed = types.Unalias(pointer.Elem())
			}

			provide := func(method *types.Func) {
				providers[method.Id()]++
				beyond[method.Id()] = beyond[method.Id()] || isBeyond
			}

			if iface, ok := embed.Underlying().(*types.Interface); ok {
				for method := range iface.Methods() {
					provide(method)
				}

				continue
			}

			named, ok := embed.(*types.Named)

			if !ok {
				continue
			}

			for method := range named.Methods() {
				provide(method)
			}

			walk(named, isBeyond || named.Obj().Pkg() != from)
		}
	}

	walk(structType, false)

	for _, method := range methods {
		if providers[method.Id()] > 1 && beyond[method.Id()] {
			return true
		}
	}

	return false
}

// isNamedType reports whether t, through any alias, is a defined type.
func isNamedType(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.Named)
	return ok
}

// embedsTo returns the embedded fields that selection, a method of structType's method set, goes through down to the embedded
// interface field, that one last, or nil when Go does not select the method through that field, or when the field is
// structType's own. A struct can embed one interface twice, itself and through a struct embed (distribution's
// `Context struct{ *App; context.Context }`): Go selects the direct field, which is visitStructType's own business, and
// its methods would be written a second time here (CS0111).
func embedsTo(structType types.Type, field *types.Var, selection *types.Selection) []*types.Var {
	if selection == nil || len(selection.Index()) < 3 {
		return nil
	}

	index := selection.Index()
	current := structType

	var path []*types.Var

	for _, i := range index[:len(index)-1] {
		if pointer, ok := types.Unalias(current).(*types.Pointer); ok {
			current = pointer.Elem()
		}

		fields, ok := current.Underlying().(*types.Struct)

		if !ok {
			return nil
		}

		path = append(path, fields.Field(i))
		current = fields.Field(i).Type()
	}

	if path[len(path)-1] != field {
		return nil
	}

	return path
}

// promotedFromMark returns the attribute that a forwarder of method, which iface has and structType promotes, carries: none for
// an exported method or one of this package. A forwarder lives in the struct's method holder, whose Go package is the
// struct's. An unexported method of ANOTHER package is that package's, so its forwarder names the interface it comes from, and
// golib's method-set probe reads the package from that (GoPromotedFromAttribute); unmarked, it would satisfy a same-named
// interface of this package, which Go keeps apart. Beside a method of the same name, this package's or a third's, the struct
// has room for one of the two: hasRoom is false, and the other package's is recorded where an interface asks for it
// (embeddedInterfaceMethodNeedsRecord).
func (v *Visitor) promotedFromMark(method *types.Func, structType, iface types.Type) (mark string, hasRoom bool) {
	if method.Exported() || method.Pkg() == v.pkg {
		return "", true
	}

	if hasUnexportedRival(structType, method) {
		return "", false
	}

	// An alias of a third package (`type Figure = api.Shape`) is a using of that package's, no type of its class.
	declaring := types.Unalias(declaringInterface(method, iface))
	declaringName := convertToCSTypeName(v.getFullyQualifiedTypeName(declaring, false))

	// An attribute can name no type parameter (CS0416), so a generic interface is named by its definition.
	if named, ok := declaring.(*types.Named); ok && named.TypeArgs().Len() > 0 {
		declaringName = openGenericTypeName(declaringName, named.TypeArgs().Len()+shapeWitnessArityDelta(named.Origin().Obj()))
	}

	return fmt.Sprintf("[global::%s.golib.GoPromotedFrom(typeof(global::%s.%s))] ", RootNamespace, RootNamespace, declaringName), true
}

// declaringInterface returns the interface of method's own package that declares it, and iface, the embedded one that has it,
// where another package cannot name that: lib.Sealed for the sealed method of lib2's `Third interface{ lib.Sealed; Three() int }`.
func declaringInterface(method *types.Func, iface types.Type) types.Type {
	if declaring, ok := method.Signature().Recv().Type().(*types.Named); ok && declaring.Obj().Exported() && declaring.Obj().Pkg() == method.Pkg() {
		return declaring
	}

	return iface
}

// pastHiddenEmbeds returns path, the embeds down to an interface, as from can name it: from the first unexported embed of
// another package on, the interface is reached by its own name, a member go2cs-gen writes on the struct above that embed.
// It is nil where the name does not reach it there.
func pastHiddenEmbeds(path []*types.Var, from *types.Package) []*types.Var {
	hidden := slices.IndexFunc(path, func(embed *types.Var) bool { return !embed.Exported() && embed.Pkg() != from })

	if hidden == -1 {
		return path
	}

	field := path[len(path)-1]

	if hidden == 0 || !field.Exported() {
		return nil
	}

	if selected, _, _ := types.LookupFieldOrMethod(path[hidden-1].Type(), true, from, field.Name()); selected != field {
		return nil
	}

	return append(slices.Clone(path[:hidden]), field)
}

// declaredFieldName returns the name of a declared field, an embedded one's being that of its type.
func declaredFieldName(field *ast.Field) string {
	if len(field.Names) > 0 {
		return field.Names[0].Name
	}

	expr := field.Type

	for {
		switch typed := expr.(type) {
		case *ast.StarExpr:
			expr = typed.X
		case *ast.ParenExpr:
			expr = typed.X
		case *ast.IndexExpr:
			expr = typed.X
		case *ast.IndexListExpr:
			expr = typed.X
		case *ast.SelectorExpr:
			return typed.Sel.Name
		case *ast.Ident:
			return typed.Name
		default:
			return "field"
		}
	}
}

// embedPathAccess spells the value that a promoted forwarder of structType calls a method on, path being the embeds that lead
// to it: each member as its struct declares it, and the struct itself behind a pointer embed, which has the method where its
// box does not.
func embedPathAccess(path []*types.Var, structType types.Type, structTypeName string) string {
	var steps []string

	for i, embed := range path {
		name := getCoreSanitizedIdentifier(embed.Name())

		if i == 0 && structFieldDeclCollides(embed.Name(), structType, structTypeName) || i > 0 && fieldCollidesWithOwnerType(embed.Name(), path[i-1].Type()) {
			name = typeCollidingFieldName(name)
		}

		if _, ok := types.Unalias(embed.Type()).(*types.Pointer); ok {
			name += ".Value"
		}

		steps = append(steps, name)
	}

	return strings.Join(steps, ".")
}

// selfInstantiatedType returns a generic named type instantiated at its own type parameters, and any other type
// unchanged. Method-set questions about a generic DEFINITION are not well defined in go/types; the
// self-instantiation is the type Go means when it type-checks a method of the generic type.
func selfInstantiatedType(t types.Type) types.Type {
	named, ok := t.(*types.Named)

	if !ok || named.TypeParams().Len() == 0 || named.TypeArgs().Len() > 0 {
		return t
	}

	args := make([]types.Type, named.TypeParams().Len())

	for i := range args {
		args[i] = named.TypeParams().At(i)
	}

	if instance, err := types.Instantiate(nil, named, args, false); err == nil {
		return instance
	}

	return t
}

// promotedForwarderSignature renders a promoted method's forwarder parameters (each led by ", ", to follow the
// receiver), the arguments it passes on, and its result type.
func (v *Visitor) promotedForwarderSignature(signature *types.Signature) (params, args, resultType string) {
	var paramsText, argsText strings.Builder

	for i := range signature.Params().Len() {
		param := signature.Params().At(i)
		paramName := param.Name()

		if paramName == "" || paramName == "_" {
			paramName = fmt.Sprintf("arg%dᴛ", i+1)
		}

		paramName = getSanitizedIdentifier(paramName)

		paramsText.WriteString(", ")

		if sliceType, ok := param.Type().(*types.Slice); ok && i == signature.Params().Len()-1 && signature.Variadic() {
			// The interface declares the variadic tail as a params span (visitFuncDecl's
			// signature builder); take it the same way and pass the span on unchanged.
			paramName = getVariadicParamName(param)
			paramsText.WriteString("params ")
			paramsText.WriteString(v.variadicParamType(sliceType.Elem()))
		} else {
			paramsText.WriteString(convertToCSTypeName(v.getAliasQualifiedTypeName(param.Type(), false)))
		}

		paramsText.WriteRune(' ')
		paramsText.WriteString(paramName)

		if i > 0 {
			argsText.WriteString(", ")
		}

		argsText.WriteString(paramName)
	}

	results := signature.Results()

	switch results.Len() {
	case 0:
		resultType = "void"
	case 1:
		resultType = convertToCSTypeName(v.getAliasQualifiedTypeName(results.At(0).Type(), false))
	default:
		var tuple strings.Builder

		tuple.WriteRune('(')

		for i := range results.Len() {
			if i > 0 {
				tuple.WriteString(", ")
			}

			tuple.WriteString(convertToCSTypeName(v.getAliasQualifiedTypeName(results.At(i).Type(), false)))
		}

		tuple.WriteRune(')')
		resultType = tuple.String()
	}

	return paramsText.String(), argsText.String(), resultType
}

// qualifyEmbeddedType answers an embedded field's type name for this file's body: rooted where its leading segment would bind
// to something nearer (qualifyPackageReference), except the name of a type that this package declares. That name is bare and
// never the start of a package path, also where an enclosing namespace has a child of the same name: distribution's
// registry/storage embeds its own `registry`, by pointer, and `go.registry` names nothing (CS0234). A predeclared type's name
// is bare too (`error` in a folder error/only), and that one does need the root, so the name alone cannot tell them apart.
func (v *Visitor) qualifyEmbeddedType(name string, goType types.Type) string {
	if bare, _, _ := strings.Cut(name, "<"); !strings.Contains(bare, ".") {
		switch declared := goType.(type) {
		case *types.Named:
			if declared.Obj().Pkg() == v.pkg {
				return name
			}
		case *types.Alias:
			if declared.Obj().Pkg() == v.pkg {
				return name
			}
		}
	}

	// The type arguments of a generic embed, its witnesses among them, are package references of their own.
	return v.qualifyPackageReferences(v.qualifyPackageReference(name))
}
