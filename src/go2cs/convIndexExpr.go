// convIndexExpr.go - Gbtc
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
	"go/types"
	"strconv"
	"strings"
)

func (v *Visitor) convIndexExpr(indexExpr *ast.IndexExpr, context IndexExprContext) string {
	if name, ok := v.genericAliasUse(indexExpr); ok {
		return name
	}
	v.markBoundedArrayView(indexExpr.X)

	// A generic func instantiation used as a value lifts its written type arguments' anonymous structs.
	v.liftUncalledInstantiationAnonStructs(indexExpr.X, []ast.Expr{indexExpr.Index})

	// ccgo's __ccgo_fp, an interface's data word read as a func's number (funcWordOperations.go).
	if emission, ok := v.funcWordEmission(indexExpr); ok {
		return emission
	}

	// An element of a C struct the converter marks goes through the element's box (cgoStructIndexSites.go): over C
	// memory there is no ref to hand out.
	if emission, ok := v.cgoStructIndexEmission(indexExpr); ok {
		return emission
	}

	// An index of `(*A)(p)`, p an unsafe.Pointer, is the location the pointer names: the element door, which
	// receives the pointer itself (arrayPointerElementDoor.go).
	if door, ok := v.arrayPointerElementRefDoor(indexExpr); ok {
		return door
	}

	var contexts []ExprContext
	var ptrDeref string

	// The call-site zero factory a map READ of a shape-carrying element type must supply, or "" —
	// see mapReadShapedZero. Function-scoped because both the comma-ok arm (which returns early)
	// and the single-value arm (which falls through to the shared tail) render it.
	shapedZero := ""

	if typeAndVal, ok := v.info.Types[indexExpr.X]; ok {
		// Check if the type is a map and its key is an empty interface. A CONSTRAINED TYPE
		// PARAMETER with a map core (`M ~map[K]V` — the maps package) indexes through the same
		// IMap<K, V> surface (its comma-ok two-value indexer is on the interface), so it takes
		// this branch too; the concrete *types.Map check alone missed it, emitting a single-arg
		// index whose V result failed the (v, ok) deconstruction (CS8130/CS8129). Underlying:
		// a NAMED map type (dwarf's `type abbrevTable map[uint32]abbrev`) indexes through the
		// same generated map-wrapper surface — the bare assertion missed it, emitting a
		// single-value index under a (v, ok) deconstruction (CS8129 on the struct element).
		mapType, isMap := typeAndVal.Type.Underlying().(*types.Map)

		if !isMap {
			if tp, isTypeParam := types.Unalias(typeAndVal.Type).(*types.TypeParam); isTypeParam {
				if core := typeParamMapCore(tp); core != nil {
					mapType, isMap = core, true
				}
			}
		}

		if isMap {
			mapKeyInterfaceType := types.Type(nil)

			if keyIsInterface, keyIsEmptyInterface := isInterface(mapType.Key()); keyIsInterface && !keyIsEmptyInterface {
				mapKeyInterfaceType = mapType.Key()
			}

			// A POINTER-keyed map (`map[*typeInfo]bool`, encoding/gob buildEncEngine) indexed by
			// a deref-aliased pointer parameter needs the parameter's BOX as the key — the
			// alias `ref var info = ref Ꮡinfo.Value` is the wrapper VALUE, so `building[info]`
			// passed a typeInfo where ж<typeInfo> was expected (CS1503). The isPointer ident
			// context renders the box (`building[Ꮡinfo]`), mirroring the pointer-field struct
			// initializer in convKeyValueExpr.
			// An ERASED type-parameter key (`map[P]int`, `[P *T]` erased) is the pointer type itself.
			_, mapKeyIsPointer := v.paramPointerType(mapType.Key())

			// The box (`Ꮡ`) key rendering applies ONLY where the box exists under the raw name:
			// a deref-aliased pointer PARAMETER (its value alias `ref var info = ref Ꮡinfo.Value`
			// is the wrapper VALUE, so `m[info]` needs `m[Ꮡinfo]` to supply the `ж<T>` key), or
			// the RECEIVER of a direct-ж method (`this ж<persistConn> Ꮡpc` plus the same alias —
			// net/http transport.go closeConnIfStillIdle's `t.idleLRU.m[pc]` comma-ok read passed
			// the VALUE where ж<persistConn> was expected, CS1503 + the (v, ok) deconstruction
			// cascade). A LOCAL already holding a pointer (`var tΔ1 = scan.typ`, reflect's
			// FieldByNameFunc — tΔ1 is `ж<structType>`) IS the key and must NOT get `Ꮡ`: `ᏑtΔ1`
			// has no box accessor (CS0103 ×4). A ref-receiver method's receiver has no box at all
			// and stays excluded — the receiver-as-map-key body scan promotes such a method to
			// direct-ж (see bodyUsesReceiverAsPointerValue), so the box is always in scope here.
			if mapKeyIsPointer {
				ident, isBare := indexExpr.Index.(*ast.Ident)

				if !isBare || (!v.identIsParameter(ident) && !v.exprIsCurrentDirectBoxReceiver(ident)) {
					mapKeyIsPointer = false
				}
			}

			// An INTERFACE-typed key with a POINTER operand must render the operand in its BOX
			// form — the Pointer=true interface adapter wraps the box, and a deref-aliased pointer
			// parameter otherwise renders as the pointed-to VALUE alias, which the adapter ctor
			// cannot take (`info.Implicits[new ast_ImportSpecжNode(imp)]` needed `Ꮡimp` — go/types
			// api.go PkgNameOf, CS1503). The isPointer ident context mirrors convExprList's
			// interface-argument handling: a parameter renders its box (`Ꮡimp`), while a local/
			// field already holding the pointer renders unchanged (it IS the box).
			mapKeyOperandIsPointer := false

			if mapKeyInterfaceType != nil {
				if _, isPtr := types.Unalias(v.getType(indexExpr.Index, false)).(*types.Pointer); isPtr {
					mapKeyOperandIsPointer = true
				}
			}

			// A READ whose element type's Go zero value carries SHAPE the C# type cannot supplies
			// that zero from the call site — see mapReadShapedZero.
			if !context.isAssignmentTarget {
				shapedZero = v.mapReadShapedZero(mapType, indexExpr)
			}

			// Comma-ok map access (`v, ok := m[k]`): use golib's two-value indexer
			// `m[key, ꟷ]`, which returns `(value, present)`.
			if context.isTupleResult {
				// Go's m[string(b)] read special case — see mapReadTmpStringKey. The interface/
				// pointer/untyped-const key machinery below is all for non-string key types, so a
				// matched key skips it whole.
				if keyExpr, matched := v.mapReadTmpStringKey(mapType, indexExpr.Index); matched {
					if shapedZero != "" {
						return v.commaOkValueCopy(mapType.Elem(), context, fmt.Sprintf("%s[%s, %s, %s]", v.convExpr(indexExpr.X, nil), keyExpr, shapedZero, OverloadDiscriminator))
					}

					return v.commaOkValueCopy(mapType.Elem(), context, fmt.Sprintf("%s[%s, %s]", v.convExpr(indexExpr.X, nil), keyExpr, OverloadDiscriminator))
				}

				keyContexts := []ExprContext{}

				if types.Identical(mapType.Key(), types.NewInterfaceType(nil, nil)) {
					keyContexts = append(keyContexts, anyBoxedStringLitContext())
				} else if mapKeyIsPointer || mapKeyOperandIsPointer {
					identContext := DefaultIdentContext()
					identContext.isPointer = true
					keyContexts = append(keyContexts, identContext)
				}

				// A POINTER key looked up in an `any`-keyed map crosses the interface boundary
				// like any other pointer: as its BOX, carrying its Go type (the arm above sets
				// isPointer only for a pointer-KEYED map). See typedNilInterfaceBoxing.go.
				keyContexts = v.emptyInterfacePointerContexts(mapType.Key(), indexExpr.Index, keyContexts)

				keyExpr := v.convExpr(indexExpr.Index, keyContexts)

				if mapKeyInterfaceType != nil {
					keyExpr = v.convertToInterfaceType(mapKeyInterfaceType, v.getType(indexExpr.Index, false), keyExpr)
				}

				keyExpr = v.boxUntypedConstAsDefaultType(mapType.Key(), indexExpr.Index, keyExpr)
				keyExpr = v.boxPointerIntoEmptyInterface(mapType.Key(), indexExpr.Index, keyExpr)

				if shapedZero != "" {
					return v.commaOkValueCopy(mapType.Elem(), context, fmt.Sprintf("%s[%s, %s, %s]", v.convExpr(indexExpr.X, nil), keyExpr, shapedZero, OverloadDiscriminator))
				}

				return v.commaOkValueCopy(mapType.Elem(), context, fmt.Sprintf("%s[%s, %s]", v.convExpr(indexExpr.X, nil), keyExpr, OverloadDiscriminator))
			}

			// Check if the key type is an empty interface
			if types.Identical(mapType.Key(), types.NewInterfaceType(nil, nil)) {
				// A string-literal KEY boxes through @string (anyBoxedStringLitContext), matching the
				// composite-literal store: golib's map compares boxed keys with the default comparer,
				// so a bare C# string lookup would MISS a key the literal path stored as @string.
				contexts = []ExprContext{anyBoxedStringLitContext()}
			} else if mapKeyIsPointer || mapKeyOperandIsPointer {
				identContext := DefaultIdentContext()
				identContext.isPointer = true
				contexts = []ExprContext{identContext}
			}

			// A POINTER key looked up in an `any`-keyed map crosses as its BOX (see the tuple
			// arm above and typedNilInterfaceBoxing.go).
			contexts = v.emptyInterfacePointerContexts(mapType.Key(), indexExpr.Index, contexts)
		} else if ptr, isPtr := types.Unalias(typeAndVal.Type).Underlying().(*types.Pointer); isPtr && !typeAndVal.IsType() {
			// (The base of `ref[int]`, with `type ref[T any] *T`, is a type, and has no value to reach through.)
			// A NAMED pointer type (`type Features *flagSet`) indexes through its wrapper's Value the same way:
			// Go indexes a named pointer to an array as it does the unnamed one.
			// The deref-aliased-parameter exception applies only when the base ITSELF is the
			// parameter ident (`p[i]` renders through the value alias). A pointer FIELD reached
			// through a selector — `mp.cgoCallers[0]`, where cgoCallers is `*cgoCallers` (runtime
			// proc.go) — is a real ж box and needs the `.Value` deref: the old root-ident test
			// mistook the selector's parameter ROOT for the indexed pointer and skipped it
			// (CS0021 on every named-array-wrapper box index).
			if _, isRead := sliceArrayReadOf(indexExpr.X); isRead {
				// The base renders as the array, not a pointer to it (sliceArrayRead.go).
			} else if ident, isBare := indexExpr.X.(*ast.Ident); !isBare || !v.isDerefdPointerParamIdent(ident) {
				// A named pointer type itself named Value declares the member as NamedWrapperValue (pointerWrapperMember).
				ptrDeref = "." + v.pointerWrapperMember(typeAndVal.Type, "Value")

				// A deref-aliased pointer RECEIVER (`this ref T v`) is the named array's WRAPPER, not a box,
				// so this `.Value` is the wrapper's underlying-value property, which a type named Value
				// spells NamedWrapperValue (wrapperValueMember; `v.Value‿[i] = x`).
				if v.exprIsDerefAliasedPointer(indexExpr.X) {
					ptrDeref = "." + v.wrapperValueMember(ptr.Elem())
				}
			}
		} else if _, isCore := v.unerasedCorePointerType(typeAndVal.Type); isCore {
			// A type parameter with a core pointer type to an array (`[P ~*[3]int]`) indexes through the interface's
			// Value, which names the array rather than a copy, so `p[1] = 9` writes through p, as a range over p
			// reads it (visitRangeStmt). The bare `p[1]` indexed P itself (CS0021).
			ptrDeref = ".Value"
		} else if _, erased := v.paramPointerType(typeAndVal.Type); erased {
			// An ERASED type parameter (`[P *[3]int]`) is its pointer's box, ж<[N]E>, so it indexes through the box's
			// Value as the plain pointer arm above does. Only the parameter's own name is the deref alias that indexes
			// directly; reached any other way, `ps[0][1]`, `(*pp)[1]`, `getE(p)[1]`, a local `q := p`, it indexed the
			// box itself (CS0021).
			if ident, isBare := ast.Unparen(indexExpr.X).(*ast.Ident); !isBare || !v.isDerefdPointerParamIdent(ident) {
				ptrDeref = ".Value"
			}
		}
	}

	if v.isGenericTypeArgument(indexExpr) {
		// A type argument taking a constraint proxy renders through the resolved type (see proxiedTypeInstantiation).
		if render, ok := v.proxiedTypeInstantiation(indexExpr); ok {
			return render
		}

		// A generic function instantiated as a VALUE with a type argument taking the non-self constraint proxy is a
		// lambda making the proxied call (nonSelfConstraintProxyFuncValue.go).
		if wrapper, ok := v.constrainedFuncValueInstantiation(indexExpr, indexExpr.X); ok {
			return wrapper
		}

		context := DefaultIdentContext()
		context.isType = true

		if len(contexts) > 0 {
			contexts = append(contexts, contexts...)
		} else {
			contexts = []ExprContext{context}
		}

		// The base (X) renders WITHOUT its own generic type arguments: this branch appends the
		// explicit `<Index>` here, so letting convSelectorExpr also append the inferred instance
		// args (the generic-function-value path) produced `pkg.Func<T><T>` (CS1525/CS0119/CS8124).
		xContext := DefaultLambdaContext()
		xContext.suppressGenericTypeArgs = true

		// The BARE-IDENT form of the same suppression: a same-package generic function referenced
		// as a value appends its resolved instantiation in convIdent, and this branch appends the
		// written `<Index>` — two copies would emit `Equal<Slice, E><Slice>`.
		xIdentContext := DefaultIdentContext()
		xIdentContext.suppressGenericTypeArgs = true
		xContexts := []ExprContext{xContext, xIdentContext}

		// A single written type argument pinning an ERASED (pointer-core) position — the partial
		// instantiation `clone[*thing](…)` — drops entirely: the position no longer exists in the
		// emitted C# generic parameter list, and the remaining parameters infer from the value
		// arguments (see explicitTypeArgsAfterErasure).
		written := []ast.Expr{indexExpr.Index}

		if kept, erased := v.explicitTypeArgsAfterErasure(indexExpr.X, written); erased {
			if len(kept) == 0 {
				return fmt.Sprintf("%s%s", v.convExpr(indexExpr.X, xContexts), ptrDeref)
			}

			written = kept
		}

		// An explicit instantiation of a shape-witness FUNCTION names its witnesses after the written arguments
		// (shapeWitness.go), so it renders the resolved list.
		if witnessed := v.shapeWitnessExplicitTypeArgs(indexExpr.X); witnessed != nil {
			return fmt.Sprintf("%s%s<%s>", v.convExpr(indexExpr.X, xContexts), ptrDeref, strings.Join(witnessed, ", "))
		}

		// A PARTIAL Go instantiation of a generic FUNCTION completes from the resolved instance —
		// C# has no partial instantiation (CS0305). See completedInstantiationTypeArgs; a complete
		// written list returns nil and the written argument renders verbatim.
		if completed := v.completedInstantiationTypeArgs(indexExpr.X, written); completed != nil {
			return fmt.Sprintf("%s%s<%s>", v.convExpr(indexExpr.X, xContexts), ptrDeref, strings.Join(completed, ", "))
		}

		// `reflect.TypeFor[[]<-chan int]` as a value names the type as a call of it does (renderedTypeArgs).
		if funIdent := getCallFunIdent(indexExpr.X); funIdent != nil && isReflectTypeForSelector(v.info, funIdent) {
			if inst, ok := v.info.Instances[funIdent]; ok && inst.TypeArgs != nil {
				if rendered := v.renderedTypeArgs(funIdent, inst.TypeArgs); len(rendered) == 1 && rendered[0] != v.getCSharpTypeName(inst.TypeArgs.At(0)) {
					return fmt.Sprintf("%s%s<%s>", v.convExpr(indexExpr.X, xContexts), ptrDeref, rendered[0])
				}
			}
		}

		return fmt.Sprintf("%s%s<%s>", v.convExpr(indexExpr.X, xContexts), ptrDeref, v.convExpr(indexExpr.Index, contexts))
	}

	index := v.convExpr(indexExpr.Index, contexts)

	if typeAndVal, ok := v.info.Types[indexExpr.X]; ok {
		if mapType, isMap := typeAndVal.Type.Underlying().(*types.Map); isMap {
			// Go's m[string(b)] READ special case — see mapReadTmpStringKey. Assignment targets are
			// excluded: a map STORE retains its key, so the store side keeps the copying conversion
			// (exactly the boundary Go's own optimization draws).
			if !context.isAssignmentTarget {
				if keyExpr, matched := v.mapReadTmpStringKey(mapType, indexExpr.Index); matched {
					index = keyExpr
				}
			}

			if keyIsInterface, keyIsEmptyInterface := isInterface(mapType.Key()); keyIsInterface && !keyIsEmptyInterface {
				index = v.convertToInterfaceType(mapType.Key(), v.getType(indexExpr.Index, false), index)
			}

			// An untyped-constant KEY looked up in an `any`-keyed map boxes at Go's DEFAULT TYPE, so it
			// matches a key stored by the composite-literal path (which applies the same cast) or by any
			// real `int` value — golib's map compares boxed keys with the default Dictionary comparer,
			// which does not normalize nint(6) against Int32(6).
			index = v.boxUntypedConstAsDefaultType(mapType.Key(), indexExpr.Index, index)
			index = v.boxPointerIntoEmptyInterface(mapType.Key(), indexExpr.Index, index)
		}
	}

	// A STRING base: an `@string` VARIABLE's indexers (int, nint, ulong) each bounds-check before
	// any narrowing, so its index keeps its full value (see fullValueIndexOperand); an
	// int/small-integer index is emitted unchanged (no churn). A string LITERAL renders as a
	// ReadOnlySpan<byte> (`"…"u8`), whose int-only indexer throws a CLR IndexOutOfRangeException
	// that recover() cannot see, so a NON-CONSTANT index reads through golib's LiteralByteAt, which
	// checks the full value and panics as Go does. A CONSTANT index is in range by Go's own compile-time
	// check and keeps the span indexer (no churn). A SLICED literal (`"abc"[i:][k]`) is a span as well, and
	// not a constant, so Go checks every index into it at run time.
	literalByteAt := false

	if baseType := v.getType(indexExpr.X, false); baseType != nil {
		if basic, ok := baseType.Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
			if exprRendersAsStringSpan(indexExpr.X) {
				if tv, ok := v.info.Types[indexExpr.Index]; ok && tv.Value != nil && !exprIsSlicedStringLiteral(indexExpr.X) {
					index = v.convExpr(indexExpr.Index, nil)
				} else {
					index = v.fullValueIndexOperand(indexExpr.Index)
					literalByteAt = true
				}
			} else {
				index = v.fullValueIndexOperand(indexExpr.Index)
			}
		}

		// A SLICE/ARRAY base indexed by a signed `int64` (`r.s[r.i]`, bytes Reader's int64
		// cursor) takes an explicit (nint) cast: there is no `this[long]` overload and long→nint
		// does not convert implicitly (CS1503). An UNSIGNED index — uint/uint32/uint64/uintptr —
		// is emitted BARE and binds golib's `this[ulong]`, which bounds-checks the full value
		// before any narrowing, as Go does (goPanicIndexU): a `(nint)` cast read an index at or
		// above 2^63 as negative and reported `[-N]` where Go reports the unsigned value with the
		// length. Kinds that widen implicitly (int32, int16, byte, …) are unchanged, and a NAMED
		// index type is left alone — its own conversion surface binds the indexer (a `(nint)` cast
		// of a named-over-uintptr would chain two user conversions, CS0030 —
		// SparseArrayNamedIntKey's errno keys).
		//
		// A base whose type is a TYPE PARAMETER over slices, arrays or strings (`S ~[]E`) takes the same
		// casts: golib's IArray<T> and IByteSeq<T>, which its constraint names, have the same two
		// indexers (TypeParamWideIndex).
		if isIndexedStorage(baseType) {
			idxType := types.Unalias(v.getType(indexExpr.Index, false))

			if basic, isBasic := idxType.(*types.Basic); isBasic {
				if basic.Kind() == types.Int64 {
					index = fmt.Sprintf("(nint)(%s)", index)
				}
			} else if named, isNamed := idxType.(*types.Named); isNamed {
				// A NAMED type over signed `int64` — internal/trace's `type ProcID int64` indexing
				// `spans[procID]` (CS1503) — has no bare path to the indexer: there is no `this[long]`
				// overload, `int64→nint` does not narrow implicitly, and `int64→ulong` (which would
				// bind `this[ulong]`) is a signed→unsigned conversion. `(nint)(x)` composes as one
				// user conversion (named→long) plus one built-in (long→nint). Every OTHER kind is
				// deliberately EXCLUDED — no churn, and casting some would even break: an UNSIGNED
				// named type binds the golib `this[ulong]` overload bare (`type kindT uint`/uint32/
				// uint64), and a nuint-backed wrapper (uint/uintptr) is CS0030 under a `(nint)` cast;
				// an int/int32/nint underlying narrows implicitly (`type rank int` stays bare).
				if ub, ok := named.Underlying().(*types.Basic); ok && ub.Kind() == types.Int64 {
					index = fmt.Sprintf("(nint)(%s)", index)
				}
			} else if tp, isTP := idxType.(*types.TypeParam); isTP && typeParamIsInteger(tp) {
				// A numeric TYPE PARAMETER index — internal/trace's `dataTable[EI ~uint64]`
				// indexing `d.dense[id]` — has no C# cast to nint (a constrained type parameter is
				// not directly convertible). Route through golib's ConvertToUInt64<T> bridge (the
				// integer-type-param conversion family, cf. rand.N's E(x)), then narrow to nint.
				index = fmt.Sprintf("(nint)(builtin.ConvertToUInt64<%s>(%s))", v.getCSharpTypeName(tp), index)
			}
		}
	}

	// The BASE of an index-expression assignment TARGET converts in assignment context so a
	// pointer auto-deref takes the writable `.Value` path — `req.Value.Header[k] = vv`, not the
	// rvalue read form `(~req).Header[k] = vv` (see IndexExprContext.isAssignmentTarget).
	var xContexts []ExprContext

	if context.isAssignmentTarget {
		assignContext := DefaultLambdaContext()
		assignContext.isAssignment = true
		xContexts = []ExprContext{assignContext}
	}

	// An element of an array field reached through a local reinterpreted from unsafe.Pointer reads in
	// place through the field's view, in native memory too (see fieldAccess.go).
	if selectorExpr, ok := ast.Unparen(indexExpr.X).(*ast.SelectorExpr); ok {
		if box, ok := v.fieldAccessArrayField(selectorExpr); ok {
			return fmt.Sprintf("%s.ElementRef(%s)", box, index)
		}
	}

	// An EXPLICIT dereference of a pointer conversion, `(*(*[N]T)(p))[i]`, indexes the same array as
	// the implicit `(*[N]T)(p)[i]`, so it renders the same way: the wrapped cast and its `.Value`.
	// Through the star the base was `~cast`, a COPY of the array, and a store into it was CS0131 (the
	// root of sqlite-cs S17).
	var baseExpr string

	derefd := v.derefdPointerConversion(indexExpr.X)

	// The field view indexed where it is written, `(*[N]T)(unsafe.Pointer(&p.f))[i]` or its explicit
	// dereference, reads through ElementRef as a local bound by it does: the view has no array<T> for Value
	// to return (see nativeFieldArrayView.go). The helper is a call, so it takes no wrapping parentheses.
	if view := indexExpr.X; ptrDeref == ".Value" || derefd != nil && ptrDeref == "" {
		if derefd != nil {
			view = derefd
		}

		if v.isNativeFieldArrayViewConversion(view) {
			return fmt.Sprintf("%s.ElementRef(%s)", v.convExpr(view, xContexts), index)
		}
	}

	// `(*p)[i]`, p a local bound by the field view or a pointer to an array wider than any here, is the same element, in place.
	if star, ok := ast.Unparen(indexExpr.X).(*ast.StarExpr); ok && ptrDeref == "" && (v.isNativeFieldArrayViewLocal(star.X) || v.isKeptArrayDoorLocal(star.X) || v.pointsToWideArray(star.X)) {
		return fmt.Sprintf("%s.ElementRef(%s)", v.convExpr(star.X, xContexts), index)
	}

	// `p[i]` and `(*p)[i]`, p a parameter a view may reach, read the element through the parameter's box: every box
	// kind answers ElementRef, a view in place and an ordinary box through Value (arrayViewParams.go).
	if base := ast.Unparen(indexExpr.X); v.isArrayViewParam(base) {
		return fmt.Sprintf("%s.ElementRef(%s)", v.arrayViewParamBox(base), index)
	} else if star, ok := base.(*ast.StarExpr); ok && v.isArrayViewParam(star.X) {
		return fmt.Sprintf("%s.ElementRef(%s)", v.arrayViewParamBox(star.X), index)
	}

	if derefd != nil && ptrDeref == "" {
		baseExpr, ptrDeref = "("+v.convExpr(derefd, xContexts)+")", ".Value"
	} else if door, ok := v.twinMapElemDoorFor(indexExpr, context, xContexts); ok {
		// A WRITE to an element of a twin map field binds to the field's ref door (twinMapElemStore.go).
		baseExpr = door
	} else {
		baseExpr = v.convExpr(indexExpr.X, xContexts)
	}

	if context.takeContainer != nil {
		baseExpr = context.takeContainer(baseExpr)
	}

	// A type-CONVERSION base renders as a C# cast, and postfix binds tighter than a cast — both
	// the pointer auto-deref `.Value` and the index itself would re-bind onto the cast's INNER
	// operand: Go malloc.go's `(*[2]uint64)(x)[0] = 0` emitted
	// `(ж<array<uint64>>)(uintptr)(x).Value[0]` — the `.Value` read the inner @unsafe.Pointer's
	// uintptr, then indexed a nuint (CS0021). Wrap the cast before appending. Fifth instance of
	// the cast-precedence family.
	if call, ok := indexExpr.X.(*ast.CallExpr); ok && v.callExprIsTypeConversion(call) && packageSliceArrayReads[call] == sliceArrayNotRead {
		baseExpr = "(" + baseExpr + ")"
	}

	if context.isAssignmentTarget && ptrDeref == "" && v.isMapElementMap(indexExpr.X) {
		return fmt.Sprintf("builtin.MapRef(%s)[%s]", baseExpr, index)
	}

	if literalByteAt {
		return fmt.Sprintf("builtin.LiteralByteAt(%s, %s)", baseExpr, index)
	}

	// A map READ whose element carries shape takes golib's zero-factory indexer overload.
	if shapedZero != "" {
		return fmt.Sprintf("%s%s[%s, %s]", baseExpr, ptrDeref, index, shapedZero)
	}

	// A local bound by the native field-view door reads through ElementRef: a native array pointer has
	// no array<T> for Value to return (see nativeFieldArrayView.go).
	if ptrDeref == ".Value" && v.isNativeFieldArrayViewLocal(indexExpr.X) {
		return fmt.Sprintf("%s.ElementRef(%s)", baseExpr, index)
	}

	// So does a local bound by door C's unnamed form, `f := (*[N]E)(p)` (keptArrayDoor.go).
	if ptrDeref == ".Value" && v.isKeptArrayDoorLocal(indexExpr.X) {
		return fmt.Sprintf("%s.ElementRef(%s)", baseExpr, index)
	}

	// And so does a pointer to an array wider than any here, `data *[1 << 40]byte` over a mapped file: whatever it was
	// bound to, what it points to is native memory.
	if ptrDeref == ".Value" && v.pointsToWideArray(indexExpr.X) {
		return fmt.Sprintf("%s.ElementRef(%s)", baseExpr, index)
	}

	return fmt.Sprintf("%s%s[%s]", baseExpr, ptrDeref, index)
}

