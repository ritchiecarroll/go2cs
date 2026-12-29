// interfaceConversion.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns the single hardest mapping in the converter: turning a Go value into an
// INTERFACE value in C#.
//
// Go interfaces are satisfied structurally — a type implements io.Reader by having the right
// Read method, with no declaration saying so — while C# requires an explicit `: IReader`. go2cs
// closes that gap with the go2cs-gen source generators, and this file decides, per conversion
// site, which of their mechanisms applies:
//
//   - the type already implements the C# interface (same assembly, generator-emitted): pass it through
//   - it needs an ADAPTER class (`FileжWriter`) wrapping a pointer so the interface can be
//     implemented on the pointer rather than the value
//   - the adapter lives in ANOTHER assembly, so the reference must be qualified to reach it
//   - the target is the empty interface (`any`), which every value satisfies by boxing
//
// Picking wrong does not produce bad output; it produces C# that does not compile, which is why
// the arms below are so heavily annotated with the exact compiler error each one prevents.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"math"
	"strings"

	"github.com/ritchiecarroll/hashset"
)

func (v *Visitor) convertExprToInterfaceType(interfaceExpr ast.Expr, targetExpr ast.Expr, exprResult string) string {
	// Target selector or index expression source if this source of the interface expression
	if selectorExpr, ok := interfaceExpr.(*ast.SelectorExpr); ok {
		// A selector that already types as an interface (`x.expr`, a struct field) must stay whole;
		// redirecting to `.Sel` loses the field type and records the conversion on the wrong target.
		exprType := v.getType(interfaceExpr, false)
		exprIsInterface := false

		if exprType != nil {
			exprIsInterface, _ = isInterface(exprType)
		}

		if !exprIsInterface {
			interfaceExpr = selectorExpr.Sel
		}
	} else if indexExpr, ok := interfaceExpr.(*ast.IndexExpr); ok {
		// A container-element index (`mr.readers[0]`, `m[k]`) already types as its ELEMENT — the
		// interface itself — so keep the whole expression. Redirect to X only when the indexed
		// expression is not interface-typed (e.g. a generic instantiation F[T]); redirecting a
		// container gave the SLICE/MAP type and recorded/keyed the conversion on the wrong type.
		exprType := v.getType(interfaceExpr, false)
		exprIsInterface := false

		if exprType != nil {
			exprIsInterface, _ = isInterface(exprType)
		}

		if !exprIsInterface {
			interfaceExpr = indexExpr.X
		}
	}

	return v.convertToInterfaceType(v.getType(interfaceExpr, false), v.getType(targetExpr, false), exprResult)
}

// convertToInterfaceType routes a Go value into an interface-typed slot: it RECORDS the
// `[assembly: GoImplement<Src, Iface>]` pair the duck-typed implementation needs, and returns the
// expression the cast site emits.
//
// A TYPE-PARAMETER slot is the one case where those two halves part company, and it needs both of
// them changed. Passing a concrete value to `func checkStringParseRoundTrip[P netipTypeCmp](…, x P,
// …)` (net/netip's fuzz_test.go) must satisfy P's CONSTRAINT, which is the only one of the two with
// a C# spelling — carrying the bare parameter name through instead recorded
// `[assembly: GoImplement<AddrPort, P>]`, a type argument out of scope at assembly-attribute level
// (CS0246 ×3) and not an interface at all, which the ImplementGenerator rejects outright and which
// takes the whole generated adapter set down with it (CS8785). So the record is minted against the
// constraint, which is also what makes it USEFUL: C# enforces `where P : netipTypeCmp` NOMINALLY, so
// the concrete type needs the pair naming the constraint.
//
// And precisely because C# enforces the constraint nominally and INFERS P from the argument, the
// argument must arrive as its OWN type: an adapter wrap there is a `netip_ΔAddrᴠnetipTypeCmp` handed
// to a parameter of type P (CS1503 ×5). Record the pair, emit the value unchanged.
//
// An unconstrained `[T any]` resolves to the empty interface and is dropped by the empty-interface
// guards exactly as before.
func (v *Visitor) convertToInterfaceType(interfaceType types.Type, targetType types.Type, exprResult string) string {
	if typeParam, ok := types.Unalias(interfaceType).(*types.TypeParam); ok {
		v.convertToInterfaceTypeSlot(typeParam.Constraint(), typeParam.Constraint(), targetType, exprResult)

		// A *T bound for an UNERASED pointer-core P (a declared `var p P = &os[i]`: P's underlying is its constraint
		// interface, so the declaration takes this route) is cast through object, as at every other slot
		// (pointerIntoUnerasedPointerCore).
		if _, isPointer := types.Unalias(targetType).(*types.Pointer); isPointer && exprResult != "" && v.unerasedPointerCore(typeParam) {
			return unerasedPointerCoreCast(v.getCSharpTypeName(interfaceType), exprResult)
		}

		return exprResult
	}

	return v.convertToInterfaceTypeSlot(interfaceType, interfaceType, targetType, exprResult)
}

// recordConstraintImplementation records that typeArg implements constraint, as convertToInterfaceType does for a value.
func (v *Visitor) recordConstraintImplementation(constraint types.Type, typeArg types.Type) {
	recording := v.recordingConstraint
	v.recordingConstraint = true
	v.convertToInterfaceType(constraint, typeArg, "")
	v.recordingConstraint = recording
}

// convertToProjectedInterfaceType is convertToInterfaceType for a PROJECTED generic constraint: the
// interface to RECORD and RENDER is `interfaceType`, and the one to ask the SATISFACTION question of
// is `checkType`. They are the same type everywhere else, which is why convertToInterfaceType passes
// one value twice.
//
// ⚠ The two diverge for exactly one shape, and the divergence is Go's, not a convenience. A
// projected constraint closes over a SIBLING's projection — crypto/mlkem's
// `decapsulationKey[encapsulationKey]`, where Go's own instantiation is
// `decapsulationKey[*EncapsulationKey768]` — and the projected form is satisfied by NO Go type:
// its `EncapsulationKey() E` returns the interface where the concrete method returns the pointer,
// and Go has no return covariance. Asking `types.Implements` of the projected form therefore answers
// false for a row the Go checker already admitted, which gates off recordableBase and with it BOTH
// the [GoImplement] record and the adapter-construction arm — so the call site is emitted bare and
// the row fails CS0407 with nothing in the log to say why.
//
// C# is where the projection is sound: the generated adapter implements the CLOSED interface, so the
// name that is recorded and referenced must be the projected one. Record the projection, check the
// instantiation. This is the same split funcResultProjectionChecked already carries one level up,
// and the reason it is threaded here rather than re-derived is that the two forms cannot be
// recovered from one another — the projection is lossy in exactly the direction that matters.
func (v *Visitor) convertToProjectedInterfaceType(interfaceType types.Type, checkType types.Type, targetType types.Type, exprResult string) string {
	return v.convertToInterfaceTypeSlot(interfaceType, checkType, targetType, exprResult)
}

// unaliasPointerElem returns *T for a pointer to an alias of T, and t unchanged otherwise.
func unaliasPointerElem(t types.Type) types.Type {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		if _, isAlias := ptr.Elem().(*types.Alias); isAlias {
			return types.NewPointer(types.Unalias(ptr.Elem()))
		}
	}

	return t
}

// unaliasTypeArgs returns a generic type's instance with each argument that is an alias replaced by the type it names.
func unaliasTypeArgs(t types.Type) types.Type {
	named, ok := t.(*types.Named)

	if !ok || named.TypeArgs().Len() == 0 {
		return t
	}

	args := make([]types.Type, named.TypeArgs().Len())
	changed := false

	for i := range args {
		args[i] = types.Unalias(named.TypeArgs().At(i))
		changed = changed || args[i] != named.TypeArgs().At(i)
	}

	if !changed {
		return t
	}

	if instance, err := types.Instantiate(nil, named.Origin(), args, false); err == nil {
		return instance
	}

	return t
}

// selfConstrainedInterfaceProxy is the constraint proxy that holds a pointer in an interface that constrains its type parameter by
// itself: a *S in a Keyed[*S], with `type Keyed[T Keyed[T]] interface{ ... }`. The interface's type argument renders as the
// proxy there, so `Keyed<SжKeyed>` is what the proxy implements; it holds the box as an adapter does, and an adapter for the pair
// would take its name.
func (v *Visitor) selfConstrainedInterfaceProxy(interfaceType, targetType types.Type) (string, bool) {
	iface, ok := interfaceType.(*types.Named)

	if !ok || !types.IsInterface(iface) || iface.TypeArgs().Len() != 1 || !types.Identical(iface.TypeArgs().At(0), targetType) {
		return "", false
	}

	constraint, ok := types.Unalias(iface.Origin().TypeParams().At(0).Constraint()).(*types.Named)

	if !ok || constraint.Origin() != iface.Origin() {
		return "", false
	}

	return v.constraintProxyArg(iface, 0)
}