// pointsToWideArray reports whether expr is a pointer to an array of more elements than a .NET array can have. Go
// programs give a mapped file such a type, with a length no file has. No Go value of it exists, so the pointer has no
// array<T> for Value to return.
func (v *Visitor) pointsToWideArray(expr ast.Expr) bool {
	exprType := v.info.TypeOf(expr)

	if exprType == nil {
		return false
	}

	ptrType, isPointer := exprType.Underlying().(*types.Pointer)

	if !isPointer {
		return false
	}

	arrayType, isArray := ptrType.Elem().Underlying().(*types.Array)

	return isArray && arrayType.Len() > maxManagedSliceLength
}

// isMapElementMap reports whether expr is a map that is itself another map's element, `m[a]` in `m[a][b]++`. A map is
// a C# struct, and C# does not write through a struct an indexer returned (CS1612), so the write takes golib's MapRef.
// It does write through a struct a call or a type assertion returned, because the map's setter is readonly, and a slice
// or array element, a field and a dereferenced pointer are variables. The plain store `m[a][b] = v` never asks: it is
// `m[a].Set(b, v)` (visitAssignStmt). The outer map may be a type parameter with a map core. An inner map that is one
// keeps the bare index, which C# accepts on a value of a type parameter.
func (v *Visitor) isMapElementMap(expr ast.Expr) bool {
	index, isIndex := ast.Unparen(expr).(*ast.IndexExpr)

	if !isIndex {
		return false
	}

	innerType := v.info.TypeOf(index)

	if innerType == nil {
		return false
	}

	_, isMap := innerType.Underlying().(*types.Map)

	return isMap && mapCoreOf(v.info.TypeOf(index.X)) != nil
}

// mapCoreOf returns the map type t is, or is defined over, or has as its core type when it is a type parameter; nil when
// t is no map.
func mapCoreOf(t types.Type) *types.Map {
	if t == nil {
		return nil
	}

	if typeParam, isTypeParam := types.Unalias(t).(*types.TypeParam); isTypeParam {
		return typeParamMapCore(typeParam)
	}

	mapType, _ := t.Underlying().(*types.Map)

	return mapType
}

// mapStoreKey renders key as the key of a store into a map of type mapType that is not written between brackets, a nested
// map's `m[k1].Set(key, …)`, with every conversion that convIndexExpr gives the key of `m[key] = v`: a pointer's box, an
// interface's adapter, and an untyped constant's default type under an `any` key.
func (v *Visitor) mapStoreKey(mapType *types.Map, key ast.Expr) string {
	contexts := v.appendRhsPtrContext(nil, key)

	if types.Identical(mapType.Key(), types.NewInterfaceType(nil, nil)) {
		contexts = []ExprContext{anyBoxedStringLitContext()}
	}

	rendered := v.convExpr(key, v.emptyInterfacePointerContexts(mapType.Key(), key, contexts))

	if keyIsInterface, keyIsEmptyInterface := isInterface(mapType.Key()); keyIsInterface && !keyIsEmptyInterface {
		rendered = v.convertToInterfaceType(mapType.Key(), v.getType(key, false), rendered)
	}

	rendered = v.boxUntypedConstAsDefaultType(mapType.Key(), key, rendered)

	return v.boxPointerIntoEmptyInterface(mapType.Key(), key, rendered)
}