// convertToInterfaceTypeSlot is convertToInterfaceType's body; see that function for the
// type-parameter split it sits behind.
func (v *Visitor) convertToInterfaceTypeSlot(interfaceType types.Type, checkType types.Type, targetType types.Type, exprResult string) string {
	// A type ALIAS is TRANSPARENT — `type Expr = ast.Expr` names the type ast.Expr already names —
	// but a SPELLING is not a type, and every name composed below is GENERATOR-FACING: the
	// `[assembly: GoImplement<Src, Iface>]` record, and the `<pkg>_<Src>ᴠ<Iface>` adapter class the
	// cast site references. go2cs-gen composes that class name from the RESOLVED SYMBOL, never from
	// the spelling the record carries, so a spelling that is not the type's own name puts the two
	// sides on different names — the cast site references a class the generator never emits (CS0246).
	// Resolve both operands to the type itself, once, so the record and the reference agree by
	// construction. (Five sites below already reach through the alias ad hoc to get at the named
	// type; doing it at the entry is that same move made total.)
	//
	// go/types' `rangeStmt` is the archetype: it declares `type Expr = ast.Expr` function-locally,
	// which lifts to `rangeStmt_Expr`, and `check.errorf(lhs[i], …)` then composed
	// `ast_rangeStmt_Exprᴠpositioner` against the generator's `ast_Exprᴠpositioner`. The defect is
	// older than the lift that exposed it: ANY alias whose name differs from its target's — a
	// package-level `type E = ast.Expr` just as much — mismatched the same way. It stayed invisible
	// only because the pre-lift local alias happened to be spelled exactly like its target.
	interfaceType, checkType, targetType = types.Unalias(interfaceType), types.Unalias(checkType), types.Unalias(targetType)

	// Unalias is SHALLOW: a POINTER to an alias is not itself an alias, so `&syncmap.Map{}` (with
	// `type Map = sync.Map` in x/sync's syncmap) kept its element spelled through the alias. The
	// record then fell through to that spelling (`GoImplement<…syncmap.Map, mapInterface>`) while
	// the cast site named the generator's `sync_Mapж…` class (CS0246). Reach through the pointer
	// too; a pointer whose element is not an alias is left exactly as it was.
	checkType, targetType = unaliasPointerElem(checkType), unaliasPointerElem(targetType)

	// And inside a generic interface's argument list: `Num[Decimal128]`, with `type Decimal128 = decimal128.Num`, is the
	// interface that `Num[decimal128.Num]` names, and two records of one pair implement it twice (CS8646).
	interfaceType = unaliasTypeArgs(interfaceType)

	// The same holds one level up for a DEFINED type over a named interface (`type source io.Reader`): it is a
	// `global using` alias, so the interface a value converts to is the one that alias names. Spelled by its Go name
	// the record was `GoImplement<strings.Reader, source>` and the cast `strings_Readerжsource`, a class go2cs-gen
	// writes under the target's name (CS0246).
	interfaceType = interfaceAliasTarget(interfaceType)

	// An interface written in place over a type parameter is the generic interface it lifts to, at this site's
	// arguments (`held_s<nint>`).
	if v.liftDerivesFieldInterface(interfaceType, targetType) {
		return exprResult
	}

	interfaceType, targetType = v.anonymousInterfaceNamed(interfaceType), v.anonymousInterfaceNamed(targetType)

	if proxy, ok := v.selfConstrainedInterfaceProxy(interfaceType, targetType); ok {
		if exprResult == "" {
			return ""
		}

		return fmt.Sprintf("new %s(%s)", proxy, exprResult)
	}

	interfaceTypeName := v.interfaceSlotTypeName(interfaceType)

	targetTypeName := convertToCSTypeName(v.getFullyQualifiedTypeName(targetType, false))

	// A constraint with a type term beside its methods (`interface{ ~string; String() string }`) is arity 0 in
	// Go but lifts to a generic C# interface over its implementer (`Stringer<ΔT>`, visitInterfaceType), and a
	// type argument meets it only where `where T : Stringer<T>` is checked, as `Mode : Stringer<Mode>`. Name the
	// record that way, the form a Go-generic constraint's record already takes (`Lesser<age>`); written bare,
	// it named an interface of the wrong arity (CS0305) and go2cs-gen implemented it with ΔT unbound.
	// Records are KEYED on the interface without that argument (recordKeyInterfaceName): the argument is the
	// record's own target, and a consumer spells it qualified (`Stringer<go.lib_package.Kind>`) where the
	// declaring package writes it bare (`Stringer<Kind>`), so a keyed lookup of the library's record would miss
	// and the consumer would record the pair a second time.
	recordKeyInterfaceName := interfaceTypeName

	// Such a constraint is no type a value can have, so a type C# cannot make implement it needs no adapter to it, which
	// could not carry the term's operators (CS0535). The type parameter takes a shape witness there.
	if iface, ok := interfaceType.Underlying().(*types.Interface); ok && constraintWithoutMethods(iface) != nil && shapeWitnessTakesValuePair(v.pkg, targetType, interfaceType) {
		return exprResult
	}

	if constraintInterfaceTakesImplementer(interfaceType) {
		interfaceTypeName = fmt.Sprintf("%s<%s>", interfaceTypeName, targetTypeName)

		packageLock.Lock()
		implementerConstraintRecords.Add(interfaceTypeName)
		packageLock.Unlock()
	}

	// Register the interface's DECLARED embeds so the inheritance PRUNE sees CROSS-ASSEMBLY
	// relations too — elf's errorReader records both io.ReadSeeker and io.Reader; C#'s
	// ReadSeeker : Reader (structural inheritance emitted at io's own declaration) makes the
	// two value-form partials implement Reader.Read twice (CS0111 + CS8646) unless the
	// subsumed record prunes. interfaceInheritances was only populated at LOCAL interface
	// declarations (visitInterfaceType), so a foreign base was invisible here.
	if named, ok := types.Unalias(interfaceType).(*types.Named); ok {
		if iface, ok := named.Underlying().(*types.Interface); ok && iface.NumEmbeddeds() > 0 {
			var embeds []string

			for ei := range iface.NumEmbeddeds() {
				if embNamed, ok := types.Unalias(iface.EmbeddedType(ei)).(*types.Named); ok {
					if _, isIface := embNamed.Underlying().(*types.Interface); isIface {
						embeds = append(embeds, convertToCSTypeName(v.getFullyQualifiedTypeName(embNamed, false)))
					}
				}
			}

			if len(embeds) > 0 {
				packageLock.Lock()

				if existing, ok := interfaceInheritances[interfaceTypeName]; ok {
					for _, embed := range embeds {
						existing.Add(embed)
					}
				} else {
					interfaceInheritances[interfaceTypeName] = hashset.NewHashSet(embeds)
				}

				packageLock.Unlock()
			}
		}
	}

	// A value of TYPE-PARAMETER type converted to an interface its constraint does not reach in C#
	// (`var s fmt.Stringer = v` under `T interface{ String() string }`, or `var n namer = v` under a constraint
	// with more methods than namer and no embed of it): C# checks the constraint nominally, so the bare value
	// is CS0266 and an explicit cast an InvalidCastException, and no [GoImplement] record can name the
	// dynamic type the body never sees. The value goes through `any` and golib's run-time interface assert,
	// which binds the dynamic type's methods from its own assembly, as `any(v).(namer)` already does. A NULL
	// stays null (`?.`): an interface type argument holding nil is Go's nil interface after the conversion too,
	// where the assert would panic on it. A TYPE-PARAMETER target (`U(v)`) is not an interface value at all and
	// keeps its own route.
	//
	// An UNERASED pointer-core type parameter (unerasedPointerCore) takes the same route whatever its constraint
	// embeds: its `where` clause was dropped with the pointer term, so it reaches nothing in C#. zap's objectValues
	// passes `var p P = &os[i]` to AppendObject(ObjectMarshaler) under `P interface{ *T; ObjectMarshaler }` (CS1503).
	// A nil P is the typed nil ж<T>, which OrTypedNilOf gives the assert as Go's non-nil interface over a nil pointer.
	//
	// So does an ERASED one with no shape witness beside it (shapeWitnessUnwitnessedPointerMethods): it renders as the
	// box ж<S> of an unknown S, which implements nothing in C# statically, and the dynamic type binds *S's methods at
	// run time. x/tools' inspector.All, which only its importers instantiate, is the shape (CS1503 in the x/text
	// census, before the conversion was refused).
	//
	// So does a WITNESSED one (a selected position of the declaration being emitted, witness parameter or not): its C#
	// clause is dropped, so it is the box or the value itself and implements nothing statically, and its dynamic type
	// binds the methods at run time. client-go's gentype returns its T as runtime.Object; without this the cast was
	// an explicit C# cast the box fails at run time, or no conversion at all (CS0266).
	if tp, ok := targetType.(*types.TypeParam); ok && exprResult != "" && v.typeParamConvertsDynamically(tp, interfaceType) {
		return fmt.Sprintf("((any)(%s).OrTypedNilOf())?._<%s>()", exprResult, v.getCSharpTypeName(interfaceType))
	}

	if targetTypeName == "" || targetTypeName == "nil" || targetTypeName == "any" {
		return exprResult
	}

	// A DEFINED type over a named interface (`type breakoutError error`) is emitted as a `global using` alias of that
	// interface, so in C# the two are ONE type and converting between them is the identity. Without this the pair was
	// recorded (`GoImplement<breakoutError, error>`) and wrapped in a value adapter `breakoutErrorᴠerror` that
	// go2cs-gen never writes for an interface source (CS0246; moby/go-archive's breakoutError).
	if types.Identical(interfaceAliasTarget(interfaceType), interfaceAliasTarget(targetType)) {
		return exprResult
	}

	var prefix string
	pointerTarget := false

	if strings.HasPrefix(targetTypeName, PointerPrefix+"<") {
		targetTypeName = targetTypeName[3 : len(targetTypeName)-1]
		pointerTarget = true
		prefix = PointerDerefOp
	}

	// An interface-to-interface conversion is sometimes satisfied by the C# inheritance
	// emitted at the source interface declaration (structural bases — see
	// getStructuralInterfaceBases). When the target interface is declared downstream in a
	// different package, though, the source interface cannot inherit it retroactively; record
	// a generated interface adapter and wrap the value at the conversion site
	// (interfaceSourceTakesAdapter decides which).
	targetIsIface, _ := isInterface(targetType)

	// An OPEN generic target — the receiver's own instantiation cast to an interface INSIDE its
	// generic method (`return newBoringPrivateKey(c, …)` with `c *nistCurve[Point]`, crypto/ecdh) —
	// still needs its CONVERSION emitted (wrapped in the generic adapter `nistCurveжCurve<Point>`,
	// which the CLOSED per-instantiation records already generate), but must NOT be RECORDED as an
	// implementation: recording it emits `[assembly: GoImplement<nistCurve<Point>, Curve>]` carrying
	// the type PARAMETER `Point` in an assembly-attribute type argument, where it is out of scope
	// (CS0246). So this flag gates only the record below, not `recordable` (the conversion gate).
	targetIsOpenGeneric := false

	{
		openTarget := targetType

		if ptr, ok := types.Unalias(openTarget).(*types.Pointer); ok {
			openTarget = ptr.Elem()
		}

		if named, ok := types.Unalias(openTarget).(*types.Named); ok {
			local := named.Obj().Pkg() == v.pkg

			for i := 0; i < named.TypeArgs().Len(); i++ {
				arg := named.TypeArgs().At(i)

				// `box[[]T]{…}` is as open as `box[T]{…}`: a closed record of it would name T.
				if _, isParam := arg.(*types.TypeParam); isParam || local && mentionsTypeParam(arg, map[types.Type]bool{}) {
					targetIsOpenGeneric = true
					break
				}
			}

			// A FUNCTION-LOCAL type of a generic function lifts over the parameters it mentions (localTypeArgs), which
			// Go spells nowhere: `wrap{…}` is `localWrapped_wrap<T>{…}`, as open as `gval[T]{…}`. Recorded closed, it
			// wrote `GoImplement<localWrapped_wrap<T>, …>` with T unbound (CS0246).
			// So is `box[int]{…}` of a local type with parameters of its own, `f_box<T, nint>` (localGenericOuterParams).
			if !targetIsOpenGeneric && (len(v.localTypeArgs(named)) > 0 || len(v.localGenericOuterParams(named)) > 0) {
				targetIsOpenGeneric = true
			}
		}
	}

	recordableInterface, convertsAtRunTime, genericSourceRecord, genericSourceOpen := v.interfaceSourceTakesAdapter(interfaceType, targetType, interfaceTypeName, targetTypeName, pointerTarget, exprResult != "")

	// A concrete-target record must be REAL: a [GoImplement] pair generates a partial-struct /
	// adapter whose members forward to the target's like-named methods, so the recorded form's Go
	// method set (T for a value record, *T for a ж<T> record — targetType already carries the
	// pointer) must actually satisfy the interface. Every conversion the Go checker admitted
	// passes trivially; the gate only drops a pair a caller composed from MISMATCHED types —
	// net/http's `err = http2GoAwayError{ErrCode: …}`: the keyed composite's sparse-array ident
	// context leaked the error LHS onto the ErrCode FIELD value and recorded
	// GoImplement<http2ErrCode, error>, whose generated Error() forwarded to a method http2ErrCode
	// does not have (CS0103). Folding the gate into recordableBase also suppresses the matching
	// adapter-wrapping emissions below — a wrap referencing a never-generated adapter is CS0246.
	// A type-param-carrying target (the open-generic receiver conversion, crypto/ecdh) skips the
	// check — types.Implements is undefined for uninstantiated generics, and that arm's emission
	// must stay (its record is already excluded by targetIsOpenGeneric).
	recordSatisfiesIface := true

	if iface, ok := checkType.Underlying().(*types.Interface); ok && !iface.Empty() && !typeContainsTypeParams(targetType) {
		recordSatisfiesIface = types.Satisfies(targetType, iface)
	}

	// The unexported methods the value meets by promotion from another package, whose calls the adapter cannot compose from
	// the names alone: each travels in a record of its own (foreignPromotionRecord.go).
	foreignPromotions := v.spellOpenSignatures(foreignUnexportedPromotions(targetType, checkType, v.pkg))

	recordableBase := !targetIsIface && recordSatisfiesIface &&
		interfaceTypeName != "" && interfaceTypeName != "nil" &&
		interfaceTypeName != targetTypeName &&
		interfaceTypeName != "any" &&
		!strings.Contains(targetTypeName, "interface{")

	// A type that an internal `_test.go` file declares, converted in the external suite, is another Go package's type, but
	// both compile into the one test assembly, and there the bridge class declares it. go2cs-gen writes such a pair where a
	// local one is written, on the type itself, so it is recorded and named as a local one
	// (splitWhiteboxVariantRecords puts the record where that class is the file's own).
	bridgeTarget := v.whiteboxBridgePkg(targetType) != nil

	recordable := recordableBase && (v.isLocalImplType(targetType) || bridgeTarget)

	// One instantiation of a generic type of this package, converted to a non-generic interface whose method names
	// the type's own type parameter, is carried by a CLOSED adapter class (closedCarrier.go). Every other pair
	// answers closedCarrierNone here and keeps the route below unchanged.
	closedCarrier := closedCarrierNone

	if recordable {
		declaringPkg := v.pkg

		if bridgeTarget {
			declaringPkg = v.whiteboxBridgePkg(targetType)
		}

		closedCarrier = closedCarrierRouteOf(targetType, interfaceType, declaringPkg)
	}

	// A VALUE conversion of a FOREIGN type to a LOCAL interface (os.Signal is DOWNSTREAM
	// of syscall.Signal - neither assembly can partial the other) records too: the
	// generator emits a local VALUE ADAPTER class wrapping a COPY (Go value semantics)
	// instead of the impossible foreign partial (exec_posix p.Signal(Kill), CS1503).
	// Gate to a NAMED foreign type - tuples/other shapes must not record (the first cut
	// wrapped a destructured tuple result in a phantom adapter). The -tests
	// production-under-test package is carved out (B4/B5): its types are a foreign Go
	// PACKAGE but compile into the SAME test assembly, so the generator takes the
	// partial-struct route for them and a ᴠ value-adapter class is never emitted —
	// referencing one is CS0246 (sort_test's `sort_IntSliceᴠInterface`).
	targetIsForeignNamed := false
	targetIsSameAssemblyForeign := false

	// The WHITE-BOX bridge's own PRODUCTION-declared target: the same GO package (so every
	// pkg != v.pkg gate below reads it as local) but a CLOSED referenced C# assembly, which the
	// generator cannot partial — it emits a per-interface ᴠ VALUE ADAPTER for it, exactly as for
	// any other foreign struct.
	whiteboxProductionTarget := false

	if named, ok := types.Unalias(targetType).(*types.Named); ok {
		whiteboxProductionTarget = v.whiteboxProductionObject(named.Obj())

		if pkg := named.Obj().Pkg(); pkg != nil && pkg != v.pkg && !bridgeTarget {
			if v.isSameAssemblyPkg(pkg) {
				targetIsSameAssemblyForeign = true
			} else {
				targetIsForeignNamed = true
			}
		}
	}

	recordableValueForeign := recordableBase && !pointerTarget && targetIsForeignNamed && !v.isLocalImplType(targetType) && v.isLocalImplType(interfaceType)

	// The white-box production target takes that same route. Both consequences matter and only
	// the pair together is correct: the cast site must CONSTRUCT the adapter, and the record must
	// be EXEMPT from the interface-inheritance prune — which is sound only for the partial-struct
	// shape of one type carrying one interface list. encoding/binary is the corpus instance.
	// `TestByteOrder` casts `BigEndian`/`LittleEndian` to its function-local `byteOrder`, which
	// EMBEDS the production `ByteOrder`, so `bigEndian → ByteOrder` was recorded and then pruned
	// as covered — true while the recompile model merged a `bigEndian : TestByteOrder_byteOrder`
	// partial into the local declaration, false once production is a referenced assembly. Every
	// `Read(r, BigEndian, data)` in the suite then failed CS1503 (~30 sites).
	if recordableBase && !pointerTarget && whiteboxProductionTarget {
		if named, ok := types.Unalias(targetType).(*types.Named); ok {
			if pkg := named.Obj().Pkg(); pkg != nil {
				ifacePkgName := pkg.Name()

				if ifaceNamed, ok := types.Unalias(interfaceType).(*types.Named); ok {
					if ifacePkg := ifaceNamed.Obj().Pkg(); ifacePkg != nil {
						ifacePkgName = ifacePkg.Name()
					}
				}

				key := implementRecordKey(pkg.Name(), targetTypeName, recordKeyInterfaceName, ifacePkgName)

				// The PRODUCTION assembly already implements the pair (its package_info.cs carries
				// the value record, loaded when the reference model bound it as an ordinary import),
				// so the bare value converts implicitly and a second adapter is dead machinery.
				// Trustworthy only if the production assembly realized the pair as a partial struct
				// (valueRecordRealizesAsPartialStruct).
				packageLock.Lock()
				productionImplements := importedValueImplements.Contains(key) && !implementRecordKeyNamesAnotherPackage(pkg, interfaceType, key)
				packageLock.Unlock()

				recordableValueForeign = !(productionImplements && valueRecordRealizesAsPartialStruct(targetType))
			}
		}
	}

	// The POINTER twin of the arm above. The white-box bridge is the SAME Go package as production,
	// so a `*prodT → prodIface` cast inside an internal `_test.go` reads as local and records the pair
	// again — but production is a REFERENCED assembly that already generated the ж adapter from its
	// OWN record, and `InternalsVisibleTo <assembly>.tests` makes even an unexported one reachable. The
	// duplicate record mints a SECOND adapter class under a test anchor, and that copy resolves its
	// forwarding members in the TEST class's scope: context's internal test converts
	// `*cancelCtx`/`*timerCtx` to `canceler` for the `contains(pc.children, …)` map key, and the
	// duplicate bound `Done` to the unrelated `afterFuncContext.Done` extension (CS1929) while emitting
	// `cancel` with an EMPTY body — a silently degraded override, not merely a build error.
	//
	// Suppressing only the RECORD is what fixes it: resolveAdapterNameMarkers resolves a pair that
	// reached no record to the unqualified name it would have had, which is production's own
	// `<prodClass>.<T>ж<Iface>` — so the cast site references the real adapter with no other change.
	// Gated on production actually carrying the pair (its package_info.cs is loaded by
	// convertTestVariant), never assumed: a pair only the test converts still needs its local record.
	productionPointerImplemented := false

	if recordable && pointerTarget {
		// The pointer target arrives as the *types.Pointer, so whiteboxProductionTarget (computed
		// from the unwrapped VALUE form above) is structurally false here — unwrap and ask directly.
		namedTarget := targetType

		if ptr, ok := types.Unalias(namedTarget).(*types.Pointer); ok {
			namedTarget = ptr.Elem()
		}

		if named, ok := types.Unalias(namedTarget).(*types.Named); ok && v.whiteboxProductionObject(named.Obj()) {
			if pkg := named.Obj().Pkg(); pkg != nil {
				ifacePkgName := pkg.Name()

				if ifaceNamed, ok := types.Unalias(interfaceType).(*types.Named); ok {
					if ifacePkg := ifaceNamed.Obj().Pkg(); ifacePkg != nil {
						ifacePkgName = ifacePkg.Name()
					}
				}

				// Composed through implementRecordKey so this use side can never drift from the
				// loader's spelling; its canonicalization also subsumes the earlier global::-strip
				// (a `global::go` segment never carries the package suffix, so the segment scan
				// drops it) — the duplicate-adapter/empty-cancel-body regression stays fixed.
				key := implementRecordKey(pkg.Name(),
					getCoreSanitizedIdentifier(named.Obj().Name()), recordKeyInterfaceName, ifacePkgName)

				// A CLOSED instance of a production GENERIC type (client-go's `&typedResourceEventHandler[*v1.Pod]{}`
				// in tools/cache's internal test, `&delayingType[any]{}` in util/workqueue's) is carried by the
				// production record of the OPEN pair, `GoImplement(typeof(typedResourceEventHandler<,>), …)`, which
				// importedPointerImplements does not hold. Missing it, the test recorded the closed instance again;
				// go2cs-gen gave that record a CLOSED non-generic adapter, while this cast trails the type arguments
				// for a generic one (CS0308). The open set's key drops the interface's type arguments, as the record
				// does (importedOpenPointerImplements).
				openKey := ""

				if named.TypeArgs().Len() > 0 {
					openKey = implementRecordKey(pkg.Name(), getCoreSanitizedIdentifier(named.Obj().Name()),
						stripAdapterInterfaceTypeArgs(recordKeyInterfaceName), ifacePkgName)
				}

				packageLock.Lock()
				productionPointerImplemented = importedPointerImplements.Contains(key) && !implementRecordKeyNamesAnotherPackage(pkg, interfaceType, key)

				if !productionPointerImplemented && openKey != "" {
					productionPointerImplemented = importedOpenPointerImplements.Contains(openKey) && !implementRecordKeyNamesAnotherPackage(pkg, interfaceType, openKey)
				}

				packageLock.Unlock()
			}
		}
	}

	// An internal test's cast of a CLOSED instance of a production GENERIC that production's records do not carry (a
	// test-declared interface, a production interface production never converts the type to, or a generic interface).
	// The test assembly records the pair, and go2cs-gen, for whom production's struct is foreign, gives a closed record
	// one NON-generic class named without type arguments, `n2_boxжsizer`, while the cast named it as a local generic's
	// adapter with the arguments trailing (CS0308), and two instances composed that one class twice
	// (CS0102/CS0111/CS0579/CS8646). So the test treats the pair as the foreign route does (foreignGenericAdapterIsOpen):
	// a pair every instantiation satisfies the same way records the DEFINITION, and its ONE generic adapter takes the
	// arguments; any other keeps the closed record, and the cast names the closed class bare.
	whiteboxGenericInstance, whiteboxGenericOpen, whiteboxGenericPkgName := false, false, ""

	if recordable && pointerTarget && !productionPointerImplemented && !targetIsOpenGeneric {
		namedTarget := targetType

		if ptr, ok := types.Unalias(namedTarget).(*types.Pointer); ok {
			namedTarget = ptr.Elem()
		}

		if named, ok := types.Unalias(namedTarget).(*types.Named); ok && named.TypeArgs().Len() > 0 && v.whiteboxProductionObject(named.Obj()) {
			whiteboxGenericInstance = true
			whiteboxGenericOpen = shapeWitnessArity(named.Origin().Obj()) == 0 && foreignGenericAdapterIsOpen(named, interfaceType)
			whiteboxGenericPkgName = named.Obj().Pkg().Name()
		}
	}

	// A LOCAL NAMED FUNC type's VALUE record also generates a per-interface adapter CLASS — a C#
	// delegate cannot be a partial struct, so the generator takes the `<src>ᴠ<iface>` route (see the
	// emission arm below, and flag's generated funcValue-...-Value-val.g.cs). It therefore needs the
	// SAME exemption from the interface-inheritance prune as the ж<T> and foreign-value forms: the
	// cast site references the adapter for the EXACT interface it targets. flag's boolFuncValue is
	// recorded against BOTH boolFlag and Value (boolFlag EMBEDS Value), so the prune dropped the
	// subsumed Value pair as "covered by inheritance" — true for a partial struct that folds the base
	// into one interface list, FALSE for a per-interface adapter class — and flag.cs's
	// `new boolFuncValueᴠValue(…)` lost its type (CS0246). Computed independently of exprResult: the
	// record-only probe paths record the same pair, and the exemption must hold wherever it lands.
	recordableValueLocalFunc := false

	if recordable && !pointerTarget {
		if named, ok := types.Unalias(targetType).(*types.Named); ok {
			if _, isSig := named.Underlying().(*types.Signature); isSig {
				recordableValueLocalFunc = true
			}
		}
	}

	// A VALUE conversion where BOTH sides are FOREIGN (encoding/binary's `BigEndian` passed as
	// binary.ByteOrder from debug/plan9obj): when the defining assembly already implements the
	// pair (its package_info carries the value-form GoImplement record), the bare value converts
	// implicitly — otherwise record the pair locally so the generator emits the LOCAL value
	// adapter for the foreign struct (same route as the local-interface case above).
	if recordableBase && !pointerTarget && targetIsForeignNamed && !v.isLocalImplType(interfaceType) {
		if named, ok := types.Unalias(targetType).(*types.Named); ok {
			if pkg := named.Obj().Pkg(); pkg != nil && pkg != v.pkg {
				// The interface side of the key is the CANONICAL class-relative name — the
				// simple name collides across same-named interfaces (image's
				// Paletted→image.Image record must not satisfy a Paletted→draw.Image cast; see
				// canonicalImplementRecordIfaceName). A dotless render qualifies with the
				// INTERFACE's own package (not the target struct's).
				ifacePkgName := pkg.Name()

				if ifaceNamed, ok := types.Unalias(interfaceType).(*types.Named); ok {
					if ifacePkg := ifaceNamed.Obj().Pkg(); ifacePkg != nil {
						ifacePkgName = ifacePkg.Name()
					}
				}

				key := implementRecordKey(pkg.Name(), targetTypeName, recordKeyInterfaceName, ifacePkgName)

				packageLock.Lock()
				foreignValueImplExists := importedValueImplements.Contains(key) && !implementRecordKeyNamesAnotherPackage(pkg, interfaceType, key)
				packageLock.Unlock()

				// A record the declaring assembly realized as an adapter CLASS rather than as a
				// partial struct (a named FUNC type) gives the consumer nothing to convert
				// through — keep the LOCAL record, and the local adapter with it.
				if !foreignValueImplExists || !valueRecordRealizesAsPartialStruct(targetType) {
					recordableValueForeign = true
				}
			}
		}
	}

	// A VALUE conversion of the PRODUCTION-UNDER-TEST package's type from an EXTERNAL test file
	// (sort_test's `Sort(IntSlice(data))`, B4/B5): the type's declaration compiles into this
	// same test assembly, so the pair is realized by the partial-struct route — record it
	// (production-qualified, so the metadata write anchors it to the production class where the
	// declaration lives) unless the production package already records the pair itself (its
	// package_info.cs pairs are loaded by convertTestVariant), and let the cast site fall
	// through to the plain value emission the production package's own local casts use.
	recordableValueSameAssembly := false

	if recordableBase && !pointerTarget && targetIsSameAssemblyForeign {
		if named, ok := types.Unalias(targetType).(*types.Named); ok {
			if pkg := named.Obj().Pkg(); pkg != nil {
				ifacePkgName := pkg.Name()

				if ifaceNamed, ok := types.Unalias(interfaceType).(*types.Named); ok {
					if ifacePkg := ifaceNamed.Obj().Pkg(); ifacePkg != nil {
						ifacePkgName = ifacePkg.Name()
					}
				}

				key := implementRecordKey(pkg.Name(), targetTypeName, recordKeyInterfaceName, ifacePkgName)

				packageLock.Lock()
				recordableValueSameAssembly = !(importedValueImplements.Contains(key) && !implementRecordKeyNamesAnotherPackage(pkg, interfaceType, key) && valueRecordRealizesAsPartialStruct(targetType))
				packageLock.Unlock()
			}
		}
	}

	if recordableInterface && !targetIsOpenGeneric && !genericSourceOpen {
		packageLock.Lock()

		if implementations, exists := interfaceImplementations[interfaceTypeName]; exists {
			implementations.Add(targetTypeName)
		} else {
			interfaceImplementations[interfaceTypeName] = hashset.NewHashSet([]string{targetTypeName})
		}

		// An interface-sourced pair generates a distinct `<src>ᴠ<iface>` adapter class the
		// cast site references — exempt it from the interface-inheritance prune.
		adapterClassImplementations.Add(interfaceTypeName + "|" + targetTypeName)

		packageLock.Unlock()
	}

	// The OPEN generic-source pair is recorded by both definitions, `GoImplement(typeof(ifc.Getter<>), typeof(Nower<>))`
	// (the target's own name when it is not generic), whatever the instantiation or type parameter at this site: one
	// record for every conversion of the pair, from which go2cs-gen writes the one generic adapter.
	if recordableInterface && genericSourceOpen {
		if recordName, ok := v.openGenericImplementRecordName(targetType, targetTypeName); ok {
			packageLock.Lock()

			if implementations, exists := interfaceImplementations[genericSourceRecord]; exists {
				implementations.Add(recordName)
			} else {
				interfaceImplementations[genericSourceRecord] = hashset.NewHashSet([]string{recordName})
			}

			adapterClassImplementations.Add(genericSourceRecord + "|" + recordName)

			packageLock.Unlock()
		}
	}

	// An OPEN generic target of a LOCAL generic type, converted to an interface with no type parameters, is
	// recorded by its DEFINITION: `[assembly: GoImplement(typeof(sliceIter<>), typeof(Iter), Pointer = true)]`.
	// The conversion is written once for every instantiation (`return &sliceIter[T](values)` inside NewIter[T],
	// gojq), so a closed record can stand in only when some cast in the package happens to instantiate the
	// pair, and none does for a generic its package never instantiates or one reached through a type-parameter
	// chain. go2cs-gen keys the adapter (or the value partial) by the open definition plus the interface, so an
	// open record and closed records of one pair generate one adapter (crypto/ecdh's nistCurve has both).
	// Two cases keep today's behavior, with no record:
	//   - a FOREIGN generic: go2cs-gen keys a foreign generic's adapter per CLOSED instantiation, so a
	//     definition record has no adapter shape to land in;
	//   - an interface over T (`Seq[T]`): the adapter would need a mapping from the interface's type
	//     parameters to the struct's, which this record does not carry.
	if targetIsOpenGeneric && recordable && !productionPointerImplemented && !typeContainsTypeParams(interfaceType) && len(v.localTypeArgs(interfaceType)) == 0 && len(v.localGenericOuterParams(interfaceType)) == 0 {
		if recordName, ok := v.openGenericImplementRecordName(targetType, targetTypeName); ok {
			if pointerTarget {
				recordName = PointerPrefix + "<" + recordName + ">"
			}

			packageLock.Lock()

			if implementations, exists := interfaceImplementations[interfaceTypeName]; exists {
				implementations.Add(recordName)
			} else {
				interfaceImplementations[interfaceTypeName] = hashset.NewHashSet([]string{recordName})
			}

			v.recordForeignPromotions(recordName, targetType, foreignPromotions)
			packageLock.Unlock()
		}
	}

	// The interface-over-T case has the shapes a definition record CAN carry: a LOCAL generic type converted to a generic
	// interface whose every type argument is one of the type's own type parameters. k8s.io/kube-openapi's pkg/cached
	// holds each: `valueFunc[T](fn)` (a named func type) and `Result[T]{…}` (a struct, by value) returned as `Value[T]`,
	// `&once[T]{…}` as `Value[T]` by pointer, and `&listMerger[T, V]{…}` as `Value[V]`, its SECOND parameter. go2cs-gen
	// constructs the interface definition over the type's parameters, so both sides are recorded by their definitions:
	// `[assembly: GoImplement(typeof(once<>), typeof(Value<>), Pointer = true)]`. An interface that takes the parameters
	// in order needs nothing more; any other choice of them is written out as InterfaceArguments, the position of the
	// type's parameter each interface argument names: `GoImplement(typeof(listMerger<,>), typeof(Value<>), Pointer =
	// true, InterfaceArguments = new[] { 1 })`. Without a record, a pair no cast in the package instantiates had no
	// adapter at all (CS0029 by value, CS0246 by pointer).
	//
	// An interface argument that is not a bare parameter (`once[T]` as `Value[[]T]`), or a target whose own argument is
	// not one (`box[[]T]` as `Value[[]T]`), has no position to name. The interface is read from the type's methods, over
	// the type's own parameters, and those are spelled by golib's placeholders (openInterfaceRecordName):
	// `GoImplement(typeof(once<>), typeof(Value<slice<go.golib.GoTypeParameter0>>))`.
	runtimeAdapter := false

	if targetIsOpenGeneric && (recordableValueLocalFunc || v.recordableLocalGenericValue(recordable, targetType)) && !productionPointerImplemented {
		if ifaceRecord, positions, targetPositions, ok := genericInterfaceRecordName(targetType, interfaceType, interfaceTypeName, v.localRecordTypeArgs(targetType), v.localTypeArgs(interfaceType)); ok {
			if !v.recordingConstraint && targetPositions == nil && len(v.localTypeArgs(targetType)) == 0 && len(v.localTypeArgs(interfaceType)) == 0 && !takesFirstInterfaceChoice(targetType, interfaceType) {
				runtimeAdapter = true
			} else if recordName, ok := v.openGenericImplementRecordName(targetType, targetTypeName); ok {
				if pointerTarget {
					recordName = PointerPrefix + "<" + recordName + ">"
				}

				packageLock.Lock()
				recordGenericInterfaceImplementation(ifaceRecord, recordName, positions, targetPositions)
				v.recordForeignPromotions(recordName, targetType, foreignPromotions)
				packageLock.Unlock()
			}
		} else if ifaceRecord, positions, ok := v.openInterfaceRecordName(targetType, interfaceType, interfaceTypeName); ok {
			if recordName, ok := v.openGenericImplementRecordName(targetType, targetTypeName); ok {
				if pointerTarget {
					recordName = PointerPrefix + "<" + recordName + ">"
				}

				packageLock.Lock()
				recordGenericInterfaceImplementation(ifaceRecord, recordName, positions, nil)
				v.recordForeignPromotions(recordName, targetType, foreignPromotions)
				packageLock.Unlock()
			}
		} else {
			runtimeAdapter = mentionsTypeParam(interfaceType, map[types.Type]bool{})
		}
	}

	// A type with NO type parameters converted to a generic interface over the enclosing function's (`return None{}` in
	// `func find[T any]() Option[T]`) is recorded as the type itself against the interface's definition,
	// `GoImplement(typeof(None), typeof(Option<>))`. A partial of None cannot name every Option<T>, so go2cs-gen writes
	// one adapter generic over the interface's parameters, by value (`NoneᴠOption<T>`) or by pointer (`NodeжOption<T>`),
	// and the cast site instantiates it. The closed route recorded `GoImplement<None, Option<T>>`, a type parameter in
	// an assembly attribute (CS0246).
	plainAdapterArguments := ""

	if recordableBase && !targetIsOpenGeneric && !productionPointerImplemented {
		var ifaceRecord string

		if ifaceRecord, plainAdapterArguments = v.plainTargetInterfaceAdapter(targetType, interfaceType, interfaceTypeName); plainAdapterArguments != "" {
			recordName := openGenericImplementRecordPrefix + targetTypeName + ")"

			if pointerTarget {
				recordName = PointerPrefix + "<" + recordName + ">"
			}

			packageLock.Lock()
			recordGenericInterfaceImplementation(ifaceRecord, recordName, nil, nil)
			v.recordForeignPromotions(recordName, targetType, foreignPromotions)
			packageLock.Unlock()
		}
	}

	// No class of this assembly can carry a target whose own arguments are fixed, `return Some[int]{3}` in `func f[T any]()
	// Option[T]`, nor one that fixes an argument of the interface, `return One{}` as a `Getter[K, int]`: the record would name
	// the function's type parameter in an assembly attribute (CS0246). Such a value takes the adapter that golib builds for an
	// assertion, `((any)new Some<nint>(3))._<Option<T>>()`, and so does one of a local generic type whose arguments the interface
	// does not take as they are, `Some[[]T]` as an Option[T], or not in the one choice that the record holds
	// (takesFirstInterfaceChoice).
	if recordableBase && !targetIsOpenGeneric && !productionPointerImplemented && plainAdapterArguments == "" && fixedTargetOfOpenInterface(targetType, interfaceType) {
		runtimeAdapter = len(v.localTypeArgs(targetType)) == 0
	}

	// A type of this package at fixed arguments has the one choice as well, and so has another package's in a generic function.
	// Another package's at fixed arguments has a class for each pair, by number (closedAdapterOrdinalMarker), and
	// so has a production type in its own package's test. A pair
	// recorded for a constraint needs the class: C# asks for a type that implements the interface.
	if !v.recordingConstraint && !whiteboxGenericInstance && recordableBase && len(v.localTypeArgs(targetType)) == 0 && len(v.localTypeArgs(interfaceType)) == 0 && !takesFirstInterfaceChoice(targetType, interfaceType) {
		named, _ := types.Unalias(promotionDeref(targetType)).(*types.Named)
		runtimeAdapter = runtimeAdapter || (named.Obj().Pkg() != v.pkg) == mentionsTypeParam(targetType, map[types.Type]bool{})
	}

	if runtimeAdapter {
		if exprResult == "" {
			return ""
		}

		if pointerTarget {
			exprResult = fmt.Sprintf("(%s).%s", exprResult, typedNilBoxAccessorFor(targetType))
		}

		return fmt.Sprintf("((any)(%s))._<%s>()", exprResult, v.getCSharpTypeName(interfaceType))
	}

	// A FOREIGN generic delegate or struct whose every instantiation satisfies the interface the same way takes ONE
	// generic value adapter over the definition, as the pointer arm's open foreign generic does (see
	// foreignGenericAdapterIsOpen): the record names the DEFINITION and the cast site instantiates the adapter. On the
	// closed route a second instantiation composed the same non-generic class again (CS0102/CS0111/CS0579/CS8646):
	// otel's metricdata `Histogram[int64]` and `Histogram[float64]`, both converted by value to the `Aggregation` marker.
	// A shape-witness carrier keeps the closed route: its C# definition carries witness parameters the instantiation's
	// Go arguments do not name.
	//
	// An instantiation at the enclosing function's own type parameters takes the same record and the same adapter,
	// instantiated at them: `*dest = metricdata.Sum[N]{...}` in otel's aggregations is `new metricdata_SumᴠAggregation<N>`.
	// The open target had neither the record nor the arguments (CS0246).
	openForeignGenericValue := false

	if recordableValueForeign && v.genericAdapterTypeArguments(targetType) != "" {
		if named, ok := types.Unalias(targetType).(*types.Named); ok && !isInterfaceType(named) && shapeWitnessArity(named.Origin().Obj()) == 0 {
			openForeignGenericValue = foreignGenericAdapterIsOpen(named, interfaceType)
		}
	}

	// A FOREIGN generic type converted INSIDE a generic function to a generic interface over the type's own parameters
	// (client-go's `ResourceEventHandlerFuncs[T]{…}` passed as `ResourceEventHandler[T]`, by value or by pointer) is
	// recorded by both DEFINITIONS in the consuming package, as the local open arm above records a local one:
	// `GoImplement(typeof(cache.HandlerFuncs<,>), typeof(cache.Handler<,>))`. go2cs-gen then writes ONE generic adapter
	// in this assembly, forwarding through the foreign package's extension host, and the cast site instantiates it at
	// its own arguments. With no record the value cast named the closed adapter of some other instantiation (CS1503) or
	// none (CS0246), and the pointer cast recorded the instantiation itself, carrying the function's type parameters
	// into an assembly attribute (CS0246). The pointer form records in the pointer arm below.
	//
	// The type argument may also be a COMPOSITE of the function's type parameters (`Box[[]U]` as `Getter[[]U]`), which
	// targetIsOpenGeneric does not see: that cast took the closed route and recorded `Box<slice<U>>`, the type parameter
	// in an assembly attribute again (CS0246), beside a cast naming the closed adapter (CS1503). It takes the open route
	// (foreignGenericInterfaceRecordName) and no closed record, as does a parameter inside a func type
	// (`Box[func() U]`), which typeContainsTypeParams does not walk: that cast recorded `Box<Func<U>>` (CS0246).
	//
	// A CLOSED instantiation takes the open route too, at its closed arguments (`new lib_StreamжBidi<nint, @string>`):
	// the closed adapter's name carries no type arguments, so two closed instantiations of one pair composed one class
	// twice (grpc's generic streams, CS0102/CS0111). The record helper confirms the pair at the definitions, which is
	// what leaves an argument-dependent pair (and a shape-witness carrier, `HandlerFuncs[*pod]`) on the closed route.
	foreignOpenInterface := v.foreignGenericInterfaceAdapterIsOpen(targetType, interfaceType, targetTypeName, interfaceTypeName, recordableBase)

	if foreignOpenInterface && !pointerTarget {
		if ifaceRecord, positions, ok := foreignGenericInterfaceRecordName(targetType, interfaceType, interfaceTypeName); ok {
			if recordName, ok := v.openGenericImplementRecordName(targetType, targetTypeName); ok {
				packageLock.Lock()
				recordGenericInterfaceImplementation(ifaceRecord, recordName, positions, nil)
				v.recordForeignPromotions(recordName, targetType, foreignPromotions)
				packageLock.Unlock()
			}
		}
	}

	if ((recordable && !productionPointerImplemented) || recordableValueForeign || recordableValueSameAssembly) && (!targetIsOpenGeneric || openForeignGenericValue) && !foreignOpenInterface && plainAdapterArguments == "" {
		// A POINTER-sourced cast records the ж<T>-wrapped name; the attribute emission unwraps
		// it to `GoImplement<T, Iface>(Pointer = true)`, which generates the IжAdapter wrapper
		// instead of the value-boxing partial struct (see convert-to-interface emission below).
		// An OPEN generic target is excluded here (its `<Point>` argument cannot appear in an
		// assembly attribute — CS0246) while still taking the adapter-wrapping conversion below.
		recordName := targetTypeName

		if pointerTarget {
			recordName = PointerPrefix + "<" + targetTypeName + ">"
		}

		if whiteboxGenericOpen {
			if openRecord, ok := v.openGenericImplementRecordName(targetType, targetTypeName); ok {
				recordName = PointerPrefix + "<" + openRecord + ">"
			} else {
				whiteboxGenericOpen = false
			}
		}

		if openForeignGenericValue {
			if openRecord, ok := v.openGenericImplementRecordName(targetType, targetTypeName); ok {
				recordName = openRecord
			} else {
				openForeignGenericValue = false
			}
		}

		packageLock.Lock()

		if implementations, exists := interfaceImplementations[interfaceTypeName]; exists {
			implementations.Add(recordName)
		} else {
			interfaceImplementations[interfaceTypeName] = hashset.NewHashSet([]string{recordName})
		}

		v.recordForeignPromotions(recordName, targetType, foreignPromotions)

		// A foreign-struct VALUE pair generates a distinct `<pkg>_<src>ᴠ<iface>` adapter class
		// the cast site references — exempt it from the interface-inheritance prune (a local
		// impl folds into the type's own partial-struct base list and still prunes; the
		// pointer-form record is already exempt there by its ж< prefix).
		if recordableValueForeign || recordableValueLocalFunc {
			adapterClassImplementations.Add(interfaceTypeName + "|" + recordName)
		}

		// A closed-carrier pair is written with `Closed = true`; its value form is an adapter class the cast site
		// names as well, so it takes the same prune exemption (the pointer form has it by its ж< prefix).
		if closedCarrier == closedCarrierClosed {
			closedCarrierImplementations.Add(closedCarrierPairKey(interfaceTypeName, recordName))

			if !pointerTarget {
				adapterClassImplementations.Add(interfaceTypeName + "|" + recordName)
			}
		}

		packageLock.Unlock()
	}

	if derivedInterfaceType, ok := interfaceType.Underlying().(*types.Interface); ok {
		if targetStructType, ok := targetType.(*types.Named); ok {
			// Iterate over methods of the derived interface looking for struct parameters
			for i := 0; i < derivedInterfaceType.NumMethods(); i++ {
				interfaceMethod := derivedInterfaceType.Method(i)
				interfaceMethodSignature, ok := interfaceMethod.Type().(*types.Signature)

				if !ok {
					continue
				}

				// Lookup matching receiver method for target struct by name, in the interface method's own package: an
				// unexported name of another package is not the one this package's type declares
				methodInfo, _, _ := types.LookupFieldOrMethod(types.NewPointer(targetStructType), true, interfaceMethod.Pkg(), interfaceMethod.Name())

				if methodInfo == nil {
					methodInfo, _, _ = types.LookupFieldOrMethod(targetStructType, true, interfaceMethod.Pkg(), interfaceMethod.Name())
				}

				if methodInfo == nil {
					continue
				}

				targetMethodSignature, ok := methodInfo.Type().(*types.Signature)

				if !ok {
					continue
				}

				// Iterate over parameters of the interface method
				totalParameters := interfaceMethodSignature.Params().Len()

				for j := 0; j < totalParameters; j++ {
					// Underlying() is used ONLY for the struct-KIND checks below — recording the
					// underlying's name stringifies a raw *types.Struct into Go-ish text
					// (`GoImplicitConv<struct{p printer}, …>` and a mangled anonymous decoder-state
					// monster in encoding/xml's package_info.cs — not valid C# attribute args).
					interfaceParamType := interfaceMethodSignature.Params().At(j).Type()
					targetParameterType := targetMethodSignature.Params().At(j).Type()

					// Check if targetParamType is a struct or a pointer to a struct
					if ptrType, ok := targetParameterType.Underlying().(*types.Pointer); ok {
						targetParameterType = ptrType.Elem()
					}

					if _, ok := targetParameterType.Underlying().(*types.Struct); ok {
						// Check if interfaceParamType is a struct or a pointer to a struct
						if ptrType, ok := interfaceParamType.Underlying().(*types.Pointer); ok {
							interfaceParamType = ptrType.Elem()
						}

						if _, ok := interfaceParamType.Underlying().(*types.Struct); ok {
							// Both interfaceParamType and targetParamType are structs, track implicit conversions
							interfaceParamTypeName := v.implicitConvStructTypeName(interfaceParamType)
							targetParamTypeName := v.implicitConvStructTypeName(targetParameterType)

							// An IDENTICAL pair (the interface and target methods share the
							// parameter type) is a self-conversion — meaningless, and a
							// user-defined operator cannot convert a type to itself (CS0555 from
							// the generator). Marker-form names compare by signature, so identical
							// anonymous structs are also skipped; differing markers resolve after
							// the barrier (see resolveImplicitConvTypeName).
							if interfaceParamTypeName == targetParamTypeName {
								continue
							}
							var conversions hashset.HashSet[string]
							var exists bool

							packageLock.Lock()

							// For interface methods that have struct parameters, tracked implicit conversions
							// are inverted to allow for implicit conversions from struct to interface
							if conversions, exists = invertedImplicitConversions[interfaceParamTypeName]; exists {
								conversions.Add(targetParamTypeName)
							} else {
								conversions = hashset.NewHashSet([]string{targetParamTypeName})
								invertedImplicitConversions[interfaceParamTypeName] = conversions
							}

							packageLock.Unlock()
						}
					}
				}
			}
		}
	}

	if convertsAtRunTime {
		return fmt.Sprintf("global::go.golib.GoInterfaceConversion.As<%s>(%s)", interfaceTypeName, exprResult)
	}

	// The interface as the adapter's record names it, which decides the adapter's name where two interfaces share one.
	adapterInterfaceName := interfaceTypeName

	if bridgeTarget {
		adapterInterfaceName = v.bridgeRecordTypeName(interfaceTypeName)
	}

	if recordableInterface && exprResult != "" {
		// A generic source's argument list never reaches the adapter's name, as for every value adapter
		// (valueAdapterTypeRef): the open pair's class carries the source's type parameters and the site instantiates
		// it (`ifc_GetterᴠNower<nint>.ᐧFrom(b)`); any other pair is one class named without them
		// (`ifc_GetterᴠIntGetter`). Kept, the list landed inside the name and a named argument was cut at its last dot.
		//
		// A DEFINED type over an interface (`type List metav1.ListInterface`, k8s.io/apimachinery's api/meta) is a C#
		// `global using` alias of the interface it names (interfaceAliasTarget), so the record's source binds that
		// interface and go2cs-gen names the adapter from it (`v1_ListInterfaceᴠCommon`). The site is named from it too;
		// named from the defined type it called `ListᴠCommon`, which nothing declares (CS0103). A chain that ends at a
		// type with no package (`error`) or at an instantiation keeps the name it had.
		namingType, namingTypeName := targetType, targetTypeName

		if resolved := interfaceAliasTarget(targetType); !genericSourceOpen && !types.Identical(resolved, targetType) {
			if named, ok := types.Unalias(resolved).(*types.Named); ok && named.Obj().Pkg() != nil && named.TypeArgs().Len() == 0 {
				namingType, namingTypeName = resolved, convertToCSTypeName(v.getFullyQualifiedTypeName(resolved, false))
			}
		}

		bareSource := closedCarrierBareName(namingTypeName)
		adapterSource := bareSource
		adapterSourceIdentity := ""

		// A SAME-ASSEMBLY source interface (the -tests production-under-test package, B4/B5)
		// composes UNPREFIXED: the generator's foreign check is by containing assembly, so it
		// generates the bare composed name — and the record is adapter-class-marked, so the
		// -tests metadata split anchors it in the test package unit where the bare name resolves.
		//
		// The WHITE-BOX bridge's PRODUCTION-declared source interface is the exception, and it is
		// the same one the value arm below already makes: go/packages merges the production files
		// into the internal variant's own Go package, so `pkg == v.pkg` reads it as local, while
		// its C# lives in the REFERENCED production assembly — foreign to the generator's
		// containing-assembly check, which therefore prefixes (`net_ConnᴠReader`). Both sides must
		// compose the same name (net: 26 CS0426 across seven internal test files).
		if named, ok := types.Unalias(namingType).(*types.Named); ok {
			if pkg := named.Obj().Pkg(); pkg != nil && ((pkg != v.pkg && !v.isSameAssemblyPkg(pkg) && !bridgeTarget) || whiteboxProductionTarget) {
				simpleTarget := bareSource

				if idx := strings.LastIndex(simpleTarget, "."); idx >= 0 {
					simpleTarget = simpleTarget[idx+1:]
				}

				adapterSource = adapterPackagePrefix(pkg) + simpleTarget
				adapterSourceIdentity = targetTypeName
			}
		} else if prefix := v.foreignAnonymousLiftPrefix(targetType, targetTypeName, whiteboxProductionTarget); prefix != "" {
			// A FOREIGN ANONYMOUS lift composes prefixed too (W8): go2cs-gen's foreign check is by containing assembly
			// whatever the source's Go spelling, and it prefixes with the lift's package class, so a value typed by an
			// import's lift (filetype's Builder_FileRegistry, which filedesc declares) adapts through
			// `filedesc_Builder_FileRegistryᴠfileRegistry`, never the bare `Builder_FileRegistryᴠfileRegistry` (CS0246).
			simpleTarget := targetTypeName

			if idx := strings.LastIndex(simpleTarget, "."); idx >= 0 {
				simpleTarget = simpleTarget[idx+1:]
			}

			adapterSource = prefix + simpleTarget
		}

		// The site calls the adapter's ᐧFrom, never its constructor: a nil source interface converts to a nil target
		// (`new SᴠT(null)` was a non-nil adapter around nothing, so `l == nil` read false), and a value whose adapter
		// chain already holds the target hands that level back, so converting back to the source interface finds the
		// original value instead of nesting. Only this INTERFACE-sourced arm: a nil func or map converted to an
		// interface is a typed non-nil in Go, and the value-adapter arms below keep their constructor.
		typeArgs := ""

		if genericSourceOpen {
			typeArgs = v.qualifyAdapterArguments(v.genericAdapterTypeArguments(targetType))
		} else {
			typeArgs = v.closedAdapterOrdinalMarker(interfaceTypeName, targetTypeName)
		}

		return fmt.Sprintf("%s%s.ᐧFrom(%s)", v.testOwnedAdapterRef(valueAdapterTypeRef(adapterSource, adapterInterfaceName, adapterSourceIdentity), targetTypeName, interfaceTypeName), typeArgs, exprResult)
	}

	// A type with no type parameters converted to a generic interface over the function's takes the adapter that is
	// generic over the interface's parameters (plainTargetInterfaceAdapter): `new NoneᴠOption<T>(new None())`,
	// `new NodeжOption<T>(p)`.
	if plainAdapterArguments != "" && exprResult != "" {
		adapterTarget, identity := targetTypeName, ""

		// Another package's type is named with its package in front, as every adapter of a foreign type is.
		if named := plainNamedTarget(targetType); named.Obj().Pkg() != nil && (named.Obj().Pkg() != v.pkg || whiteboxProductionTarget) {
			_, simpleTarget := splitAdapterStructReference(targetTypeName)
			adapterTarget, identity = adapterPackagePrefix(named.Obj().Pkg())+simpleTarget, targetTypeName
		}

		if pointerTarget {
			if identity == "" {
				adapterTarget = v.whiteboxVariantAdapterStructName(adapterTarget)
			}

			return fmt.Sprintf("new %s(%s)", adapterTypeRef(v.qualifyAdapterArguments(adapterTarget+plainAdapterArguments), adapterInterfaceName, identity), exprResult)
		}

		return fmt.Sprintf("new %s%s(%s)", v.testOwnedAdapterRef(valueAdapterTypeRef(adapterTarget, adapterInterfaceName, identity), targetTypeName, interfaceTypeName), v.qualifyAdapterArguments(plainAdapterArguments), exprResult)
	}

	// A POINTER-sourced cast to a locally-implemented interface routes through the generated
	// IжAdapter wrapper: Go's interface value holds the *T, so the adapter aliases the receiver
	// box exactly — every call through the interface mutates the original object, direct-ж
	// receiver methods bind on the box, and a type assert back to *T unwraps to the same box.
	// The old `~box` deref boxed a COPY into the C# interface (aliasing divergence) and could
	// not serve direct-ж members at all (math/rand lockedSource CS1929/CS1503). Non-local impl
	// types keep the deref-copy form below (their adapter is not generated in this assembly).
	// A recorded VALUE-form foreign conversion references the LOCAL value adapter. Its class
	// name is PACKAGE-QUALIFIED (`new syscall_ΔSignalᴠΔSignal(sig)`) for the same reason as
	// the local pointer adapters: two same-named foreign types adapting to one interface
	// otherwise compose a single colliding class (math/big's bytes.Reader + strings.Reader).
	if recordableValueForeign && exprResult != "" {
		qualifiedTarget := targetTypeName
		qualifiedIdentity := ""

		if named, ok := types.Unalias(targetType).(*types.Named); ok {
			// The white-box production target composes the same `<pkg>_<Simple>` form: the
			// generator's foreign check is by CONTAINING ASSEMBLY, so it prefixes the class name
			// there too, and the two sides must agree (see ForeignPackagePrefix).
			if pkg := named.Obj().Pkg(); pkg != nil && (pkg != v.pkg || whiteboxProductionTarget) {
				// The adapter is named from the type's BARE name: a generic's type arguments carry qualifiers of
				// their own (`Box<boxlib_package.Point>`), which the last-dot cut below would read as the type's.
				simpleTarget := closedCarrierBareName(targetTypeName)

				if idx := strings.LastIndex(simpleTarget, "."); idx >= 0 {
					simpleTarget = simpleTarget[idx+1:]
				}

				qualifiedTarget = adapterPackagePrefix(pkg) + simpleTarget
				qualifiedIdentity = targetTypeName
			}
		}

		// An open foreign generic delegate's or struct's adapter is generic over the definition (see
		// openForeignGenericValue).
		typeArgs := ""

		if openForeignGenericValue {
			typeArgs = v.qualifyAdapterArguments(v.genericAdapterTypeArguments(targetType))
		} else if foreignOpenInterface {
			// The open interface pair's adapter is generic over the definition's C# parameters, witness parameters
			// included, so its arguments are the target's own as rendered: `cache_HandlerFuncsᴠHandler<T, TΔObject>`.
			typeArgs = v.qualifyAdapterArguments(foreignOpenInterfaceAdapterArguments(targetTypeName))
		} else {
			// Any other foreign generic has an adapter class per instantiation, and so has a type converted to two
			// instantiations of one generic interface. All of them compose this one name.
			typeArgs = v.closedAdapterOrdinalMarker(interfaceTypeName, targetTypeName)
		}

		return fmt.Sprintf("new %s%s(%s)", v.testOwnedAdapterRef(valueAdapterTypeRef(qualifiedTarget, adapterInterfaceName, qualifiedIdentity), targetTypeName, interfaceTypeName), typeArgs, exprResult)
	}

	// A CLOSED CARRIER pair (closedCarrier.go) wraps at the conversion site in its closed adapter, named from the
	// generic type's bare name: `new boxᴠvaluer(b)` for the value form, `new boxжvaluer(p)` for the pointer form.
	if closedCarrier == closedCarrierClosed && exprResult != "" {
		bareTarget := closedCarrierBareName(targetTypeName)

		if pointerTarget {
			ordinal := v.closedAdapterOrdinalMarker(interfaceTypeName, PointerPrefix+"<"+targetTypeName+">")
			return fmt.Sprintf("new %s%s(%s)", adapterTypeRef(v.whiteboxVariantAdapterStructName(bareTarget), adapterInterfaceName), ordinal, exprResult)
		}

		ordinal := v.closedAdapterOrdinalMarker(interfaceTypeName, targetTypeName)
		return fmt.Sprintf("new %s%s(%s)", v.testOwnedAdapterRef(valueAdapterTypeRef(bareTarget, adapterInterfaceName), targetTypeName, interfaceTypeName), ordinal, exprResult)
	}

	// A LOCAL NAMED FUNC type with methods (flag's funcValue implementing Value): a C#
	// delegate cannot be a partial struct, so the generator emits a VALUE adapter class —
	// reference it at the conversion site (the record fires via the recordable arm above).
	//
	// A GENERIC one (go.uber.org/zap's `anyFieldC[T]`) has ONE adapter over its open definition, which go2cs-gen
	// folds every closed record of the pair into: the reference is the BARE name instantiated at the conversion's
	// type arguments, `new anyFieldCᴠAny_c<bool>(…)`. The instantiated spelling once went into the name whole,
	// `anyFieldC<bool>ᴠAny_c` (CS1526), and a qualified argument was cut at its last dot, `Marshaler>ᴠAny_c`.
	// A value converted to an interface over parameters it does not take has its VALUE adapter generic over the
	// interface's parameters, as the pointer form below: `new gvalᴠgetter<K, V>(…)` around a `gval[V]`.
	if !pointerTarget && exprResult != "" && targetIsOpenGeneric && (recordableValueLocalFunc || v.recordableLocalGenericValue(recordable, targetType)) {
		if wider := v.widerInterfaceAdapterArguments(targetType, interfaceType, interfaceTypeName); wider != "" {
			return fmt.Sprintf("new %s%s(%s)", v.testOwnedAdapterRef(valueAdapterTypeRef(closedCarrierBareName(targetTypeName), adapterInterfaceName), targetTypeName, interfaceTypeName), wider, exprResult)
		}
	}

	if recordable && !pointerTarget && exprResult != "" {
		if named, ok := types.Unalias(targetType).(*types.Named); ok {
			if _, isSig := named.Underlying().(*types.Signature); isSig {
				typeArgs := v.qualifyAdapterArguments(v.genericDelegateAdapterTypeArguments(targetType))

				if typeArgs == "" {
					typeArgs = v.closedAdapterOrdinalMarker(interfaceTypeName, targetTypeName)
				}

				// The generic adapter carries the delegate's type parameters, and a generic interface's own argument
				// list stays out of the class name (valueAdapterTypeRef drops it for every value adapter): the
				// reference is `new valueFuncᴠValue<T>(…)`, where it once read `valueFuncᴠValue<T><T>` (CS1526).
				return fmt.Sprintf("new %s%s(%s)", v.testOwnedAdapterRef(valueAdapterTypeRef(closedCarrierBareName(targetTypeName), adapterInterfaceName), targetTypeName, interfaceTypeName), typeArgs, exprResult)
			}
		}
	}

	if pointerTarget && recordable && exprResult != "" {
		// A white-box OPEN record is the foreign open route's generic adapter, which go2cs-gen nests in the test's own
		// class, where this cast is written: named as that route names it, `n2_boxжsizer<nint>`. The record's typeof
		// form is not one the deferred-name pass pairs (recordEmittedPointerAdapterPairs reads GoImplement<…> only), so a
		// bare `box<nint>` resolved to production's class, which production never emitted (CS0426).
		if whiteboxGenericOpen {
			simpleTarget, typeArgs := closedCarrierBareName(targetTypeName), ""

			if idx := strings.Index(targetTypeName, "<"); idx >= 0 {
				typeArgs = targetTypeName[idx:]
			}

			if idx := strings.LastIndex(simpleTarget, "."); idx >= 0 {
				simpleTarget = simpleTarget[idx+1:]
			}

			structName := getSanitizedIdentifier(whiteboxGenericPkgName) + "_" + simpleTarget + typeArgs

			return fmt.Sprintf("new %s(%s)", adapterTypeRef(v.qualifyAdapterArguments(structName), adapterInterfaceName, targetTypeName), exprResult)
		}

		// An interface over parameters the target does not take has its adapter generic over the INTERFACE's
		// parameters (genericInterfaceRecordName's targetPositions): `new gvalжsetter<K, V>(…)` around a `*gval[V]`.
		if wider := v.widerInterfaceAdapterArguments(targetType, interfaceType, interfaceTypeName); wider != "" {
			return fmt.Sprintf("new %s(%s)", adapterTypeRef(v.whiteboxVariantAdapterStructName(closedCarrierBareName(targetTypeName)+wider), adapterInterfaceName), exprResult)
		}

		// A generic type's adapter is generic over its parameters; any other type's is one class for each interface. So is
		// a white-box closed record's (see whiteboxGenericInstance): it is named bare, no arguments trailing.
		structName, ordinal := targetTypeName, ""

		if whiteboxGenericInstance {
			structName = closedCarrierBareName(targetTypeName)
		}

		if !strings.Contains(structName, "<") {
			ordinal = v.closedAdapterOrdinalMarker(interfaceTypeName, PointerPrefix+"<"+targetTypeName+">")
		}

		return fmt.Sprintf("new %s%s(%s)", adapterTypeRef(v.whiteboxVariantAdapterStructName(v.qualifyAdapterArguments(structName)), adapterInterfaceName), ordinal, exprResult)
	}

	// A POINTER-sourced cast to an interface implemented by a FOREIGN type routes through the
	// foreign assembly's PUBLIC adapter when that package recorded the same pointer-implement
	// pair (parsed from its package_info) - os's `err = &PathError{...}` references io/fs's
	// generated `io.fs_package.PathErrorжerror` (the bare value emission was CS0029 x38: the
	// foreign VALUE struct does not implement the interface; only its pointer adapter does).
	if pointerTarget && !recordable && exprResult != "" {
		// The pointer-sourced target arrives as the *types.Pointer - unwrap to its named elem.
		namedTarget := targetType

		if ptr, ok := types.Unalias(namedTarget).(*types.Pointer); ok {
			namedTarget = ptr.Elem()
		}

		if named, ok := types.Unalias(namedTarget).(*types.Named); ok {
			if pkg := named.Obj().Pkg(); pkg != nil && pkg != v.pkg {
				// The key is the SHARED spelling both sides can compute (implementRecordKey):
				// the TYPE side from the RENDERED C# target, because the record carries the
				// emitted name and a collision-renamed type (`ΔRGBA`, `ΔSignature`, `ΔError`)
				// never matched its own Go name; the INTERFACE side collapsed to the
				// class-relative tail, because neither side's raw chain is stable — go/types
				// records its own `Object` whole where the cast site renders it short, and
				// text/template/parse records its own `Node` bare where the cast site renders it
				// whole. The package CLASS stays in the key: the simple name alone collides
				// across same-named interfaces (image's Paletted→image.Image record must not
				// satisfy a Paletted→draw.Image cast — image/draw CS1503).
				ifacePkgName := pkg.Name()

				if ifaceNamed, ok := types.Unalias(interfaceType).(*types.Named); ok {
					if ifacePkg := ifaceNamed.Obj().Pkg(); ifacePkg != nil {
						ifacePkgName = ifacePkg.Name()
					}
				}

				key := implementRecordKey(pkg.Name(), targetTypeName, recordKeyInterfaceName, ifacePkgName)

				packageLock.Lock()
				foreignAdapterExists := importedPointerImplements.Contains(key) && !implementRecordKeyNamesAnotherPackage(pkg, interfaceType, key)
				foreignAdapterPrefix := importedPointerAdapterPrefixes[key]

				if record, known, _ := importedImplementRecordFor(pkg, interfaceType, key); known {
					foreignAdapterPrefix = record.adapterPrefix
				}

				packageLock.Unlock()

				if foreignAdapterExists {
					// Reference through the file-local package ALIAS (`CrossPkgLib.Meter` +
					// adapter suffix), not the raw package-class qualifier
					// (`CrossPkgLib_package.…`) - user-ruled style; getAliasQualifiedTypeName both yields
					// the aliased form and registers the file-local using for it.
					aliasQualified := v.getAliasQualifiedTypeName(named, false)
					adapterBase := convertToCSTypeName(aliasQualified)

					adapterBase = wholeTypeAliasAdapterBase(aliasQualified, adapterBase, targetTypeName)

					// The declaring package named this adapter over ITS records, so where they collide the name
					// carries the interface's package, as that package's generator minted it
					// (importedPointerAdapterPrefixes). This package's own collision set never holds the pair.
					adapterInterface := interfaceTypeName

					if foreignAdapterPrefix != "" {
						adapterInterface = foreignAdapterPrefix + adapterInterfaceSimpleName(stripAdapterInterfaceTypeArgs(interfaceTypeName))
					}

					return fmt.Sprintf("new %s(%s)", adapterTypeRef(v.qualifyAdapterArguments(adapterBase), adapterInterface), exprResult)
				}

				// NO exported adapter — the defining package never converts this pair itself
				// (os never casts *File to io.Reader). Record the pairing LOCALLY: the
				// generator emits a LOCAL adapter class for the foreign struct, binding its
				// methods from metadata (fmt's Fscan(os.Stdin, …), CS1503 ×3). Aliasing is
				// faithful — the adapter wraps the ж<T> box itself, unlike the deref-COPY
				// fallback this replaces. The class name is PACKAGE-QUALIFIED
				// (`os_FileжReader`): two same-named foreign structs adapting to the same
				// interface otherwise compose ONE colliding class (math/big records both
				// bytes.Reader and strings.Reader against io.ByteScanner — CS0102/CS0111).
				if recordableBase && exprResult != "" {
					recordName := PointerPrefix + "<" + targetTypeName + ">"

					// An OPEN foreign generic pair records the generic's definition and is named below
					// with the instantiation's arguments (see foreignGenericAdapterIsOpen). Not for the
					// same-assembly branch: there the struct is local to the generator, whose local
					// generic route already keys the closed record on the open definition.
					openForeignGeneric := !v.isSameAssemblyPkg(pkg) && foreignGenericAdapterIsOpen(named, interfaceType)

					if openForeignGeneric {
						if openRecord, ok := v.openGenericImplementRecordName(named, targetTypeName); ok {
							recordName = PointerPrefix + "<" + openRecord + ">"
						} else {
							openForeignGeneric = false
						}
					}

					// The open generic-interface pair (foreignOpenInterface, above) records both definitions and names
					// the generic adapter `cache_HandlerFuncsжHandler<T, TΔObject>`; the instantiation it replaces
					// carried the function's own type parameters into the assembly attribute. Its two names are read
					// BEFORE the lock, and only on that route: each asks shapeWitnessArity, whose first foreign load
					// of a package reaches genericFuncSource, which takes packageLock itself. Read under the lock, a
					// cast through this branch hung the conversion (crypto/ecdsa's elliptic.CurveParams to Curve under
					// -tests; TestForeignInterfaceCastDoesNotReenterThePackageLock).
					ifaceRecord, positions, openInterfacePair := "", []int(nil), false
					openInterfaceRecord, openInterfaceRecordOK := "", false

					if foreignOpenInterface {
						if ifaceRecord, positions, openInterfacePair = foreignGenericInterfaceRecordName(targetType, interfaceType, interfaceTypeName); openInterfacePair {
							openInterfaceRecord, openInterfaceRecordOK = v.openGenericImplementRecordName(named, targetTypeName)
						}
					}

					packageLock.Lock()

					if openInterfacePair {
						if openInterfaceRecordOK {
							recordGenericInterfaceImplementation(ifaceRecord, PointerPrefix+"<"+openInterfaceRecord+">", positions, nil)
							v.recordForeignPromotions(PointerPrefix+"<"+openInterfaceRecord+">", targetType, foreignPromotions)
							openForeignGeneric = true
						}
					} else if implementations, exists := interfaceImplementations[interfaceTypeName]; exists {
						implementations.Add(recordName)
					} else {
						interfaceImplementations[interfaceTypeName] = hashset.NewHashSet([]string{recordName})
					}

					if !openInterfacePair {
						v.recordForeignPromotions(recordName, targetType, foreignPromotions)
					}

					packageLock.Unlock()

					// The PRODUCTION-UNDER-TEST package's struct compiles INTO this test
					// assembly (B4/B5): the generator resolves its declaration locally and
					// composes the adapter WITHOUT the package prefix, nested in the production
					// class (the production-qualified ж<T> record above anchors there).
					// Reference it through the aliased package qualifier — the same form as the
					// foreign-adapter-exists arm — instead of `<pkg>_<Type>`, which names a
					// class the generator never emits in a same-assembly build (strings_test's
					// `strings_BuilderжWriter` CS0246).
					if v.isSameAssemblyPkg(pkg) {
						// Same whole-type-alias rebuild as the foreign-adapter arm above: crypto/ecdh's
						// PublicKey is collision-renamed (ΔPublicKey) and the external test file reaches
						// it through `global using ecdhꓸPublicKey`, so the alias-qualified render is a
						// single identifier and the composed `ecdhꓸPublicKeyж_ᴛ1` named nothing (CS0246),
						// while its un-renamed sibling PrivateKey — rendered `ecdh.PrivateKey` — composed
						// correctly. The generator anchors this adapter in the production class, so the
						// reference must read `ecdh.ΔPublicKeyж_ᴛ1`.
						aliasQualified := v.getAliasQualifiedTypeName(named, false)
						adapterBase := wholeTypeAliasAdapterBase(aliasQualified, convertToCSTypeName(aliasQualified), targetTypeName)

						return fmt.Sprintf("new %s(%s)", adapterTypeRef(v.qualifyAdapterArguments(adapterBase), interfaceTypeName), exprResult)
					}

					simpleTarget := targetTypeName

					// A FOREIGN GENERIC struct's adapter is NOT a generic class. The generator emits
					// one NON-generic adapter per CLOSED instantiation there, because such a pair's
					// interface is non-generic and its members are typed at the CLOSED arguments —
					// an adapter open over `<K, V>` could not implement it at all (CS1503 on every
					// member; see ImplementGenerator's foreign branch, and Go's own rule that
					// exactly one instantiation can satisfy such an interface). So the closed
					// argument list must NOT trail the reference the way adapterTypeRef trails a
					// LOCAL generic's (`nistCurveжCurve<ж<P224Point>>`, which names a genuinely
					// generic class): dropping it composes `sync_HashTrieMapжmapInterface`, which is
					// the class the generator emits for internal/sync's HashTrieMap[any, any]
					// against sync's mapInterface (Go 1.24.13, sync/map_reference_test.go:32 — the
					// corpus's first foreign-and-generic pair, reached from three cast sites).
					// Dropped BEFORE the qualifier scan below, the order splitAdapterStructReference
					// already documents: a '<' left in place swallows the rest of the scan as soon
					// as an argument is itself a dotted type.
					//
					// An OPEN pair is the exception: its adapter IS generic over the definition's type
					// parameters, so the closed argument list is kept and trails the reference
					// (`fieldlib_ExpectedжField<@string>`), exactly as it does for a local generic.
					typeArgs := ""

					if idx := strings.Index(simpleTarget, "<"); idx >= 0 {
						if openForeignGeneric {
							typeArgs = simpleTarget[idx:]
						}

						simpleTarget = simpleTarget[:idx]
					}

					if idx := strings.LastIndex(simpleTarget, "."); idx >= 0 {
						simpleTarget = simpleTarget[idx+1:]
					}

					qualifiedTarget := adapterPackagePrefix(pkg) + simpleTarget + typeArgs

					// Two closed instantiations of one pair compose this one name, so each site carries its own number.
					ordinal := ""

					if !openForeignGeneric {
						ordinal = v.closedAdapterOrdinalMarker(interfaceTypeName, recordName)
					}

					return fmt.Sprintf("new %s%s(%s)", adapterTypeRef(v.qualifyAdapterArguments(qualifiedTarget), interfaceTypeName, targetTypeName), ordinal, exprResult)
				}
			}
		}
	}

	// Handle special case for pointer dereference of immediate address of operation, this
	// is an unnecessary operation as it creates a pointer to an object and then immediately
	// dereferences the pointer value, so we can just return the expression result instead
	if prefix == PointerDerefOp {
		if strings.HasPrefix(exprResult, AddressPrefix+"(") {
			return strings.TrimSuffix(strings.TrimPrefix(exprResult, AddressPrefix+"("), ")")
		} else if strings.HasPrefix(exprResult, "@new<") {
			return fmt.Sprintf("new %s()", strings.TrimSuffix(strings.TrimPrefix(exprResult, "@new<"), ">()"))
		}
	}

	return prefix + exprResult
}