// mapReadShapedZero renders the CALL-SITE zero factory a map READ must supply when the map's
// ELEMENT type's Go zero value carries run-time SHAPE its C# type does not — a fixed-size array,
// whose Go length lives only in the constructed `array<T>` instance. Returns "" for every other
// element shape, so the ordinary `m[key]` emission is unchanged.
//
// Go's read of an absent key (a nil map included) yields the element type's zero value, which for
// `[N]T` is N zeroed elements. `map<TKey, TValue>`'s plain indexer hands back `default(TValue)`,
// and `default(array<T>)` has LENGTH ZERO — so the first index into a missed entry panicked
// `index out of range [0] with length 0` where Go reads a zero. The measured witness is `html`'s
// `unescapeEntity`: `entity2` is `map[string][2]rune` and its miss is the normal path.
//
// The shape has to come from HERE. It is a property of the Go map TYPE, and neither the emitted
// `map<TKey, TValue>` nor a nil one carries it; reading it off an existing entry would answer only
// for a populated map. This is the same zero-value ladder every declaration site uses
// (zeroValueInitializer / arrayZeroValueArgs) — a map read is simply a zero-value site the ladder
// had never reached.
//
// The caller passes the RESOLVED map type, so all three map emissions are covered by one rule —
// the plain `map<K, V>`, a NAMED map type's generated wrapper (which forwards the overload; see
// go2cs-gen's IMapTypeTemplate) and a map-cored type parameter (which reaches it as the
// `IMap<K, V>` default member). Two exclusions keep the emission unchanged where it is already
// correct:
//
//   - a NAMED array element — its generated wrapper allocates its backing lazily from its own
//     known size, so `default` is already its Go zero (the same exclusion arrayElemFactory
//     documents); and
//   - an assignment TARGET (the caller gates on isAssignmentTarget): a STORE carries a value and
//     needs no zero.
func (v *Visitor) mapReadShapedZero(mapType *types.Map, indexExpr *ast.IndexExpr) string {
	if mapType == nil {
		return ""
	}

	elemType := mapType.Elem()

	// A type-parameter element that carries an array-dims companion answers a miss with the zero its
	// dims build, as `var x T` does: `default(T)` is a length-0 array for an array type argument.
	if _, isTypeParam := types.Unalias(elemType).(*types.TypeParam); isTypeParam {
		if companion := v.arrayDimsCompanionFor(elemType); companion != "" {
			return fmt.Sprintf("() => GoArrayZero.Of<%s, %s>()", v.getCSharpTypeName(elemType), companion)
		}

		if zero := v.arrayCoreZero(elemType); zero != "" {
			return "() => " + zero
		}

		// With no companion the miss panics by name for an array type argument, unless its value is never seen.
		return v.unsizedMapReadZero(elemType, indexExpr)
	}

	if zero := v.arrayCoreZero(elemType); zero != "" {
		return "() => " + zero
	}

	// An element struct that holds a type parameter by value (a miss of `map[K]Cell[T]`) tests it the same way.
	if zero := v.unsizedMapReadZero(elemType, indexExpr); zero != "" {
		return zero
	}

	if _, isNamed := types.Unalias(elemType).(*types.Named); isNamed {
		return ""
	}

	array, isArray := elemType.Underlying().(*types.Array)

	if !isArray {
		return ""
	}

	// The element factory rides along for a NESTED shape (`map[k][2][3]int`), exactly as it does
	// for a declaration — otherwise the inner arrays would themselves be length zero.
	return fmt.Sprintf("() => new %s(%s)", v.getCSharpTypeName(elemType),
		v.arrayZeroValueArgs(strconv.FormatInt(array.Len(), 10), array))
}

// mapReadTmpStringKey recognizes Go's `m[string(b)]` map-READ special case — the compiler avoids
// copying b's bytes into a real string because the lookup key provably does not outlive the index
// expression (runtime.slicebytetostringtmp) — and emits the key as golib's `tmpstring(b)`, a
// TRANSIENT @string aliasing the slice's backing. Zero allocation, matching Go's cost model
// (net/textproto's canonicalMIMEHeaderKey common-header probe paid one backing copy per call
// against Go's 0 on a want-zero AllocsPerRun path, L11).
//
// The scope is deliberately EXACTLY the shape whose safety Go's own optimization proves:
//   - a map INDEX in rvalue position (both plain and comma-ok reads; never an assignment target,
//     where the map STORES the key and the alias would escape into the dictionary);
//   - the map's key type is the PREDECLARED string type (the emitted key slot is then exactly
//     @string, which tmpstring produces — a NAMED string key converts through its wrapper and
//     keeps the copying path);
//   - the key expression is a conversion to predeclared string whose operand is a plain []byte
//     (elem exactly basic uint8 — a named-over-byte element emits slice<NamedByte>, which
//     tmpstring's slice<byte> parameter cannot take).
func (v *Visitor) mapReadTmpStringKey(mapType *types.Map, keyExpr ast.Expr) (string, bool) {
	keyBasic, ok := types.Unalias(mapType.Key()).(*types.Basic)

	if !ok || keyBasic.Info()&types.IsString == 0 {
		return "", false
	}

	call, ok := keyExpr.(*ast.CallExpr)

	if !ok || len(call.Args) != 1 || !v.callExprIsTypeConversion(call) {
		return "", false
	}

	// The conversion's RESULT must itself be predeclared string — `myStr(b)` keeps its wrapper path.
	convBasic, ok := types.Unalias(v.getType(call, false)).(*types.Basic)

	if !ok || convBasic.Info()&types.IsString == 0 {
		return "", false
	}

	sliceType, ok := types.Unalias(v.getType(call.Args[0], false)).(*types.Slice)

	if !ok {
		return "", false
	}

	elemBasic, ok := types.Unalias(sliceType.Elem()).(*types.Basic)

	if !ok || elemBasic.Kind() != types.Uint8 {
		return "", false
	}

	return fmt.Sprintf("builtin.tmpstring(%s)", v.convExpr(call.Args[0], nil)), true
}