// adapterTypeRef renders the reference to the generated pointer-interface adapter class for a
// *T → iface cast: `<struct>ж<ifaceSimple>` (PointerPrefix - user-ruled style; keep in
// sync with the generator, which composes the same name via Symbols.PointerPrefix), nested in the struct's package class like
// the struct itself, so a same-package reference is the bare name. The interface side uses its
// SIMPLE name — the generator derives the same identifier via GetSimpleName, so both sides must
// agree on last-dot-segment naming.
// testOwnedAdapterRef qualifies an adapter class generated from reference-test metadata through
// that metadata file's first class. Production conversion and recompile tests keep the historical
// bare member name because their generated adapter already shares the current package class.
//
// A MIXED white-box suite has TWO anchors, so the reference must name the one the pair's record
// will land in — the participants are the record's own two spellings, matched against the same
// bridge-declared-name predicate splitWhiteboxVariantRecords applies. (The POINTER form reaches the
// same answer through the deferred marker's emittedAdapterPairAnchors; a VALUE adapter's name is
// composed inline and has no marker to resolve, so it decides here.)
func (v *Visitor) testOwnedAdapterRef(adapterName string, participants ...string) string {
	if !v.options.testWhiteboxReference || v.options.testMetadataAnchorName == "" {
		return adapterName
	}

	anchor := v.options.testMetadataAnchorName

	if v.options.testInternalBridgeName != "" {
		for i, participant := range participants {
			// The external suite names a type of the bridge through the bridge class, and its pair's adapter is there
			// when that type is the SOURCE, the first participant (moveBridgeTypeImplements).
			if v.whiteboxBridgeDeclaredType(participant) || i == 0 && v.options.testExternalVariant && v.namesBridgeType(participant) {
				anchor = v.options.testInternalBridgeName
				break
			}
		}
	}

	return anchor + "." + adapterName
}

// namesBridgeType reports a rendered type name qualified by the white-box bridge class.
func (v *Visitor) namesBridgeType(name string) bool {
	return v.options.testInternalBridgeName != "" && strings.HasPrefix(name, v.bridgeTypeQualifier())
}

// bridgeTypeQualifier is what whiteboxBridgeNamedType writes in front of a type of the bridge class.
func (v *Visitor) bridgeTypeQualifier() string {
	return "global::" + packageNamespace + "." + v.options.testInternalBridgeName + "."
}

// bridgeRecordTypeName spells a type name of the external suite as the bridge's unit does (metadataOtherTestClass).
func (v *Visitor) bridgeRecordTypeName(name string) string {
	if strings.Contains(name, dynamicTypeMarkerPrefix) {
		return name
	}

	return v.whiteboxVariantAdapterStructName(throughTestClass(name, v.options.testMetadataAnchorName))
}

// whiteboxBridgeDeclaredType mirrors splitWhiteboxVariantRecords' isBridgeName — including its
// variant gate, since this decides the anchor a record's adapter is NAMED through and the two must
// agree. A BARE name in the bridge's declared-type set, read only while the BRIDGE is the variant
// under conversion: a bare name emitted by the external suite is external-declared whatever the
// bridge spells the same way (gob's two `Point` declarations), because the external variant reaches
// a bridge type only through the object-identity route, which qualifies it. The go/types half of
// the set is known before either variant converts; the LIFTED half (a function-local type promoted
// to package level) is claimed as the bridge itself converts, so it is read from the live claim set
// while the bridge is the variant under conversion — encoding/binary's `TestByteOrder_byteOrder` is
// exactly that shape.
func (v *Visitor) whiteboxBridgeDeclaredType(name string) bool {
	if name == "" || strings.Contains(name, ".") || v.options.testExternalVariant {
		return false
	}

	if containsEmittedName(whiteboxBridgeTypeNames, name) {
		return true
	}

	return v.options.testInlineTypeAccess && packageLiftedTypeNames.Contains(strings.TrimPrefix(name, ShadowVarMarker))
}