func (v *Visitor) isGenericTypeArgument(indexExpr *ast.IndexExpr) bool {
	// The index being a TYPE expression of ANY form — `T`, `*T`, `[]T`, `map[K]V`, `pkg.T` —
	// marks a generic instantiation (internal/xcoff's `saferio.SliceCap[*Section]`, a POINTER
	// type argument, which the Ident/Selector cases below miss). go/types records this on the
	// expression directly; without it the Go bracket form survived while convCallExpr also
	// appended the resolved `<...>`, emitting `SliceCap[ж<…>]<ж<…>>(…)` (CS0021/CS0119).
	if tv, ok := v.info.Types[indexExpr.Index]; ok && tv.IsType() {
		return true
	}

	switch index := indexExpr.Index.(type) {
	case *ast.Ident:
		// Check if this identifier refers to a type
		if obj := v.info.Uses[index]; obj != nil {
			_, isTypeName := obj.(*types.TypeName)
			return isTypeName
		}
	case *ast.SelectorExpr:
		// A CROSS-PACKAGE qualified type argument — `reflect.TypeFor[encoding.BinaryMarshaler]`
		// (encoding/gob). Without this the Ident-only check missed it and the generic
		// instantiation kept the Go bracket form while convCallExpr also appended the C#
		// `<...>` from info.Instances, emitting `TypeFor[encoding.BinaryMarshaler]<…>()`
		// (CS1525). The Sel resolving to a TypeName routes it through the `<T>` branch.
		if obj := v.info.Uses[index.Sel]; obj != nil {
			_, isTypeName := obj.(*types.TypeName)
			return isTypeName
		}
	}

	return false
}