// containsEmittedName reports whether a set of GO type names holds the type an EMITTED spelling names. The
// spelling is the Go name itself, or a Go name the converter renamed with the Δ marker. A Go type name that
// itself starts with Δ is emitted as written (testDeltaLedTypeNames), so its spelling is never read as a
// rename: `ΔMatrix` does not answer for a `Matrix` in the set.
func containsEmittedName(goNames hashset.HashSet[string], emitted string) bool {
	if goNames.Contains(emitted) {
		return true
	}

	trimmed, renamed := strings.CutPrefix(emitted, ShadowVarMarker)

	return renamed && !testDeltaLedTypeNames.Contains(emitted) && goNames.Contains(trimmed)
}

// whiteboxVariantAdapterStructName qualifies a BARE struct spelling with the white-box variant class
// that declares it — but ONLY for a name BOTH `-tests` variants declare.
//
// A deferred pointer-adapter marker carries the CAST's own spelling, and a cast written in the
// declaring scope spells its struct unqualified, which is why the resolver falls back to matching
// records by simple name. That fallback rests on "the pair resolves identically wherever it appears",
// and a white-box suite that declares one name TWICE is exactly where it does not: net/http declares
// `delegateReader` in requestwrite_test.go (package http) and again in transport_test.go (package
// http_test). Both records exist, each qualified by its own anchor, and both satisfied the fallback's
// anchor tie-break — so whichever came first in the accumulated union won and was substituted into
// EVERY file, handing the internal variant's cast the EXTERNAL variant's adapter class (CS1503,
// `ж<http_internal_test_package.delegateReader>` into `http_test_package.delegateReaderжReader`).
//
// The variant is known HERE and nowhere downstream, so state it: qualifying with this variant's own
// anchor makes the resolver's EXACT-key pass find the one record the cast belongs to, and no guess is
// left to make. Restricted to the ambiguous set — the same both-variants-declare-it set the record
// split keys on — so every unambiguous name keeps its bare spelling and resolves byte for byte as
// before. This is the POINTER form of the answer testOwnedAdapterRef already gives the VALUE form,
// whose comment names this path as reaching "the same answer through the deferred marker's
// emittedAdapterPairAnchors": true of one anchor, and not of two.
//
// The external suite spells a type of the bridge class whole, `global::go.….io_internal_test_package.Buffer`, while the
// bridge's record of the pair names it bare. The bare name finds the record, and the class qualifies an ambiguous one.
func (v *Visitor) whiteboxVariantAdapterStructName(structTypeName string) string {
	if v.options.testExternalVariant && v.namesBridgeType(structTypeName) {
		bareName := strings.TrimPrefix(structTypeName, v.bridgeTypeQualifier())
		typeName, _, _ := strings.Cut(bareName, "<")

		if containsEmittedName(testAmbiguousLocalTypeNames, stripSanitizationMarkers(typeName)) {
			return v.options.testInternalBridgeName + "." + bareName
		}

		return bareName
	}

	if !v.options.testWhiteboxReference || strings.Contains(structTypeName, ".") {
		return structTypeName
	}

	if !containsEmittedName(testAmbiguousLocalTypeNames, stripSanitizationMarkers(structTypeName)) {
		return structTypeName
	}

	anchor := v.options.testMetadataAnchorName

	if !v.options.testExternalVariant && v.options.testInternalBridgeName != "" {
		anchor = v.options.testInternalBridgeName
	}

	if anchor == "" {
		return structTypeName
	}

	return anchor + "." + structTypeName
}

// valueAdapterTypeRef renders the reference to the generated VALUE-form foreign adapter
// class: `<structSimple>ᴠ<ifaceSimple>` (ValueAdapterInfix), emitted in the INTERFACE's
// package (the converting package), so the reference is the bare composed name.
//
// The interface side may need a package qualifier: a foreign struct converted by value to two
// interfaces sharing a simple name composes one class name twice, and the pointer form's
// collision-conditional rule is applied to value adapters too (valueAdapterNameCollisionSet).
// Whether a pair collides depends on the package's FINAL GoImplement records, so the name is
// deferred as a value-adapter marker and resolveAdapterNameMarkers rewrites it afterwards.
//
// identity, when given, is the source type's record spelling, carried in the marker for a group whose
// foreign sources share a package name (adapterStructSideCollisions.go).
func valueAdapterTypeRef(structTypeName string, interfaceTypeName string, identity ...string) string {
	structSimple := structTypeName

	if idx := strings.LastIndex(structSimple, "."); idx >= 0 {
		structSimple = structSimple[idx+1:]
	}

	// A keyword-escaped part (`@fixed`, or a pre-qualified `os_@fixed`) cannot carry its
	// marker into the composed class name — see stripSanitizationMarkers.
	structSimple = stripSanitizationMarkers(structSimple)

	ifaceSimple := interfaceTypeName

	// A deferred dynamic-type marker (an anonymous interface lifted in a not-yet-visited
	// file) must survive INTACT to the post-barrier resolution — it resolves as one unit
	// to the already-simple lifted name, so no strip applies.
	if !strings.Contains(ifaceSimple, dynamicTypeMarkerPrefix) {
		// A CLOSED generic interface's argument list leaves the name BEFORE the last-dot scan, as it does for
		// the pointer adapter: the adapter is one non-generic class implementing the closed interface
		// (`clock_RealᴠNower : Nower<nint>`). Kept, a dotless argument made the class generic over it
		// (`clock_RealᴠNower<nint>` declares `nint` a type parameter) and a dotted one was cut inside the
		// list (`clock_StampᴠID>`). go2cs-gen's ValueAdapterName drops it the same way.
		ifaceSimple = stripAdapterInterfaceTypeArgs(ifaceSimple)

		if idx := strings.LastIndex(ifaceSimple, "."); idx >= 0 {
			ifaceSimple = ifaceSimple[idx+1:]
		}

		ifaceSimple = stripSanitizationMarkers(ifaceSimple)
	} else {
		// A generic lift's marker carries the type arguments after it.
		ifaceSimple = stripAdapterInterfaceTypeArgs(ifaceSimple)
	}

	composed := structSimple + ValueAdapterInfix + ifaceSimple

	// A lifted anonymous interface on EITHER side keeps the inline composition, as adapterTypeRef's
	// does: its DYNTYPE payload must reach the earlier dynamic-type barrier intact (hex-encoded inside
	// a value-adapter marker it is invisible to that barrier and comes back unresolved), and a lifted
	// name is unique by construction, so it is never the colliding member of a group. The SOURCE side
	// is one when an anonymous interface converts to a named one (`runs rr = mkRun(9)`, where mkRun
	// returns `interface{ run() int }`: AnonIfaceEmbedCrossPackage).
	if strings.Contains(composed, dynamicTypeMarkerPrefix) {
		return composed
	}

	return valueAdapterNameMarker(composed, structSimple, interfaceTypeName, identity...)
}

// genericDelegateAdapterTypeArguments renders the type-argument list that instantiates a GENERIC named func type's
// value adapter at a conversion site (`<bool>` of `new anyFieldCᴠAny_c<bool>(…)`), or "" for any other target. Each
// argument is rendered as C# names it where it is written, so a qualified or nested one keeps its form
// (`<fnlib.Marshaler>`, `<slice<@string>>`); the target's own spelling cannot be cut for it, because that render keeps
// Go's `string` inside a nested argument, which C# reads as System.String.
func (v *Visitor) genericDelegateAdapterTypeArguments(targetType types.Type) string {
	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok || named.TypeArgs().Len() == 0 {
		return ""
	}

	if _, isSig := named.Underlying().(*types.Signature); !isSig {
		return ""
	}

	return v.genericAdapterTypeArguments(named)
}

// genericAdapterTypeArguments renders a generic named type's arguments as the type-argument list of the generic
// adapter over its definition (`<nint>`, `<@string>`, `<T>`): the generic delegate's value adapter and the open
// generic-source interface adapter (genericSourceAdapterIsOpen). "" for a type with no arguments.
func (v *Visitor) genericAdapterTypeArguments(targetType types.Type) string {
	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok || named.TypeArgs().Len() == 0 {
		return ""
	}

	args := make([]string, named.TypeArgs().Len())

	for i := range named.TypeArgs().Len() {
		args[i] = v.getCSharpTypeName(named.TypeArgs().At(i))
	}

	// The adapter is generic over the definition's C# parameters, so a definition that carries witness parameters takes
	// the witnesses of the arguments too (wazergo's `contextualizedGoModuleFunction[T Module]`).
	args = append(args, v.shapeWitnessInstanceArgs(named.Origin().Obj(), named.TypeArgs(), shapeWitnessCSharp)...)

	return "<" + strings.Join(args, ", ") + ">"
}

// wholeTypeAliasAdapterBase rebuilds a pointer-adapter class BASE whose alias-qualified render
// collapsed to a WHOLE-TYPE `global using` alias — `imageꓸRGBA` = go.image_package.ΔRGBA,
// `ecdhꓸPublicKey` = go.crypto.ecdh_package.ΔPublicKey. Only a COLLISION-RENAMED type takes that
// route, and the alias is a single IDENTIFIER, not a qualified path, while the adapter is a MEMBER
// of the declaring package's class — so composing the adapter infix onto the alias names nothing
// (`imageꓸRGBAжImage` / `ecdhꓸPublicKeyж_ᴛ1`, CS0246). Rebuild the base as the file's package
// qualifier plus the type's EMITTED simple name, which is what the declaring generator composed the
// class from (image's own casts read `new ΔRGBAжImage(…)`). A render that already carries a
// qualifier — every un-renamed type, e.g. `ecdh.PrivateKey` — is returned untouched, so this is a
// no-op for them.
func wholeTypeAliasAdapterBase(aliasQualified, adapterBase, targetTypeName string) string {
	if strings.Contains(adapterBase, ".") {
		return adapterBase
	}

	if idx := strings.LastIndex(aliasQualified, "."); idx >= 0 {
		return aliasQualified[:idx+1] + simpleCSTypeName(targetTypeName)
	}

	return adapterBase
}

// foreignGenericAdapterIsOpen reports whether a pointer conversion of an instantiation of the FOREIGN
// generic `named` to `interfaceType` can go through ONE generic adapter over the generic's open type
// parameters (`fieldlib_ExpectedжField<T>`), rather than one non-generic adapter per closed
// instantiation (`sync_HashTrieMapжmapInterface`).
//
// It can when every method the interface requires is declared on the generic DEFINITION with a
// signature that mentions none of the definition's type parameters. Then every instantiation
// satisfies the interface the same way, and the adapter's members forward without naming T. Two
// instantiations of one such pair converted in one package (tsc's internal/module: packagejson's
// Expected[string] and Expected[map[string]string] as TypeValidatedField) composed one closed class
// twice on the closed route (CS0102/CS0111/CS0579/CS8646), because the closed name carries no type
// arguments.
//
// It cannot when a required method mentions a type parameter (internal/sync's HashTrieMap[any, any]
// against sync's mapInterface, `Load(key K)`): an adapter open over K could not implement the
// interface's `Load(any)`. Go's own rule then lets exactly one instantiation satisfy the interface,
// so the closed route is collision-free there. A generic interface and an interface the definition does
// not implement keep the closed route too, and so does a method PROMOTED through anything but one embedded
// interface field (openAdapterPromotion).
//
// The converter decides and the record says which: an open pair records the generic's DEFINITION
// (the typeof form, `GoImplement(typeof(Expected<>), typeof(Field), Pointer = true)`), which is the
// shape go2cs-gen reads as "emit the generic adapter". The cast site then names the generic adapter
// with the instantiation's arguments as C# type arguments, so the generator never has to re-derive
// Go method signatures, and the two sides cannot spell the name differently.
func foreignGenericAdapterIsOpen(named *types.Named, interfaceType types.Type) bool {
	origin := named.Origin()

	if origin.TypeParams().Len() == 0 {
		return false
	}

	if ifaceNamed, ok := types.Unalias(interfaceType).(*types.Named); ok && ifaceNamed.TypeArgs().Len() > 0 {
		return false
	}

	iface, ok := interfaceType.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 {
		return false
	}

	methods := types.NewMethodSet(types.NewPointer(origin))

	for i := range iface.NumMethods() {
		required := iface.Method(i)
		selection := methods.Lookup(required.Pkg(), required.Name())

		// A missing method (the definition does not implement it), or one promoted by a route the generic adapter
		// is not measured to compose, keeps the closed route.
		if selection == nil || (len(selection.Index()) != 1 && !openAdapterPromotion(origin, selection)) {
			return false
		}

		signature, ok := selection.Obj().Type().(*types.Signature)

		if !ok || mentionsTypeParam(signature, map[types.Type]bool{}) {
			return false
		}
	}

	return true
}

// foreignGenericInterfaceAdapterIsOpen reports whether a conversion of an instantiation of a FOREIGN generic type
// (the pointee, for a pointer target) to a generic interface goes through ONE generic adapter over both definitions,
// written in the consuming package: `cache_HandlerFuncsᴠHandler<T, TΔObject> : Handler<T, TΔObject>` for client-go's
// handler funcs passed by value inside a generic function, `cache_HandlerFuncsжHandler<T, TΔObject>` by pointer.
//
// It can when
//   - eligible holds (the caller's recordable pair),
//   - the type is declared in another assembly (not the -tests production-under-test package, not the white-box
//     bridge's production side, whose adapters follow the same-assembly routes) and is not itself an interface,
//   - the interface's arguments are the type's own arguments, position for position (foreignGenericInterfaceRecordName:
//     the function's type parameters, or composites of them such as `[]U`), so go2cs-gen constructs the interface over
//     the definition's parameters and every instantiation satisfies it the same way, and
//   - every method the interface requires is declared on the definition itself, in the receiver form the conversion
//     reaches (the pointer method set for a pointer, the value method set otherwise), or is promoted from one embedded
//     interface field (openAdapterPromotion). Any other promotion keeps today's routes.
//
// A CLOSED instantiation is eligible too, at its closed arguments: the closed route's adapter name carries no type
// arguments, so two closed instantiations of one pair composed one class twice. The closed route stays for an
// argument-dependent pair, which the definitions do not confirm, for a shape-witness carrier (`HandlerFuncs[*pod]`),
// whose non-generic adapter shares the name at another arity, and for an interface with a type parameter none of its
// methods names (interfaceHasPhantomTypeParam).
func (v *Visitor) foreignGenericInterfaceAdapterIsOpen(targetType, interfaceType types.Type, targetTypeName, interfaceTypeName string, eligible bool) bool {
	if !eligible {
		return false
	}

	pointer := false
	pointee := targetType

	if ptr, ok := types.Unalias(pointee).(*types.Pointer); ok {
		pointee, pointer = ptr.Elem(), true
	}

	named, ok := types.Unalias(pointee).(*types.Named)

	if !ok || isInterfaceType(named) {
		return false
	}

	pkg := named.Obj().Pkg()

	if pkg == nil || pkg == v.pkg || v.isSameAssemblyPkg(pkg) || v.whiteboxProductionObject(named.Obj()) || v.whiteboxBridgeObject(named.Obj()) {
		return false
	}

	if _, _, ok := foreignGenericInterfaceRecordName(targetType, interfaceType, interfaceTypeName); !ok {
		return false
	}

	if _, ok := v.openGenericImplementRecordName(targetType, targetTypeName); !ok {
		return false
	}

	iface, ok := interfaceType.Underlying().(*types.Interface)

	if !ok || iface.NumMethods() == 0 {
		return false
	}

	if !mentionsTypeParam(interfaceType, map[types.Type]bool{}) && interfaceHasPhantomTypeParam(interfaceType) {
		return false
	}

	var receiver types.Type = named.Origin()

	if pointer {
		receiver = types.NewPointer(receiver)
	}

	methods := types.NewMethodSet(receiver)

	for i := range iface.NumMethods() {
		required := iface.Method(i)

		if selection := methods.Lookup(required.Pkg(), required.Name()); selection == nil || (len(selection.Index()) != 1 && !openAdapterPromotion(named.Origin(), selection)) {
			return false
		}
	}

	return true
}

// openAdapterPromotion reports whether a method the generic DEFINITION origin reaches by promotion is promoted from
// one embedded INTERFACE field, the one promotion the open adapter is measured to compose: google.golang.org/grpc's
// GenericClientStream embeds ClientStream, so BidiStreamingClient's CloseSend reaches it through the embed. go2cs-gen
// forwards such a member on the open route exactly as on the closed one, by pointer through the box's value
// (`m_box.Value.CloseSend()`, the member TypeGenerator promotes onto the struct) and by value through the embedded
// field (`m_value.Named.Name()`), so nothing in the forward names a type argument. Two closed instantiations of
// grpc's pair composed one closed class twice; pinned by
// TestForeignClosedInstantiationsTakeTheOpenAdapterThroughPromotion. A promotion through an embedded struct or
// pointer, or deeper than one field, keeps the closed route: its forwarding takes go2cs-gen's other hops, which no
// open route has been measured through.
func openAdapterPromotion(origin *types.Named, selection *types.Selection) bool {
	if len(selection.Index()) != 2 {
		return false
	}

	structType, ok := origin.Underlying().(*types.Struct)

	if !ok || selection.Index()[0] >= structType.NumFields() {
		return false
	}

	field := structType.Field(selection.Index()[0])

	return field.Embedded() && isInterfaceType(field.Type())
}

// foreignOpenInterfaceAdapterArguments renders the type-argument list of an open foreign interface pair's generic
// adapter at a cast site: the rendered target's own list, witness arguments included (`<T, TΔObject>` of
// `cache.HandlerFuncs<T, TΔObject>`), or "" for a target rendered without one. The first '<' opens the target's own
// list: the name ahead of it is a package qualifier and the type's name, and Go declares no type inside a generic one,
// so nothing generic precedes it; nested arguments stay whole (`<map<@string, U>>`), pinned by
// TestForeignGenericOpenInterfaceCastCompositeArguments.
func foreignOpenInterfaceAdapterArguments(targetTypeName string) string {
	if idx := strings.Index(targetTypeName, "<"); idx >= 0 {
		return targetTypeName[idx:]
	}

	return ""
}

// interfaceHasPhantomTypeParam reports whether a generic interface declares a type parameter that none of its methods
// names (`Tagged[T]`, whose only method is `Tag() string`). Every instantiation of such an interface is the same method
// set, so nothing ties its argument to one parameter of the type converted to it: two sites can read two different
// positions (`Same[int, int]` as `Tagged[int]`, `Same[string, bool]` as `Tagged[bool]`), which one definition record
// cannot carry (recordGenericInterfaceImplementation drops it).
func interfaceHasPhantomTypeParam(interfaceType types.Type) bool {
	named, ok := types.Unalias(interfaceType).(*types.Named)

	if !ok {
		return false
	}

	iface, ok := named.Origin().Underlying().(*types.Interface)

	if !ok {
		return false
	}

	for i := range named.Origin().TypeParams().Len() {
		mentioned := false

		for j := range iface.NumMethods() {
			if typeMentionsTypeParam(iface.Method(j).Type(), named.Origin().TypeParams().At(i), map[types.Type]bool{}) {
				mentioned = true
				break
			}
		}

		if !mentioned {
			return true
		}
	}

	return false
}

// mentionsTypeParam reports whether t contains a type parameter anywhere in its structure, through
// func signatures, struct fields and interface methods as well as the element types
// typeContainsTypeParams follows.
func mentionsTypeParam(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}

	seen[t] = true

	switch typ := t.(type) {
	case *types.TypeParam:
		return true
	case *types.Alias:
		return mentionsTypeParam(types.Unalias(typ), seen)
	case *types.Pointer:
		return mentionsTypeParam(typ.Elem(), seen)
	case *types.Slice:
		return mentionsTypeParam(typ.Elem(), seen)
	case *types.Array:
		return mentionsTypeParam(typ.Elem(), seen)
	case *types.Chan:
		return mentionsTypeParam(typ.Elem(), seen)
	case *types.Map:
		return mentionsTypeParam(typ.Key(), seen) || mentionsTypeParam(typ.Elem(), seen)
	case *types.Named:
		if args := typ.TypeArgs(); args != nil {
			for i := range args.Len() {
				if mentionsTypeParam(args.At(i), seen) {
					return true
				}
			}
		}
	case *types.Signature:
		for _, tuple := range []*types.Tuple{typ.Params(), typ.Results()} {
			for i := range tuple.Len() {
				if mentionsTypeParam(tuple.At(i).Type(), seen) {
					return true
				}
			}
		}
	case *types.Struct:
		for i := range typ.NumFields() {
			if mentionsTypeParam(typ.Field(i).Type(), seen) {
				return true
			}
		}
	case *types.Interface:
		for i := range typ.NumMethods() {
			if mentionsTypeParam(typ.Method(i).Type(), seen) {
				return true
			}
		}
	}

	return false
}

// qualifyAdapterArguments writes the type arguments of an adapter's reference as the code around it can bind them: they
// arrive relative to the root (`forType<dep.io.lib.run_package.Object>`), and inside `go.sub.dep.io` the `dep` there is the
// nearer one (controller-runtime, go.sigs.k8s.io, over k8s.io/apimachinery: CS0234). The adapter's name stays as it is.
func (v *Visitor) qualifyAdapterArguments(reference string) string {
	name, arguments, found := strings.Cut(reference, "<")

	if !found {
		return reference
	}

	return name + v.qualifyPackageReferences("<"+arguments)
}

// identity, when given, is the struct's record spelling (see adapterNameMarker).
func adapterTypeRef(structTypeName string, interfaceTypeName string, identity ...string) string {
	ifaceSimple := interfaceTypeName

	// Keep a deferred dynamic-type marker intact (see valueAdapterTypeRef).
	if !strings.Contains(ifaceSimple, dynamicTypeMarkerPrefix) {
		if idx := strings.LastIndex(ifaceSimple, "."); idx >= 0 {
			ifaceSimple = ifaceSimple[idx+1:]
		}

		// A keyword-escaped interface part cannot carry its "@" marker into the composed
		// class name — see stripSanitizationMarkers.
		ifaceSimple = stripSanitizationMarkers(ifaceSimple)
	} else {
		// The adapter class is named without the interface's type arguments; a generic lift's marker carries them after it.
		ifaceSimple = stripAdapterInterfaceTypeArgs(ifaceSimple)
	}

	// A GENERIC struct's closed type-argument list must TRAIL the adapter name, not sit inside
	// it. `nistCurve<ж<P224Point>>` + PointerPrefix + `Curve` otherwise composes the malformed
	// `nistCurve<ж<P224Point>>жCurve` (an identifier with `<…>` mid-name — CS1526). Split the
	// base name from its `<…>` args so the reference reads `nistCurveжCurve<ж<P224Point>>`:
	// base+PointerPrefix+iface NAMES the ONE generic adapter class the generator emits (from the
	// open `nistCurve<Point>` form), and the closed args instantiate it. Non-generic names have
	// no `<`, so this is a no-op for them. Keep in sync with ImplementGenerator's generic-adapter
	// emission (which composes the class name identically via Symbols.PointerPrefix).
	structBase := structTypeName
	typeArgs := ""

	if idx := strings.Index(structTypeName, "<"); idx >= 0 {
		structBase = structTypeName[:idx]
		typeArgs = structTypeName[idx:]
	}

	// Strip "@" keyword-escape markers from the FINAL segment of the base (the part the
	// adapter name composes onto — `@fixed` alone, or a pre-qualified `os_@fixed`); a dotted
	// qualifier's own segments are separate tokens where a leading marker stays legal.
	if idx := strings.LastIndex(structBase, "."); idx >= 0 {
		structBase = structBase[:idx+1] + stripSanitizationMarkers(structBase[idx+1:])
	} else {
		structBase = stripSanitizationMarkers(structBase)
	}

	// Whether the interface side needs a package qualifier depends on the package's FINAL
	// GoImplement record set — which is not known until every file has been visited and
	// writePackageInfoFile has applied its skips and prunes. Defer the name (see
	// adapterNameCollisions.go); resolveAdapterNameMarkers rewrites it in place afterwards.
	// An anonymous lifted interface keeps the inline composition: its DYNTYPE payload must
	// reach the earlier dynamic-type barrier intact, and a lifted name is unique by
	// construction, so it can never be the colliding member of a group.
	if strings.Contains(ifaceSimple, dynamicTypeMarkerPrefix) {
		return structBase + PointerPrefix + ifaceSimple + typeArgs
	}

	// A CLOSED GENERIC interface contributes its BARE name to the adapter CLASS while the
	// [GoImplement] record keeps the CLOSED instantiation. The two are deliberately different and
	// the corpus already runs on that shape: crypto/elliptic records
	// `GoImplement<P224Point, nistPoint<P224Point>>` and its cast sites reference
	// `P224PointжnistPoint` — bare — across 17 committed records (ecdh, ecdsa, the fips140 siblings
	// and testing's `TBRun<T>`), every one of them compiling in the 344-assembly build.
	//
	// ⚠ It is not a preference: `digestжkeyedNamed<named>` is not an identifier a non-generic class
	// can carry, so composing the argument list into the name references a class the generator never
	// emits (CS0246) — the same failure the STRUCT side's split above exists to avoid, one operand
	// over. The generator composes from the bare name, so the converter must too; the closed form
	// stays in the record, which is what the generator reads to know WHICH instantiation the adapter
	// implements (COORD's ruling at mailbox 6ce444315: the bare name, keyed on the closed
	// instantiation).
	interfaceBase := interfaceTypeName

	if idx := strings.Index(interfaceBase, "<"); idx > 0 && strings.HasSuffix(interfaceBase, ">") {
		interfaceBase = interfaceBase[:idx]
	}

	return adapterNameMarker(structBase, interfaceBase, identity...) + typeArgs
}

// interfaceTypeLiteralTarget reports the ANONYMOUS interface type literal a conversion targets --
// `interface{}(x)` / `interface{ Foo() int }(x)`, parenthesised or not -- or nil when the call's
// callee is anything else. A NAMED interface target is deliberately not reported: it has a
// types.Object, so isTypeConversion's ordinary peel already resolves it.
func interfaceTypeLiteralTarget(fun ast.Expr) *ast.InterfaceType {
	for {
		switch expr := fun.(type) {
		case *ast.ParenExpr:
			fun = expr.X
		case *ast.InterfaceType:
			return expr
		default:
			return nil
		}
	}
}

// openGenericImplementRecordPrefix opens the record name of an open-generic implementation (`typeof(sliceIter<>)`, or
// its pointer form `ж<typeof(sliceIter<>)>`), which writePackageInfoFile emits as the TYPEOF form of GoImplement.
const openGenericImplementRecordPrefix = "typeof("

// openGenericImplementRecordName renders the definition of a generic named target as the record name the package-info
// writer emits as `typeof(Name<>)`: the rendered name up to its type-argument list, with one comma per extra type
// parameter. It reports false for a target that is not a generic named type.
func (v *Visitor) openGenericImplementRecordName(targetType types.Type, targetTypeName string) (string, bool) {
	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok {
		return "", false
	}

	// A shape-witness carrier's C# arity counts its witness parameters too, less the erased pointer-method positions
	// they replace (shapeWitnessArityDelta), and a function-local type's is the parameters its lift declares
	// (localTypeArgs).
	typeParams := named.Origin().TypeParams().Len() + shapeWitnessArityDelta(named.Origin().Obj()) + len(v.localTypeArgs(named)) + len(v.localGenericOuterParams(named))
	base, _, hasArgs := strings.Cut(targetTypeName, "<")

	if typeParams == 0 || !hasArgs || base == "" {
		return "", false
	}

	return openGenericImplementRecordPrefix + base + "<" + strings.Repeat(",", typeParams-1) + ">)", true
}

// genericSourceAdapterIsOpen reports whether an interface-sourced conversion whose SOURCE is an instantiation of a
// generic interface (`var i Nower[int] = b`, b an ifc.Getter[int]) takes ONE generic adapter over the source's
// definition, `ifc_GetterᴠNower<T> : Nower<T>`, and returns the interface side of its definition record:
// `typeof(Nower<>)` for a generic target, the target's own name for one that is not generic. The pair is open when
//   - the target is not generic, or its type arguments are the source's, position by position, and
//   - the source instantiated at its OWN type parameters implements the target instantiated at those same parameters.
//
// That holds for every instantiation of the pair or for none, so one pair is never both open and closed, and go2cs-gen
// rebuilds the target from the two definitions position by position. Any other pair (`Getter[int]` to
// `interface{ Get() int }`, whose Get the source returns as T) keeps one adapter class per conversion. A shape-witness
// carrier on either side, whose C# arity is not its Go arity, is never open.
func genericSourceAdapterIsOpen(sourceType, targetType types.Type, targetTypeName string) (string, bool) {
	source, ok := types.Unalias(sourceType).(*types.Named)

	if !ok || !isInterfaceType(source) || source.TypeArgs().Len() == 0 || shapeWitnessArity(source.Origin().Obj()) != 0 {
		return "", false
	}

	target, ok := types.Unalias(targetType).(*types.Named)

	if ok && (!isInterfaceType(target) || shapeWitnessArity(target.Origin().Obj()) != 0) {
		return "", false
	}

	// An anonymous target that names no type parameter, `interface{ foo() }`, is lifted to an interface that is not
	// generic, and is recorded by the lift's name.
	if _, anonymous := types.Unalias(targetType).(*types.Interface); !ok && (!anonymous || mentionsTypeParam(targetType, map[types.Type]bool{})) {
		return "", false
	}

	params := source.Origin().TypeParams()
	openArgs := make([]types.Type, params.Len())

	for i := range params.Len() {
		openArgs[i] = params.At(i)
	}

	openSource, err := types.Instantiate(nil, source.Origin(), openArgs, false)

	if err != nil {
		return "", false
	}

	openTarget := targetType
	recordName := targetTypeName
	count := 0

	if target != nil {
		count = target.TypeArgs().Len()
	}

	if count > 0 {
		if count != source.TypeArgs().Len() || target.Origin().TypeParams().Len() != count {
			return "", false
		}

		for i := range count {
			if !types.Identical(target.TypeArgs().At(i), source.TypeArgs().At(i)) {
				return "", false
			}
		}

		if openTarget, err = types.Instantiate(nil, target.Origin(), openArgs, false); err != nil {
			return "", false
		}

		base, _, hasArgs := strings.Cut(targetTypeName, "<")

		if !hasArgs || base == "" {
			return "", false
		}

		recordName = openGenericImplementRecordPrefix + base + "<" + strings.Repeat(",", count-1) + ">)"
	}

	iface, ok := openTarget.Underlying().(*types.Interface)

	if !ok || iface.Empty() || !types.Implements(openSource, iface) {
		return "", false
	}

	return recordName, true
}

// genericInterfaceRecordName renders a generic interface's DEFINITION as the interface side of an open record,
// `typeof(Value<>)`, when each of its type arguments is one of the generic named target's type parameters: every
// target argument (the pointee's, for a pointer target) a distinct type parameter, and every interface argument
// identical to one of them. positions names, for each interface argument in order, the target parameter it is:
// `listMerger[T, V]` implementing `Value[V]` is [1]. It is nil when the interface takes the target's parameters in
// order, which go2cs-gen assumes when the record names none. It reports false for any other pair (`Value[[]T]`).
//
// A shape-witness carrier has a C# arity that is not its Go arity, so a carrier INTERFACE takes a record only for the
// identity: it takes the target's parameters in order and both definitions place their witnesses alike
// (shapeWitnessSameLayout), so go2cs-gen's position-by-position construction lands each witness parameter on its own.
// client-go's tools/cache returns `&typedSharedIndexInformer[T]{…}` as `TypedSharedIndexInformer[T]`, recorded as
// `typeof(TypedInformer<,>)` with the witness counted. Any other choice of a carrier's parameters reports false.
//
// An interface that carries no witness names Go parameters alone, whether or not the target is a carrier: `Mem[T]`,
// `Mem<T, TΔObject>` in C#, implementing `Store[T]` is [0]. positions count C# parameters, which drop an erased
// pointer-method parameter (shapeWitnessErasedPosition) on both sides: `maker[T, P]` as `Maker[T, P]` is
// `maker<T, PΔSetter>` as `Maker<T>`, [0] again.
//
// A FUNCTION-LOCAL type takes the parameters its lift declares as its type arguments (localTypeArgs, passed in as
// targetLocal and ifaceLocal, which a package-level type has none of): `typeof(localWrapped_wrap<>)`.
func genericInterfaceRecordName(targetType, interfaceType types.Type, interfaceTypeName string, targetLocal, ifaceLocal []*types.TypeParam) (string, []int, []int, bool) {
	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	target, ok := types.Unalias(targetType).(*types.Named)

	if !ok {
		return "", nil, nil, false
	}

	iface, ok := types.Unalias(interfaceType).(*types.Named)

	if !ok || !isInterfaceType(iface) {
		return "", nil, nil, false
	}

	ifaceArgs := make([]types.Type, 0, iface.TypeArgs().Len())

	for i := range iface.TypeArgs().Len() {
		ifaceArgs = append(ifaceArgs, iface.TypeArgs().At(i))
	}

	ifaceParamCount := iface.Origin().TypeParams().Len()

	// A function-local interface over the enclosing function's parameters takes them as its type arguments, in the
	// order its lift declares them (localTypeArgs): `typeof(localIface_getter<>)`.
	if len(ifaceArgs) == 0 {
		for _, captured := range ifaceLocal {
			ifaceArgs = append(ifaceArgs, captured)
		}

		ifaceParamCount = len(ifaceArgs)
	}

	targetArgs := make([]types.Type, 0, target.TypeArgs().Len())

	for i := range target.TypeArgs().Len() {
		targetArgs = append(targetArgs, target.TypeArgs().At(i))
	}

	// A function-local target takes its lift's parameters the same way: `typeof(localWrapped_wrap<>)`.
	if len(targetArgs) == 0 {
		for _, captured := range targetLocal {
			targetArgs = append(targetArgs, captured)
		}
	}

	count, ifaceCount := len(targetArgs), len(ifaceArgs)

	targetObj, ifaceObj := target.Origin().Obj(), iface.Origin().Obj()
	witnessed := shapeWitnessArity(ifaceObj) != 0

	if count == 0 || ifaceCount == 0 || ifaceParamCount != ifaceCount || witnessed && !shapeWitnessSameLayout(targetObj, ifaceObj) {
		return "", nil, nil, false
	}

	parameters := make(map[*types.TypeParam]int, count)

	for i := range count {
		param, isParam := targetArgs[i].(*types.TypeParam)

		if !isParam {
			return "", nil, nil, false
		}

		if _, seen := parameters[param]; seen {
			return "", nil, nil, false
		}

		parameters[param] = i
	}

	positions := make([]int, ifaceCount)
	inOrder := ifaceCount == count
	wider := false

	for i := range ifaceCount {
		param, isParam := ifaceArgs[i].(*types.TypeParam)

		if !isParam {
			return "", nil, nil, false
		}

		position, found := parameters[param]

		if !found {
			wider = true
			continue
		}

		positions[i] = position
		inOrder = inOrder && position == i
	}

	base, _, hasArgs := strings.Cut(interfaceTypeName, "<")

	if !hasArgs || base == "" || witnessed && (!inOrder || wider) {
		return "", nil, nil, false
	}

	record := openGenericImplementRecordPrefix + base + "<" + strings.Repeat(",", ifaceCount+shapeWitnessArityDelta(ifaceObj)-1) + ">)"

	// An interface over parameters the target does not take, `setter[K, V]` (a function-local interface binds every
	// parameter of its function) implemented by `*gval[V]`: the adapter is generic over the INTERFACE's parameters and
	// wraps the target constructed from them, `gvalжsetter<K, V>` wrapping `gval<V>`. targetPositions names, for each
	// target parameter in order, the interface argument it is ([1]); each must be a distinct one.
	if wider {
		// No row has a wider pair where a side also carries a witness or erases a pointer-method parameter.
		if shapeWitnessArityDelta(targetObj) != 0 || shapeWitnessArityDelta(ifaceObj) != 0 {
			return "", nil, nil, false
		}

		arguments := make(map[*types.TypeParam]int, ifaceCount)

		for i := range ifaceCount {
			param := ifaceArgs[i].(*types.TypeParam)

			if _, seen := arguments[param]; seen {
				return "", nil, nil, false
			}

			arguments[param] = i
		}

		targetPositions := make([]int, count)

		for i := range count {
			position, found := arguments[targetArgs[i].(*types.TypeParam)]

			if !found {
				return "", nil, nil, false
			}

			targetPositions[i] = position
		}

		return record, nil, targetPositions, true
	}

	if !witnessed {
		if positions, inOrder, ok = csharpRecordPositions(targetObj, ifaceObj, count, positions); !ok {
			return "", nil, nil, false
		}
	}

	if inOrder {
		positions = nil
	}

	// A carrier's C# arity counts the witness parameters both definitions place alike.
	return record, positions, nil, true
}

// csharpRecordPositions rewrites the positions of a record whose interface carries no witness, given over Go's type
// parameters, as positions of the C# ones go2cs-gen constructs the interface over, and reports whether they are the
// target's own parameters in order. It fails where only one side erases a parameter the pair shares.
func csharpRecordPositions(target, iface types.Object, targetCount int, positions []int) ([]int, bool, bool) {
	kept := make([]int, 0, len(positions))
	inOrder := true

	for i, position := range positions {
		erased := shapeWitnessErasedPosition(iface, i)

		if erased != shapeWitnessErasedPosition(target, position) {
			return nil, false, false
		}

		if erased {
			continue
		}

		position = shapeWitnessKeptPosition(target, position)
		inOrder = inOrder && position == len(kept)
		kept = append(kept, position)
	}

	return kept, inOrder && len(kept) == targetCount+shapeWitnessArityDelta(target), true
}