// derefdPointerConversion returns the conversion `(*T)(x)` when expr, parentheses aside, is an explicit
// dereference of it, `*(*T)(x)`, and the conversion's type is a pointer; nil otherwise. Such a deref
// names the same variable as the implicit forms `(*T)(x).F` and `(*T)(x)[i]`, and renders like them.
func (v *Visitor) derefdPointerConversion(expr ast.Expr) *ast.CallExpr {
	star, ok := ast.Unparen(expr).(*ast.StarExpr)

	if !ok {
		return nil
	}

	call, ok := ast.Unparen(star.X).(*ast.CallExpr)

	// A slice's array that is only read renders as the array, with no pointer to select through (sliceArrayRead.go).
	if !ok || !v.callExprIsTypeConversion(call) || packageSliceArrayReads[call] != sliceArrayNotRead {
		return nil
	}

	if _, isPtr := types.Unalias(v.info.TypeOf(call)).Underlying().(*types.Pointer); !isPtr {
		return nil
	}

	return call
}

// isIndexedStorage reports whether an index into a value of baseType reads a position of a slice or an array, an array
// behind a pointer for `p[i]`, which Go dereferences itself, included. A type parameter counts when every term of its type
// set is such a type or a string: Go gives `s[i]` over it the meaning it has for each of them.
func isIndexedStorage(baseType types.Type) bool {
	if tp, ok := types.Unalias(baseType).(*types.TypeParam); ok {
		terms := typeParamTermTypes(tp)

		for _, term := range terms {
			if basic, ok := term.Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
				continue
			}

			if !isIndexedStorage(term) {
				return false
			}
		}

		return len(terms) > 0
	}

	underlying := baseType.Underlying()

	if pointer, ok := underlying.(*types.Pointer); ok {
		underlying = pointer.Elem().Underlying()
	}

	switch underlying.(type) {
	case *types.Slice, *types.Array:
		return true
	}

	return false
}