// widerInterfaceAdapterArguments is the C# type-argument list of the pointer adapter for a local generic target
// converted to a generic interface over parameters the target does not take (genericInterfaceRecordName reports
// targetPositions): the interface's own arguments, `<K, V>` for `setter[K, V]` over `*gval[V]`. Empty for any other pair.
func (v *Visitor) widerInterfaceAdapterArguments(targetType, interfaceType types.Type, interfaceTypeName string) string {
	ifaceLocal := v.localTypeArgs(interfaceType)

	if _, _, targetPositions, ok := genericInterfaceRecordName(targetType, interfaceType, interfaceTypeName, v.localRecordTypeArgs(targetType), ifaceLocal); !ok || targetPositions == nil {
		return ""
	}

	return v.interfaceAdapterArguments(interfaceType)
}

// interfaceAdapterArguments is the C# type-argument list a generic interface is instantiated at, `<K, V>` for
// `setter[K, V]`: its own arguments, or the parameters a function-local interface's lift declares (localTypeArgs).
func (v *Visitor) interfaceAdapterArguments(interfaceType types.Type) string {
	var args []types.Type

	if iface, ok := types.Unalias(interfaceType).(*types.Named); ok && iface.TypeArgs().Len() > 0 {
		for i := range iface.TypeArgs().Len() {
			args = append(args, iface.TypeArgs().At(i))
		}
	} else {
		for _, captured := range v.localTypeArgs(interfaceType) {
			args = append(args, captured)
		}
	}

	spelled := make([]string, len(args))

	for i, arg := range args {
		spelled[i] = v.getCSharpTypeName(arg)
	}

	return "<" + strings.Join(spelled, ", ") + ">"
}

// plainNamedTarget is a conversion target's defined type (the pointee, for a pointer target) when it is neither generic
// nor an interface, else nil.
func plainNamedTarget(targetType types.Type) *types.Named {
	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok || named.TypeArgs().Len() > 0 || isInterfaceType(named) {
		return nil
	}

	return named
}

// takesFirstInterfaceChoice reports whether a generic type is converted to a generic interface at the type arguments that a
// record of the pair stands for. A pair is recorded by its two definitions, so one choice of the type's parameters can have its
// class: with `type Named[T any] interface{ Name() string }`, a `pair[A, B]` is a Named[A], a Named[B] and a Named[bool]. The
// choice is the parameters in order where the type implements the interface so, else the first positions where it does, and
// every place of the package decides alike. True where no choice fits, as with a type that has the methods at some arguments
// only: other rules serve it.
func takesFirstInterfaceChoice(targetType, interfaceType types.Type) bool {
	_, isPointer := types.Unalias(targetType).(*types.Pointer)
	target, isNamed := types.Unalias(promotionDeref(targetType)).(*types.Named)
	iface, isNamedInterface := types.Unalias(interfaceType).(*types.Named)

	if !isNamed || !isNamedInterface || iface.TypeArgs().Len() == 0 || target.TypeArgs().Len() == 0 {
		return true
	}

	taken := func(choice []int) bool {
		for i, position := range choice {
			if !types.Identical(iface.TypeArgs().At(i), target.TypeArgs().At(position)) {
				return false
			}
		}

		return true
	}

	parameters, count := target.Origin().TypeParams(), iface.TypeArgs().Len()

	if math.Pow(float64(parameters.Len()), float64(count)) > 1000 {
		return true
	}

	own := make([]types.Type, parameters.Len())

	for i := range own {
		own[i] = parameters.At(i)
	}

	definition, err := types.Instantiate(nil, target.Origin(), own, false)

	if err != nil {
		return true
	}

	if isPointer {
		definition = types.NewPointer(definition)
	}

	implements := func(choice []int) bool {
		args := make([]types.Type, count)

		for i, position := range choice {
			args[i] = own[position]
		}

		instance, err := types.Instantiate(nil, iface.Origin(), args, false)

		if err != nil {
			return false
		}

		methods, isInterface := instance.Underlying().(*types.Interface)

		// Beside comparable the methods decide: whether the type is comparable depends on its arguments.
		if isInterface && isMethodSetBeyondComparable(methods) {
			missing, _ := types.MissingMethod(definition, methods, true)
			return missing == nil
		}

		return isInterface && types.Implements(definition, methods)
	}

	inOrder := make([]int, count)

	for i := range inOrder {
		inOrder[i] = i
	}

	if count <= len(own) && implements(inOrder) {
		return taken(inOrder)
	}

	for choice := make([]int, count); ; {
		if implements(choice) {
			return taken(choice)
		}

		last := count - 1

		for ; last >= 0 && choice[last] == len(own)-1; last-- {
			choice[last] = 0
		}

		if last < 0 {
			return true
		}

		choice[last]++
	}
}

// fixedTargetOfOpenInterface reports a target that names no type parameter, converted to a generic interface that does.
func fixedTargetOfOpenInterface(targetType, interfaceType types.Type) bool {
	iface, ok := types.Unalias(interfaceType).(*types.Named)

	return ok && isInterfaceType(iface) && iface.TypeArgs().Len() > 0 && !isInterfaceType(targetType) &&
		mentionsTypeParam(interfaceType, map[types.Type]bool{}) && !mentionsTypeParam(targetType, map[types.Type]bool{})
}

// plainTargetInterfaceAdapter returns the record name of the interface side, `typeof(Option<>)`, and the adapter's
// type-argument list, `<T>`, for a target with no type parameters converted to a generic interface whose arguments name
// type parameters of the enclosing function. Both are empty for any other pair.
//
// The adapter is generic over the interface's own parameters, so the target has to implement the interface at every
// argument: a type whose `Get() int` implements `Pair[K, int]` alone reports false. A shape-witness carrier interface,
// whose C# parameters are not its Go parameters, reports false too.
func (v *Visitor) plainTargetInterfaceAdapter(targetType, interfaceType types.Type, interfaceTypeName string) (string, string) {
	target := plainNamedTarget(targetType)

	if target == nil || len(v.localRecordTypeArgs(targetType)) > 0 {
		return "", ""
	}

	// A production type an external test converts is declared in the same assembly under another package class, whose
	// adapters are named differently.
	if pkg := target.Obj().Pkg(); pkg != nil && pkg != v.pkg && v.isSameAssemblyPkg(pkg) {
		return "", ""
	}

	iface, ok := types.Unalias(interfaceType).(*types.Named)

	if !ok || !isInterfaceType(iface) {
		return "", ""
	}

	ifaceObj := iface.Origin().Obj()

	if shapeWitnessArity(ifaceObj) != 0 || shapeWitnessArityDelta(ifaceObj) != 0 {
		return "", ""
	}

	arity := iface.TypeArgs().Len()

	if arity == 0 {
		// A function-local interface is itself written over the function's parameters, so the checker's own admission of
		// the conversion holds for every one.
		arity = len(v.localTypeArgs(interfaceType))
	} else {
		if !mentionsTypeParam(interfaceType, map[types.Type]bool{}) {
			return "", ""
		}

		parameters := iface.Origin().TypeParams()
		ownArguments := make([]types.Type, parameters.Len())

		for i := range parameters.Len() {
			ownArguments[i] = parameters.At(i)
		}

		definition, err := types.Instantiate(nil, iface.Origin(), ownArguments, false)

		if err != nil {
			return "", ""
		}

		if methods, ok := definition.Underlying().(*types.Interface); !ok || !types.Implements(targetType, methods) {
			return "", ""
		}
	}

	base, _, hasArgs := strings.Cut(interfaceTypeName, "<")

	if arity == 0 || !hasArgs || base == "" {
		return "", ""
	}

	return openGenericImplementRecordPrefix + base + "<" + strings.Repeat(",", arity-1) + ">)", v.interfaceAdapterArguments(interfaceType)
}

// foreignGenericInterfaceRecordName is genericInterfaceRecordName for the FOREIGN open route
// (foreignGenericInterfaceAdapterIsOpen), which also takes a type argument that is a COMPOSITE of the function's type
// parameters: `Box[[]U]` as `Getter[[]U]`, `&Box[map[string]U]` as `Getter[map[string]U]`. The generic adapter
// go2cs-gen mints over the two definitions serves any instantiation whose interface arguments are the target's own
// arguments, position for position, so the positions come from identity at the site (each interface argument
// identical to one of the target's arguments) and are confirmed at the DEFINITIONS: the target's origin, over its own
// parameters, implements the interface's origin instantiated at the parameters those positions name. Where two target
// arguments are identical (`Pair[U, U]` as `Valuer[U]`) the choice the definitions confirm is taken, so the adapter
// forwards to the method that returns the interface's argument. A shape-witness carrier INTERFACE keeps the identity
// rule of genericInterfaceRecordName, whose arity accounting the witness parameters need.
func foreignGenericInterfaceRecordName(targetType, interfaceType types.Type, interfaceTypeName string) (string, []int, bool) {
	// A foreign target is never a function-local type, so it passes no lifted parameters (the union of train 38:
	// this route predates the function-local record arguments and keeps its behavior).
	if record, positions, targetPositions, ok := genericInterfaceRecordName(targetType, interfaceType, interfaceTypeName, nil, nil); ok && targetPositions == nil {
		return record, positions, true
	}

	pointer := false

	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType, pointer = ptr.Elem(), true
	}

	target, ok := types.Unalias(targetType).(*types.Named)

	if !ok {
		return "", nil, false
	}

	iface, ok := types.Unalias(interfaceType).(*types.Named)

	if !ok || !isInterfaceType(iface) {
		return "", nil, false
	}

	count, ifaceCount := target.TypeArgs().Len(), iface.TypeArgs().Len()
	targetParams, ifaceParams := target.Origin().TypeParams(), iface.Origin().TypeParams()

	if count == 0 || ifaceCount == 0 || targetParams.Len() != count || ifaceParams.Len() != ifaceCount ||
		shapeWitnessArity(iface.Origin().Obj()) != 0 {
		return "", nil, false
	}

	// A CLOSED site takes the same route: the definitions confirm below that every instantiation satisfies the
	// interface the same way, so two closed instantiations of one pair (grpc's GenericClientStream[Req, Res] as
	// BidiStreamingClient[Req, Res] at two message pairs) share the one generic adapter. On the closed route each
	// composed the same un-suffixed class again (CS0102/CS0111). An argument-dependent pair, which only the closed
	// arguments satisfy, fails that confirmation and keeps the closed route, where exactly one instantiation can
	// satisfy the interface; so does a shape-witness carrier interface (above).

	candidates := make([][]int, ifaceCount)

	for i := range ifaceCount {
		for j := range count {
			if types.Identical(iface.TypeArgs().At(i), target.TypeArgs().At(j)) {
				candidates[i] = append(candidates[i], j)
			}
		}

		if len(candidates[i]) == 0 {
			return "", nil, false
		}
	}

	// The target's definition instantiated at its OWN parameters, as genericSourceAdapterIsOpen reads a source.
	ownArgs := make([]types.Type, count)

	for j := range count {
		ownArgs[j] = targetParams.At(j)
	}

	receiver, err := types.Instantiate(nil, target.Origin(), ownArgs, false)

	if err != nil {
		return "", nil, false
	}

	if pointer {
		receiver = types.NewPointer(receiver)
	}

	positions := make([]int, ifaceCount)
	var confirmed func(i int) bool

	confirmed = func(i int) bool {
		if i == ifaceCount {
			args := make([]types.Type, ifaceCount)

			for k, position := range positions {
				args[k] = targetParams.At(position)
			}

			instance, err := types.Instantiate(nil, iface.Origin(), args, false)

			if err != nil {
				return false
			}

			definition, ok := instance.Underlying().(*types.Interface)

			return ok && types.Implements(receiver, definition)
		}

		for _, position := range candidates[i] {
			positions[i] = position

			if confirmed(i + 1) {
				return true
			}
		}

		return false
	}

	if !confirmed(0) {
		return "", nil, false
	}

	base, _, hasArgs := strings.Cut(interfaceTypeName, "<")

	if !hasArgs || base == "" {
		return "", nil, false
	}

	positions, inOrder, ok := csharpRecordPositions(target.Origin().Obj(), iface.Origin().Obj(), count, positions)

	if !ok {
		return "", nil, false
	}

	if inOrder {
		positions = nil
	}

	return openGenericImplementRecordPrefix + base + "<" + strings.Repeat(",", ifaceCount+shapeWitnessArityDelta(iface.Origin().Obj())-1) + ">)", positions, true
}

// recordableLocalGenericValue reports whether a recordable target (the pointee, for a pointer target) is a LOCAL generic
// named type that is neither an interface nor a func type: a struct or a named slice, map or array, which go2cs-gen gives
// a value partial or a pointer adapter over its open definition. A func type takes the value arm of its own
// (recordableValueLocalFunc), and an interface source the open generic-source record.
func (v *Visitor) recordableLocalGenericValue(recordable bool, targetType types.Type) bool {
	if !recordable {
		return false
	}

	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	named, ok := types.Unalias(targetType).(*types.Named)

	if !ok || named.TypeArgs().Len() == 0 && len(v.localTypeArgs(named)) == 0 {
		return false
	}

	switch named.Underlying().(type) {
	case *types.Interface, *types.Signature:
		return false
	}

	return true
}

// localRecordTypeArgs is localTypeArgs for a conversion's target, the pointee for a pointer target.
func (v *Visitor) localRecordTypeArgs(targetType types.Type) []*types.TypeParam {
	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	return v.localTypeArgs(targetType)
}

// anonymousInterfaceEmbeds reports whether source is an ANONYMOUS interface that embeds target, directly or through
// an interface it embeds; the lift of such an interface lists every embedded interface as a C# base.
func anonymousInterfaceEmbeds(source, target types.Type) bool {
	iface, ok := types.Unalias(source).(*types.Interface)

	if !ok {
		return false
	}

	return interfaceEmbedsType(iface, types.Unalias(target), 0)
}

// namedInterfaceEmbeds reports whether source is a NAMED interface that embeds target, directly or through an
// interface it embeds; its C# declaration lists every embedded interface as a base, as an anonymous lift does.
func namedInterfaceEmbeds(source, target types.Type) bool {
	named, ok := types.Unalias(source).(*types.Named)

	if !ok {
		return false
	}

	iface, ok := named.Underlying().(*types.Interface)

	if !ok {
		return false
	}

	return interfaceEmbedsType(iface, types.Unalias(target), 0)
}

func interfaceEmbedsType(iface *types.Interface, target types.Type, depth int) bool {
	if depth > 16 {
		return false
	}

	for i := range iface.NumEmbeddeds() {
		embedded := types.Unalias(iface.EmbeddedType(i))

		if types.Identical(embedded, target) {
			return true
		}

		if inner, ok := embedded.Underlying().(*types.Interface); ok && interfaceEmbedsType(inner, target, depth+1) {
			return true
		}
	}

	return false
}

// interfaceAliasTarget follows the chain of DEFINED types over a named interface that visitTypeSpec emits as `global
// using` aliases (interfaceAliasRHS), and answers the type C# finally names: `type breakoutError error` is `error`,
// and `type A B` with `type B io.Reader` is `io.Reader`, through any Go alias on the way. Any other type is answered as it is. The RHS is read from the
// declaring package's syntax, as the declaration and its descriptor carrier read it; a package loaded without syntax
// stops the chain where it is, which keeps the conversion it had.
func interfaceAliasTarget(t types.Type) types.Type {
	for range 16 {
		named, ok := types.Unalias(t).(*types.Named)

		if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
			return t
		}

		if _, isInterface := named.Underlying().(*types.Interface); !isInterface {
			return t
		}

		handle := descriptorCarrierPackage(named.Obj().Pkg())

		if handle == nil {
			return t
		}

		target, ok := usingAliasTargetType(handle, named.Obj())

		if !ok || target == nil || types.Identical(target, t) {
			return t
		}

		// A Go alias in the chain (`type OverAlias ShapeAlias` with `type ShapeAlias = Shape`) is read through, so the
		// chain ends at the interface the alias names and not at the alias (a second record for one C# type).
		t = types.Unalias(target)
	}

	return t
}

// typeParamReachesInterface reports whether a value of type parameter tp is already, in C#, the interface target:
// the constraint is target itself, embeds it (Go embedding is C# inheritance), or is a package-level named
// method-set interface that inherits target as a structural base (getStructuralInterfaceBases: an exported,
// non-generic interface of a package the constraint's own package imports, with fewer methods, that the
// constraint implements).
func typeParamReachesInterface(tp *types.TypeParam, target types.Type) bool {
	target = types.Unalias(target)
	constraint := types.Unalias(tp.Constraint())

	if types.Identical(constraint, target) {
		return true
	}

	constraintIface, ok := constraint.Underlying().(*types.Interface)

	if !ok {
		return false
	}

	if interfaceEmbedsType(constraintIface, target, 0) {
		return true
	}

	named, ok := constraint.(*types.Named)

	if !ok || named.Obj().Pkg() == nil || named.Obj().Parent() != named.Obj().Pkg().Scope() || !constraintIface.IsMethodSet() {
		return false
	}

	targetNamed, ok := target.(*types.Named)

	if !ok || targetNamed.Obj().Pkg() == nil || !targetNamed.Obj().Exported() || targetNamed.TypeParams().Len() > 0 {
		return false
	}

	targetIface, ok := targetNamed.Underlying().(*types.Interface)

	if !ok || !targetIface.IsMethodSet() || targetIface.NumMethods() == 0 || targetIface.NumMethods() >= constraintIface.NumMethods() {
		return false
	}

	return interfaceHasCSBase(named, target, 0)
}

// interfaceHasCSBase reports whether the C# declaration of the interface source is target, or leads to it through its
// bases: the interfaces it embeds and, for a package-level method-set interface, the structural bases its declaration
// lists (structuralInterfaceBaseSet). A defined type over an interface is the interface it aliases (`type mine
// fmt.Stringer` is fmt.Stringer in C#). It reads the types alone, so the answer does not depend on which declaration was
// visited first.
func interfaceHasCSBase(source, target types.Type, depth int) bool {
	source, target = types.Unalias(interfaceAliasTarget(source)), types.Unalias(interfaceAliasTarget(target))

	if types.Identical(source, target) {
		return true
	}

	iface, ok := source.Underlying().(*types.Interface)

	if !ok || depth > 16 {
		return false
	}

	var embeddedTypes []types.Type

	for i := range iface.NumEmbeddeds() {
		if embedType := iface.EmbeddedType(i); types.IsInterface(embedType) {
			if interfaceHasCSBase(embedType, target, depth+1) {
				return true
			}

			embeddedTypes = append(embeddedTypes, embedType)
		}
	}

	named, ok := source.(*types.Named)

	if !ok || named.Obj().Pkg() == nil || named.Obj().Parent() != named.Obj().Pkg().Scope() || !iface.IsMethodSet() {
		return false
	}

	for _, base := range structuralInterfaceBaseSet(named, named.Obj().Pkg(), embeddedTypes) {
		if interfaceHasCSBase(base, target, depth+1) {
			return true
		}
	}

	return false
}

// constraintInterfaceTakesImplementer reports whether interfaceType is a non-generic interface that lists both
// methods and a type term, the constraint visitInterfaceType emits with the implementer as its type argument
// (`Stringer<ΔT>`). The interface is named, or an inline constraint (`[T interface{ ~string; String() string }]`),
// whose lift (`inline_T<ΔT>`) takes the same list. An interface whose only non-method element is `comparable`
// adds no term and stays arity 0.
func constraintInterfaceTakesImplementer(interfaceType types.Type) bool {
	var iface *types.Interface

	switch t := types.Unalias(interfaceType).(type) {
	case *types.Named:
		if t.TypeParams().Len() > 0 {
			return false
		}

		iface, _ = t.Underlying().(*types.Interface)
	case *types.Interface:
		iface = t
	}

	return iface != nil && iface.NumMethods() > 0 && len(constraintTermTypes(iface)) > 0 && !interfaceTermsAreFuncs(iface)
}

// adapterPackagePrefix returns the prefix of an adapter's name for a type of another package, `<package>_`. go2cs-gen cuts
// it from the package's class (ForeignPackagePrefix), `builtin_package`, which is the Go name as it is. So no rename that
// a bare use of the name takes belongs here: `Δbuiltin_JsonEncoderжEncoder` was declared by nobody (CS0246, nats.go).
func adapterPackagePrefix(pkg *types.Package) string {
	return pkg.Name() + "_"
}

// foreignAnonymousLiftPrefix returns the adapter-name prefix go2cs-gen composes for a source value whose type is an
// ANONYMOUS interface lifted by another assembly's package, `<package class without its suffix>_`, or "". The lift's
// C# name arrives qualified by its package class (importedDynamicInterfaceName, importedIdenticalInterfaceLift); the
// owning package is the transitive import whose class qualifies it, and it is foreign under the same rule the named
// arm applies (not this package, not a same-assembly test package, or the white-box bridge's production target). The
// prefix is cut from the class name itself, as ForeignPackagePrefix in go2cs-gen cuts it, so both sides agree.
func (v *Visitor) foreignAnonymousLiftPrefix(sourceType types.Type, sourceTypeName string, whiteboxProductionTarget bool) string {
	if _, anonymous := types.Unalias(sourceType).(*types.Interface); !anonymous || v.pkg == nil || strings.Contains(sourceTypeName, dynamicTypeMarkerPrefix) {
		return ""
	}

	dot := strings.LastIndex(sourceTypeName, ".")

	if dot < 0 {
		return ""
	}

	qualifier := strings.TrimPrefix(sourceTypeName[:dot], "global::")
	liftName := sourceTypeName[dot+1:]
	className := qualifier

	if idx := strings.LastIndex(className, "."); idx >= 0 {
		className = className[idx+1:]
	}

	if !strings.HasSuffix(className, PackageSuffix) || len(className) == len(PackageSuffix) {
		return ""
	}

	seen := map[*types.Package]bool{v.pkg: true}
	level := []*types.Package{v.pkg}

	for len(level) > 0 {
		var next []*types.Package

		for _, p := range level {
			for _, imported := range p.Imports() {
				if seen[imported] {
					continue
				}

				seen[imported] = true
				next = append(next, imported)

				// Qualified exactly as a lift name is (getSanitizedImport + "." + name, then convertToCSTypeName), and cut
				// back to the class: converted alone, the class path's last segment reads as a bare package name and is Δ-marked.
				classPath := convertToCSTypeName(getSanitizedImport(packageClassPath(imported.Path(), imported.Name())+PackageSuffix) + "." + liftName)
				classPath = strings.TrimSuffix(classPath, "."+liftName)

				if qualifier != classPath && !strings.HasSuffix(qualifier, "."+classPath) {
					continue
				}

				if v.isSameAssemblyPkg(imported) && !whiteboxProductionTarget {
					return ""
				}

				return className[:len(className)-len(PackageSuffix)] + "_"
			}
		}

		level = next
	}

	return ""
}

// typeParamConvertsDynamically reports whether a value of type parameter tp converted to interfaceType takes the run-time
// route above (`((any)(x).OrTypedNilOf())?._<I>()`) rather than C#'s implicit conversion to a constraint that reaches
// the interface: a non-empty interface target the parameter's C# clause does not reach, an unerased pointer core, or
// a witnessed parameter whose clause is dropped. A type-parameter target is not an interface value and never does.
func (v *Visitor) typeParamConvertsDynamically(tp *types.TypeParam, interfaceType types.Type) bool {
	if _, targetIsParam := interfaceType.(*types.TypeParam); targetIsParam {
		return false
	}

	iface, isIface := interfaceType.Underlying().(*types.Interface)

	if !isIface || iface.Empty() {
		return false
	}

	_, pointerCore := pointerCoreConstraint(tp)

	return !typeParamReachesInterface(tp, interfaceType) || pointerCore || v.currentShapeWitnessClauseDropped(tp)
}

// tupleElementNeedsInterfaceConversion reports whether one element of a multi-value call, stored into a declared
// interface slot of another type, needs a conversion C#'s element-wise tuple assignment cannot perform implicitly: a
// concrete, non-interface element always does, and a type-parameter element does when it converts dynamically. A
// type parameter's underlying type is its constraint interface, so it once read as an interface and was left bare:
// `(list, err) = listFn(ctx, opts)` over a witnessed T was CS0266 (client-go's util/consistencydetector).
//
// An INTERFACE element does when the single-value conversion would wrap it in a generated adapter: an interface
// declared in another package, which the slot's interface embeds, is not one of its C# bases, so
// `(s, err) = lib.Initial()` storing a lib.LongSealer into a local `sealer` was CS0266 where `s = l` converts
// (quic-go's packet packer). An interface the slot's interface already is in C# (an embed, or one with the same
// methods spelled through an alias) stays bare.
func (v *Visitor) tupleElementNeedsInterfaceConversion(declared, actual types.Type) bool {
	if tp, ok := actual.(*types.TypeParam); ok {
		return v.typeParamConvertsDynamically(tp, declared)
	}

	if _, actualIsIface := actual.Underlying().(*types.Interface); actualIsIface {
		return v.interfaceElementTakesAdapter(declared, actual)
	}

	return true
}

// interfaceElementTakesAdapter reports whether convertToInterfaceType would wrap a value of the INTERFACE type
// actual stored into a slot of the interface type declared: the slot's normalization and early returns, then its
// decision (interfaceSourceTakesAdapter). It records nothing, so a tuple element that stays bare leaves no
// [GoImplement] pair behind; the conversion the caller then emits records the pair.
func (v *Visitor) interfaceElementTakesAdapter(declared, actual types.Type) bool {
	// A type-parameter slot keeps the value as it is (convertToInterfaceType).
	if _, isParam := types.Unalias(declared).(*types.TypeParam); isParam {
		return false
	}

	interfaceType, targetType := interfaceAliasTarget(types.Unalias(declared)), types.Unalias(actual)

	if v.liftDerivesFieldInterface(interfaceType, targetType) {
		return false
	}

	interfaceType, targetType = v.anonymousInterfaceNamed(interfaceType), v.anonymousInterfaceNamed(targetType)
	targetTypeName := convertToCSTypeName(v.getFullyQualifiedTypeName(targetType, false))

	if targetTypeName == "" || targetTypeName == "nil" || targetTypeName == "any" {
		return false
	}

	if types.Identical(interfaceAliasTarget(interfaceType), interfaceAliasTarget(targetType)) {
		return false
	}

	interfaceTypeName := v.interfaceSlotTypeName(interfaceType)

	if constraintInterfaceTakesImplementer(interfaceType) {
		interfaceTypeName = fmt.Sprintf("%s<%s>", interfaceTypeName, targetTypeName)
	}

	adapted, convertsAtRunTime, _, _ := v.interfaceSourceTakesAdapter(interfaceType, targetType, interfaceTypeName, targetTypeName, false, true)

	return adapted || convertsAtRunTime
}

// interfaceSlotTypeName is the C# name convertToInterfaceTypeSlot gives the interface a value converts TO: a named
// interface's own name, or an anonymous one's lift (see the resolution order below). It reads the lift registries and
// changes nothing, so a caller that only asks whether a conversion would happen can compose the same name.
func (v *Visitor) interfaceSlotTypeName(interfaceType types.Type) string {
	// Track interface types that need to an implementation mapping
	// to properly handle duck typed Go interface implementations
	var interfaceTypeName string

	if iface, ok := interfaceType.(*types.Interface); ok && !iface.Empty() {
		// An ANONYMOUS non-empty interface (a bare *types.Interface, not through a Named)
		// resolves to its LIFTED name — the raw Go literal is not valid C# (its `}` breaks
		// the GoImplement assembly attribute and the adapter class name; internal/trace's
		// `readBatch(r interface{io.Reader; io.ByteReader})` cast cross-file from
		// generation.go, CS1730 cascade). Prefer this file's lift, then the shared package
		// registry, then the PRODUCTION conversion's published lifts, then a deferred marker
		// resolved after the file-visit barrier — the same resolution deferredDynamicTypeName
		// performs. The production step is what a `-tests` cast needs: cmp's internal test passes
		// *defaultReporter to Reporter's lifted parameter interface (Reporter_r), which production
		// lifted and the test compilation never re-lifts. Left a marker, the pair's record was
		// dropped and the adapter named on the production class, which never generates it
		// (CS0426 defaultReporterжReporter_r); resolved, the cast takes the named-interface path.
		//
		// An interface ANOTHER package declared (`dbg.Fail(&node{})` with `func Fail(n interface{
		// K() string })`) takes that package's published lift ahead of the shared registry: the
		// registry is keyed by Go text, so a same-text lift of this package's own (a different C#
		// interface) would answer for it (CS1503). Where the production seed already answers (a
		// `-tests` conversion), its answer stands.
		if name, ok := v.liftedTypeMap[interfaceType]; ok {
			interfaceTypeName = name
		} else if name := v.importedDynamicInterfaceName(iface); name != "" && lookupProductionDynamicTypeName(liftSignature(interfaceType)) == "" {
			interfaceTypeName = name
		} else if name := lookupDynamicTypeName(liftSignature(interfaceType)); name != "" {
			interfaceTypeName = name
		} else if name := lookupProductionDynamicTypeName(liftSignature(interfaceType)); name != "" {
			interfaceTypeName = name
		} else {
			interfaceTypeName = dynamicTypeMarker(liftSignature(interfaceType))
		}
	} else {
		interfaceTypeName = convertToCSTypeName(v.getFullyQualifiedTypeName(interfaceType, false))
	}

	return interfaceTypeName
}

// interfaceSourceTakesAdapter is the decision convertToInterfaceTypeSlot makes for a value whose own type
// (targetType) is an INTERFACE converted to another interface (interfaceType): whether the site wraps it in a
// generated `<src>ᴠ<iface>` adapter (recordable), and whether that adapter is the one open generic adapter over the
// source's definition (genericSourceOpen, recorded under genericSourceRecord). An interface the source already
// inherits in C# takes no adapter. A pair that a function's type parameters are part of and that no open adapter
// serves (`B` to `P[K, V]`, `P[K, V]` to `P[V, K]`, an interface declared in a generic function) has no class that an
// assembly attribute could name, so golib finds the value's own type and converts that (convertsAtRunTime). It records nothing, so interfaceElementTakesAdapter asks it ahead of the
// conversion; convertToInterfaceTypeSlot records the pair when it converts.
func (v *Visitor) interfaceSourceTakesAdapter(interfaceType, targetType types.Type, interfaceTypeName, targetTypeName string, pointerTarget, hasExpr bool) (recordableInterface, convertsAtRunTime bool, genericSourceRecord string, genericSourceOpen bool) {
	targetIsIface, targetIfaceEmpty := isInterface(targetType)

	// An interface-sourced pair whose SOURCE is an instantiation of a generic interface takes ONE generic adapter over
	// the source's definition when every instantiation satisfies the target the same way (genericSourceAdapterIsOpen):
	// the record names both definitions and the cast site instantiates the adapter. Such a pair is admitted below even
	// when it carries type parameters, because the record does not name them: a conversion inside a generic function
	// (`func conv[T any](b ifc.Getter[T]) Nower[T] { return b }`) had no adapter at all (CS0266).
	if targetIsIface && !targetIfaceEmpty && !pointerTarget {
		// In this function targetType is the converted VALUE's own type, the adapter's source interface, and
		// interfaceType is the interface it converts TO, so they pass in that order as (sourceType, targetType).
		genericSourceRecord, genericSourceOpen = genericSourceAdapterIsOpen(targetType, interfaceType, interfaceTypeName)
	}

	if targetIsIface && !targetIfaceEmpty && hasExpr &&
		interfaceTypeName != "" && interfaceTypeName != "nil" &&
		interfaceTypeName != targetTypeName && interfaceTypeName != "any" &&
		!strings.Contains(targetTypeName, "interface{") &&
		!types.Identical(interfaceType, targetType) {
		if iface, ok := interfaceType.Underlying().(*types.Interface); ok && !iface.Empty() && types.Satisfies(targetType, iface) {
			targetCoveredByInheritance := false
			qualifiedInterfaceTypeName := rootQualifyIfAmbiguous(interfaceTypeName)

			packageLock.Lock()

			if inheritedInterfaces, ok := interfaceInheritances[targetTypeName]; ok {
				targetCoveredByInheritance = inheritedInterfaces.Contains(interfaceTypeName) ||
					inheritedInterfaces.Contains(qualifiedInterfaceTypeName)
			}

			packageLock.Unlock()

			// An ANONYMOUS source interface inherits, in C#, every interface it embeds (its lift declares them as
			// bases, as a named interface's declaration does), so a value of goldmark's `interface{ renderer.Option;
			// Option }` IS a renderer.Option and takes no adapter. interfaceInheritances is keyed by named
			// interfaces only, so the embeds are read from the type (board ii).
			if !targetCoveredByInheritance && anonymousInterfaceEmbeds(targetType, interfaceType) {
				targetCoveredByInheritance = true
			}

			// A NAMED source interface is decided from its type the same way. Its C# declaration lists every
			// embed as a base (visitInterfaceType: all but `comparable` and empty method sets, which a non-empty
			// target never is), so `io.ReadWriteCloser` IS an `io.Reader` in C#. The table above learns a
			// FOREIGN interface's embeds only when an earlier site converted something TO it, and a LOCAL one's
			// only once its declaration was visited, so the answer depended on file names and source order:
			// net/rpc's `io.ReadWriteCloser -> io.Reader` took a redundant adapter and [GoImplement] record
			// that a reordered package did not.
			if !targetCoveredByInheritance && namedInterfaceEmbeds(targetType, interfaceType) {
				targetCoveredByInheritance = true
			}

			if !targetCoveredByInheritance {
				recordableInterface = genericSourceOpen || !v.interfaceOverTypeParams(interfaceType) && !v.interfaceOverTypeParams(targetType)

				// A value of a type parameter's own type is no interface value, though its constraint is an interface.
				_, isTypeParam := types.Unalias(targetType).(*types.TypeParam)
				convertsAtRunTime = !recordableInterface && !isTypeParam
			}
		}
	}

	return recordableInterface, convertsAtRunTime, genericSourceRecord, genericSourceOpen
}

// openInterfaceRecordName is the interface side of the record of a generic type of this package that implements a generic
// interface at arguments other than the type's own parameters: the interface over the type's DEFINITION, read from its
// methods (openProxyConstraint), with each parameter spelled by golib's placeholder for its position. An interface that takes
// the type's parameters themselves (`box[[]T]` as `Value[[]T]`) is recorded as `box[T]` is. It reports false for
// an interface parameter that no method names, and for one with a constraint the placeholder does not meet in C#.
func (v *Visitor) openInterfaceRecordName(targetType, interfaceType types.Type, interfaceTypeName string) (string, []int, bool) {
	if ptr, ok := types.Unalias(targetType).(*types.Pointer); ok {
		targetType = ptr.Elem()
	}

	target, targetOk := types.Unalias(targetType).(*types.Named)
	iface, ifaceOk := types.Unalias(interfaceType).(*types.Named)

	if !targetOk || !ifaceOk || !isInterfaceType(iface) || iface.TypeArgs().Len() == 0 || shapeWitnessArity(iface.Origin().Obj()) != 0 {
		return "", nil, false
	}

	if outer := v.localGenericOuterParams(iface); len(outer) > 0 {
		name, ok := v.openLocalInterfaceRecordName(target, iface, outer)

		return name, nil, ok
	}

	open, unforwardable := openProxyConstraint(target, iface)

	if unforwardable != "" {
		return "", nil, false
	}

	if record, positions, _, ok := genericInterfaceRecordName(overOwnTypeParams(target), open, interfaceTypeName, nil, nil); ok {
		return record, positions, true
	}

	if !placeholderMeetsConstraints(open, map[types.Type]bool{}) {
		return "", nil, false
	}

	placed := v.placeholderProxyConstraint(target, open)

	if placed == nil {
		return "", nil, false
	}

	name := convertToCSTypeName(v.getFullyQualifiedTypeName(placed, false))

	return strings.ReplaceAll(name, proxyTypeParameterStandIn, proxyTypeParameterPlaceholder), nil, true
}

// openLocalInterfaceRecordName is openInterfaceRecordName for a generic interface declared in a generic function, whose C#
// arguments are the function's parameters that it mentions (outer) and then its own: `&two[T]{…}` as `both[int]`, with
// `type both[E any] interface{ Both() (E, T) }`, is `GoImplement(typeof(two<>), typeof(f_both<GoTypeParameter0, nint>))`.
// The conversion already stands over the type's definition when the type's arguments are parameters of the function, each
// once; it reports false for any other target.
func (v *Visitor) openLocalInterfaceRecordName(target, iface *types.Named, outer []string) (string, bool) {
	// A local target lists parameters of the function ahead of its own as well, and a carrier has witnesses among them.
	if len(v.localGenericOuterParams(target)) > 0 || shapeWitnessArity(target.Origin().Obj()) != 0 {
		return "", false
	}

	mapping := make(map[*types.TypeParam]types.Type, target.TypeArgs().Len())
	standIns := make(map[string]string, target.TypeArgs().Len())

	for i := range target.TypeArgs().Len() {
		param, ok := types.Unalias(target.TypeArgs().At(i)).(*types.TypeParam)

		if !ok || mapping[param] != nil {
			return "", false
		}

		standIn := fmt.Sprintf("%s%d", proxyTypeParameterStandIn, i)
		standIns[param.Obj().Name()] = standIn
		mapping[param] = types.NewNamed(types.NewTypeName(param.Obj().Pos(), nil, standIn, nil), types.NewStruct(nil, nil), nil)
	}

	placed, ok := substituteTypeParams(iface, mapping).(*types.Named)

	if !ok || mentionsTypeParam(placed, map[types.Type]bool{}) || !placeholderMeetsConstraints(iface, map[types.Type]bool{}) {
		return "", false
	}

	arguments := make([]string, len(outer))

	for i, name := range outer {
		if arguments[i] = standIns[name]; arguments[i] == "" {
			return "", false
		}
	}

	name := v.getFullyQualifiedTypeName(placed, false)
	name = strings.Replace(name, "["+strings.Join(outer, ", "), "["+strings.Join(arguments, ", "), 1)

	return strings.ReplaceAll(convertToCSTypeName(name), proxyTypeParameterStandIn, proxyTypeParameterPlaceholder), true
}

// placeholderMeetsConstraints reports whether every generic type t names asks nothing of an argument that mentions a type
// parameter, but that it is comparable: golib's placeholders are empty structs, and a typeof argument is checked by C#.
func placeholderMeetsConstraints(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return true
	}

	seen[t] = true

	switch t := types.Unalias(t).(type) {
	case *types.Named:
		for i := range t.TypeArgs().Len() {
			arg := t.TypeArgs().At(i)

			if !mentionsTypeParam(arg, map[types.Type]bool{}) {
				continue
			}

			constraint, ok := t.Origin().TypeParams().At(i).Constraint().Underlying().(*types.Interface)

			if !ok || constraint.NumMethods() > 0 || constraintHasTerms(constraint) {
				return false
			}

			if !placeholderMeetsConstraints(arg, seen) {
				return false
			}
		}
	case *types.Pointer:
		return placeholderMeetsConstraints(t.Elem(), seen)
	case *types.Slice:
		return placeholderMeetsConstraints(t.Elem(), seen)
	case *types.Array:
		return placeholderMeetsConstraints(t.Elem(), seen)
	case *types.Chan:
		return placeholderMeetsConstraints(t.Elem(), seen)
	case *types.Map:
		return placeholderMeetsConstraints(t.Key(), seen) && placeholderMeetsConstraints(t.Elem(), seen)
	case *types.Signature:
		return placeholderMeetsConstraints(t.Params(), seen) && placeholderMeetsConstraints(t.Results(), seen)
	case *types.Tuple:
		for i := range t.Len() {
			if !placeholderMeetsConstraints(t.At(i).Type(), seen) {
				return false
			}
		}
	}

	return true
}

// constraintHasTerms reports whether a constraint limits its type set to listed types, `~int | ~string` or `[]byte`.
func constraintHasTerms(constraint *types.Interface) bool {
	for i := range constraint.NumEmbeddeds() {
		embedded, isInterface := constraint.EmbeddedType(i).Underlying().(*types.Interface)

		if !isInterface || constraintHasTerms(embedded) {
			return true
		}
	}

	return false
}

// interfaceOverTypeParams reports whether an interface's C# name takes a type parameter of the function being converted:
// it mentions one, or it is declared in a generic function, whose lift takes the function's own (localTypeArgs).
func (v *Visitor) interfaceOverTypeParams(t types.Type) bool {
	return mentionsTypeParam(t, map[types.Type]bool{}) || len(v.localTypeArgs(t)) > 0 || len(v.localGenericOuterParams(t)) > 0
}

// recordGenericInterfaceImplementation records a generic type's definition as implementing a generic interface's
// definition, with the positions of the type's parameters the interface takes (nil when in order). One record serves
// every instantiation, so a pair the package converts with two different choices of parameters (`pair[A, B]` as
// `Named[A]` in one place and as `Named[B]` in another) can carry neither: it records nothing, and both sites keep the
// behavior they had before the record existed. Called under packageLock.
func recordGenericInterfaceImplementation(ifaceRecord, recordName string, positions, targetPositions []int) {
	key := closedCarrierPairKey(ifaceRecord, recordName)
	choice := fmt.Sprint(positions, targetPositions)

	if previous, seen := genericInterfaceRecordChoices[key]; seen && previous != choice {
		genericInterfaceRecordConflicts.Add(key)
	}

	genericInterfaceRecordChoices[key] = choice

	if genericInterfaceRecordConflicts.Contains(key) {
		if implementations, exists := interfaceImplementations[ifaceRecord]; exists {
			implementations.Remove(recordName)
		}

		delete(genericInterfaceRecordArguments, key)
		delete(genericInterfaceRecordTargetArguments, key)
		return
	}

	if implementations, exists := interfaceImplementations[ifaceRecord]; exists {
		implementations.Add(recordName)
	} else {
		interfaceImplementations[ifaceRecord] = hashset.NewHashSet([]string{recordName})
	}

	if positions != nil {
		genericInterfaceRecordArguments[key] = positions
	}

	if targetPositions != nil {
		genericInterfaceRecordTargetArguments[key] = targetPositions
	}
}
