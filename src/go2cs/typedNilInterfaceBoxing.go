// typedNilInterfaceBoxing.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// This file owns TWO properties, applied at ONE kind of place. The first:
//
//	A Go POINTER entering INTERFACE space is represented by its pointer BOX, carrying its static
//	pointee type — however the pointer was produced.
//
// Go's interface value is a (dynamic type, value) pair, so a pointer in it is never merely an
// address: `any((*T)(nil))` is a NON-nil interface whose %T prints `*T` and whose `x.(*T)` assert
// succeeds with a nil result. Two managed renderings break that, and both are silent:
//
//   - a bare `null` reference boxes as nothing at all — the type is gone, `x == nil` reports Go's
//     false as true, the assert fails, and the reflection bridge sees no descriptor; and
//   - a DEREF-aliased pointer (`ref var p = ref Ꮡp.DerefOrNull()`) rendered by its value alias
//     boxes a COPY of the POINTEE — dynamic type `T` where Go says `*T`, pointer identity lost,
//     and a nil pointer panics at the box rather than crossing intact.
//
// A NON-empty interface target is already correct and takes nothing from here: its conversion goes
// through a generated adapter which holds the box and null-coalesces it to the canonical typed nil
// instance (go2cs-gen's AdapterImplTemplate). The EMPTY interface (`any`) has no adapter — C# boxes
// the value directly — so the treatment has to be emitted, and this is where.
//
// It is applied at the BOUNDARY rather than at the sites that mint nil, because those sites are
// unbounded and mostly not emissions at all: `var p *T` is one, but so is a struct's zero value, a
// `make([]*T, n)` element and a map miss, none of which the converter writes. The boundary is
// finite — the same set of slots boxUntypedConstAsDefaultType already serves, for the same reason
// (a value's Go dynamic type must survive being boxed).
//
// The scope is a genuine `*T` (a `types.Pointer`), plus `unsafe.Pointer` as an arm of its own. A NAMED pointer type
// (`type P *T`) is go2cs-gen's single-field STRUCT over its box, so it cannot be a null reference: its zero value
// boxes as a P holding a nil box, the typed nil Go's interface holds, and it has nothing to carry.
//
// ⚠ CORRECTED 2026-12-16 (option A, COORD 2026-12-15): the named pointer type was the boundary's FOURTH arm while
// go2cs-gen rendered it as a CLASS (the correction below), and the arm emitted `(p ?? (P)nil)`. The wrapper is now a
// struct, `??` on a struct does not compile (CS0019), and a struct's zero value already boxes as its type, so the arm
// and its call-site markers are removed.
//
// ⚠ CORRECTED 2026-11-24 (the BOARD row of 2026-11-23): this paragraph said a named pointer type
// "renders as its generated wrapper struct, cannot be a null reference, and has nothing to carry", and
// excluded it on that premise. The wrapper is go2cs-gen's CLASS (PointerTypeTemplate), whose zero value
// is a null reference by design, so `var p P; var x any = p` boxed nothing: `x == nil` read true and
// `x.(P)` failed, where Go holds a typed nil of dynamic type P. It is now the boundary's fourth arm
// (applyTypedNilNamedPointerBox). The ж<T> accessor cannot serve it -- the wrapper is not a ж<T> -- so a
// null wrapper becomes the type's own canonical typed nil through its public nil conversion, the
// instance `P(nil)` already yields.
//
// ⚠ CORRECTED 2026-09-26 (R, seat (c2)): this paragraph said `unsafe.Pointer` "is a Basic and renders
// as a struct" and so could not be null either, and excluded it on that premise. The premise had gone
// false without anyone re-reading it: unsafe.Pointer is the hand-owned `class Pointer :
// StandardBox<uintptr>`, a nil one renders `default`, and `any(unsafe.Pointer(nil))` reached reflect
// as the ZERO Value — reflect's TestIsZero panicked "call of reflect.Value.IsZero on zero Value" at its
// `{unsafe.Pointer(nil), true}` row, once seat (c) let it run that far. It is now the boundary's third
// arm (applyTypedNilUnsafePointerBox), with its own canonical nil, since the pointer arm's accessor
// binds ж<uintptr> and would answer a different dynamic type.
//
// A SECOND value shape loses its Go type at this same boundary, for a different reason, so it is
// owned here too:
//
//	A Go VARIADIC FUNC entering EMPTY-INTERFACE space is represented by its Go func type.
//
// C# gives a method group or lambda at an untyped destination a NATURAL function type. For a
// non-variadic signature that is `Func<…>`/`Action<…>` — exactly go2cs's own lowering, so the two
// already agree and nothing is emitted. A `params` signature has no BCL delegate, so C# SYNTHESIZES
// one (`<>f__AnonymousDelegate0`) and the box carries that compiler artifact as its dynamic type,
// while every Go-visible spelling of the same func — a type assertion, a type switch,
// `reflect.TypeOf` — names golib's `Actionꓸꓸꓸ`/`Funcꓸꓸꓸ` family. html/template's `funcMap`
// (`map[string]any` of `func(...any) string` escapers) is the corpus instance: its own test's
// `funcMap[n].(func(...any) string)` threw `interface conversion: interface {} is
// <>f__AnonymousDelegate0, not go.Funcꓸꓸꓸ<object, @string>`. The cast is a no-op wherever the value
// already has that type, so it widens nothing; it pins the dynamic type at the one place that
// records it. A NON-empty interface target needs nothing here either — no Go interface but the
// empty one can be satisfied by a bare func type (a func type has no methods), so the adapter
// route never sees this shape.
//
// The two treatments are MUTUALLY EXCLUSIVE — a value is a pointer or a func, never both — which is
// why they share the boundary's entry points rather than needing a second set.

package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// pointerBoxesIntoEmptyInterface reports whether `value` is a Go pointer being emitted into an
// EMPTY-interface slot — the condition for BOTH halves of the boundary treatment (rendering the
// pointer as its box, and carrying the type of a nil one).
func (v *Visitor) pointerBoxesIntoEmptyInterface(target types.Type, value ast.Expr) bool {
	if value == nil || !isEmptyInterfaceTarget(target) {
		return false
	}

	// paramPointerType: an ERASED pointer-core type parameter renders as its pointer's ж<T>, so it boxes the same way.
	_, isPointer := v.paramPointerType(v.getType(value, false))

	return isPointer
}

// boxPointerIntoEmptyInterface applies this file's boundary treatment to an already-rendered value
// bound for an EMPTY-interface slot: a POINTER gains the typed-nil accessor, so a null reference
// crosses as the canonical typed nil instance instead of as an untyped C# null; a VARIADIC FUNC
// gains the cast to its Go func type. A no-op for every other slot, for every other value shape, and
// for a pointer whose rendering provably cannot be null. (The name predates the second treatment and
// is kept so the ten call sites stay untouched; see the file header for both properties.)
//
// The same sites carry one more boundary, because they are every place a value meets a slot of known type: a *T value
// bound for a slot of an UNERASED pointer-core type parameter (pointerIntoUnerasedPointerCore).
func (v *Visitor) boxPointerIntoEmptyInterface(target types.Type, value ast.Expr, rendered string) string {
	if converted, ok := v.pointerIntoUnerasedPointerCore(target, value, rendered); ok {
		return converted
	}

	if !isEmptyInterfaceTarget(target) || value == nil {
		return rendered
	}

	// A TYPE-PARAMETER value takes its own arm, here where the target is known to be a real empty interface: a
	// slot of type-parameter type (`eq(v1, v2)` with eq func(E, E) bool) is not one, and wrapping there would turn E
	// into object (applyTypedNilTypeParamBox). An ERASED pointer-core type parameter is not one: it renders as its
	// pointer's ж<T>, so it takes the pointer arm (applyTypedNilPointerBox, through paramPointerType).
	if typeParam, ok := v.getType(value, false).(*types.TypeParam); ok && !v.typeIsErasedPointerCore(typeParam) {
		return applyTypedNilTypeParamBox(typeParam, rendered)
	}

	return v.applyTypedNilPointerBox(value, rendered)
}

// pointerIntoUnerasedPointerCore converts a *T value bound for a slot of an UNERASED pointer-core type parameter P
// (unerasedPointerCore): `var p P = &os[i]` in a method of zap's `objectValues[T, P]`. The value renders as the box
// ж<T>, and P is an unconstrained C# type parameter, so the bare value is CS0029 and a direct cast CS0030. P's type
// set is exactly {*T}, so P IS ж<T> in every instantiation: the cast through object cannot fail and changes no
// reference.
func (v *Visitor) pointerIntoUnerasedPointerCore(target types.Type, value ast.Expr, rendered string) (string, bool) {
	if target == nil || value == nil || rendered == "" {
		return "", false
	}

	typeParam, ok := types.Unalias(target).(*types.TypeParam)

	if !ok {
		// The reverse: a value of a parameter with one core pointer type bound for a slot of the UNNAMED pointer type
		// `*T` (`var q *node = p`, `return p` from a func returning *node). Go assigns it there, as every type in the
		// set is; in C# it is the box the pointer holds.
		if _, isPointer := types.Unalias(target).(*types.Pointer); isPointer {
			if _, core := v.unerasedCorePointerType(v.getType(value, false)); core {
				// An identifier renders as the P it is: a slot of pointer type renders it in pointer context, where a
				// P names no box of its own (`Ꮡp`).
				if ident, ok := ast.Unparen(value).(*ast.Ident); ok {
					rendered = v.convIdent(ident, DefaultIdentContext())
				}

				return corePointerBox(rendered), true
			}
		}

		return "", false
	}

	if _, isPointer := types.Unalias(v.getType(value, false)).(*types.Pointer); !isPointer {
		return "", false
	}

	// A parameter constrained to ICorePointer (a pointer type set with one core type, typeParamCorePointer) builds
	// its value from the box through the constraint, whatever the type argument is: ж<T> or a defined pointer type.
	// `[P ~*node]` takes a *node in an assignment, a declaration and a return, as Go assigns it to every type in the
	// set.
	// An identifier renders in pointer context: a deref-aliased `*T` parameter `q` is its box `Ꮡq` there.
	if _, core := typeParamCorePointer(typeParam); core && !v.typeIsErasedPointerCore(typeParam) {
		if ident, ok := ast.Unparen(value).(*ast.Ident); ok {
			ptrContext := DefaultIdentContext()
			ptrContext.isPointer = true
			rendered = v.convIdent(ident, ptrContext)
		}

		return corePointerFromBox(v.getCSharpTypeName(target), rendered), true
	}

	if !v.unerasedPointerCore(typeParam) {
		return "", false
	}

	return unerasedPointerCoreCast(v.getCSharpTypeName(target), rendered), true
}

// corePointerFromBox is `P.FromBox(x)`, applied once, as unerasedPointerCoreCast is.
func corePointerFromBox(typeName string, rendered string) string {
	prefix := typeName + ".FromBox("

	if strings.HasPrefix(rendered, prefix) && strings.HasSuffix(rendered, ")") {
		return rendered
	}

	return prefix + rendered + ")"
}

// unerasedPointerCoreCast is the cast itself, `(P)(object)(x)`, applied once: the declaration, return and explicit
// conversion routes can each meet the same value, and a value already cast is returned as it is.
func unerasedPointerCoreCast(typeName string, rendered string) string {
	if isUnerasedPointerCoreCast(typeName, rendered) {
		return rendered
	}

	return unerasedPointerCoreCastPrefix(typeName) + rendered + ")"
}

// isUnerasedPointerCoreCast reports whether rendered is already unerasedPointerCoreCast's output for typeName.
func isUnerasedPointerCoreCast(typeName string, rendered string) bool {
	return strings.HasPrefix(rendered, unerasedPointerCoreCastPrefix(typeName)) && strings.HasSuffix(rendered, ")")
}

func unerasedPointerCoreCastPrefix(typeName string) string {
	return "(" + typeName + ")(object)("
}

// applyTypedNilPointerBox is boxPointerIntoEmptyInterface for a caller that has already established
// its slot is an empty interface (the twin of applyUntypedConstBoxCast / boxUntypedConstAsDefaultType).
// A pointer whose rendering provably cannot be null passes through unchanged; a non-pointer value
// takes the variadic-func arm, which is itself a no-op for every value shape but that one.
func (v *Visitor) applyTypedNilPointerBox(value ast.Expr, rendered string) string {
	if rendered == "" || value == nil {
		return rendered
	}

	valueType := v.getType(value, false)

	if isExactUnsafePointer(valueType) {
		return v.applyTypedNilUnsafePointerBox(valueType, v.unsafePointerExprNeverRendersNull(value), rendered)
	}

	if typedNilContainerAccessorFor(valueType) != "" {
		return v.applyTypedNilContainerBox(value, rendered)
	}

	if _, isPointer := v.paramPointerType(valueType); !isPointer {
		// The sibling treatments this file owns, at the same boundary and mutually exclusive
		// with the pointer one: a VARIADIC func value must carry its Go func type, or C#'s
		// synthesized natural delegate becomes the box's dynamic type; and a func value that can
		// be NULL must carry its type through a carrier, since the cast is erased at the box.
		// Cast first, then carry — the cast is what makes the carrier's type word the Go one.
		// See the file header.
		return v.applyTypedNilFuncBox(valueType, v.funcExprNeverRendersNull(value), v.funcExprHasNoRecord(value), v.applyVariadicFuncBoxCast(valueType, rendered))
	}

	return v.withPointerBoundaryAccessor(value, rendered)
}

// withPointerBoundaryAccessor appends pointerBoundaryAccessor to a rendered pointer expression. The address of a
// conversion can render as a cast, `(ж<slice<array<nint>>>)(…)`, which the accessor must follow in parentheses.
func (v *Visitor) withPointerBoundaryAccessor(value ast.Expr, rendered string) string {
	accessor := v.pointerBoundaryAccessor(value)

	if accessor == "" {
		return rendered
	}

	if v.isAddressOf(value) && strings.HasPrefix(rendered, "(") {
		rendered = parenthesizedOperand(rendered)
	}

	return rendered + "." + accessor
}

// pointerBoundaryAccessor is the accessor a pointer expression takes on its way into an empty interface, or "" when it
// needs none. One that may be null takes typedNilBoxAccessorFor. One that provably is not, `&x`, takes the same
// accessor when its pointee is a slice or map that reaches an unnamed array, `Ꮡx.OrTypedNil(2L)`: x may hold
// a nil, which names no length, and the static type written here is the last place that does
// (`x := [][2]int(nil); json.Unmarshal(doc, &x)` decoded empty arrays). So does one whose pointee is a func type with a
// length or a direction in its signature, `Ꮡf.OrTypedNil("func([2])")`, and new of one. It covers whatever put the nil there, a
// conversion, a parameter, a result, a field, an element. new(T) carries its lengths already (@newOfDims).
func (v *Visitor) pointerBoundaryAccessor(value ast.Expr) string {
	valueType := v.getType(value, false)

	if !v.pointerExprNeverRendersNull(value) {
		return typedNilBoxAccessorFor(valueType)
	}

	if v.isAddressOf(value) && pointeeHidesArrayDims(valueType) || pointeeSigDims(valueType) != "" && (v.isAddressOf(value) || v.isNewCall(value)) {
		return typedNilBoxAccessorFor(valueType)
	}

	return ""
}

// isNewCall reports whether an expression is a call of the builtin new.
func (v *Visitor) isNewCall(expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)

	if !ok {
		return false
	}

	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	return ok && ident.Name == "new" && v.identIsUniverseBuiltin(ident)
}

// isAddressOf reports whether a pointer expression is `&x`, or a conversion of one.
func (v *Visitor) isAddressOf(expr ast.Expr) bool {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.UnaryExpr:
		return expr.Op == token.AND
	case *ast.CallExpr:
		if isConversion, _ := v.isTypeConversion(expr); isConversion && len(expr.Args) == 1 {
			return v.isAddressOf(expr.Args[0])
		}
	}

	return false
}

// applyTypedNilTypeParamBox is the boundary treatment for a value of TYPE-PARAMETER type bound for a REAL empty
// interface (the caller checks the target with isEmptyInterfaceTarget, which rejects a type-parameter slot): inside a
// generic body the
// converter cannot tell whether the type argument is a pointer, a func, an unsafe.Pointer or none of them, so the
// value takes golib's OrTypedNilOf, which decides once per type argument (errors_test's testAsType[E compError]
// boxed a nil *fs.PathError as Go's nil interface: `%T` read <nil> and `any(e) == nil` answered true). A type
// parameter whose type set holds none of them (`[T ~int | ~string]`) passes through unchanged.
func applyTypedNilTypeParamBox(typeParam *types.TypeParam, rendered string) string {
	if !typeParamCanHoldNilReference(typeParam) {
		return rendered
	}

	return "(" + rendered + ")." + TypedNilTypeParamAccessor
}

// typeParamCanHoldNilReference reports whether a type parameter's type set can hold a value go2cs renders as a null
// C# reference that Go treats as a typed nil: a pointer, a func or an unsafe.Pointer (slices, maps and channels are
// golib structs and never null). Only a UNION restricts a type set -- `comparable` does not, it holds pointers -- so a
// pure method set (`any`, `error`) or a constraint with no union (`interface{ comparable; error }`) qualifies, and a
// union qualifies when one of its terms does.
func typeParamCanHoldNilReference(typeParam *types.TypeParam) bool {
	iface, ok := typeParam.Constraint().Underlying().(*types.Interface)

	if !ok || iface.IsMethodSet() {
		return true
	}

	hasUnion := false

	for i := range iface.NumEmbeddeds() {
		union, isUnion := iface.EmbeddedType(i).(*types.Union)

		if !isUnion {
			continue
		}

		hasUnion = true

		for j := range union.Len() {
			term := union.Term(j).Type()

			if inner, isTypeParam := term.(*types.TypeParam); isTypeParam && typeParamCanHoldNilReference(inner) {
				return true
			}

			switch underlying := term.Underlying().(type) {
			case *types.Pointer, *types.Signature:
				return true
			case *types.Basic:
				if underlying.Kind() == types.UnsafePointer {
					return true
				}
			}
		}
	}

	return !hasUnion
}

// applyTypedNilPointerBoxToType is applyTypedNilPointerBox for a caller that holds the value's TYPE
// but has no AST expression for it: a tuple element DECONSTRUCTED from a multi-value call, which is
// a temporary the converter minted rather than a node the Go source wrote. Same boundary, same two
// mutually-exclusive treatments; only the pointer arm's null test differs, and here it has one
// answer — pointerExprNeverRendersNull recognizes `&x`, `new(T)` and a nil conversion, and a call
// result is none of them — so a pointer element always takes the accessor.
//
// The caller this exists for is visitReturnStmt's forwarded multi-value return. Its EMPTY-interface
// elements must not go through convertToInterfaceType: `any` has no adapter to hold the box, so that
// route falls through to the pointer-DEREF prefix and boxes a COPY OF THE POINTEE — dynamic type `T`
// where Go says `*T`. That is this file's first property, reached by a path that had no boundary
// treatment on it (crypto/x509 parsePublicKey / parsePKCS8PrivateKey forwarding
// `ecdh.X25519().NewPublicKey(der)` into `(any, error)`: `%T`, reflect.TypeOf and every
// `case *ecdh.PublicKey` type-switch arm disagreed with Go).
func (v *Visitor) applyTypedNilPointerBoxToType(valueType types.Type, rendered string) string {
	if rendered == "" || valueType == nil {
		return rendered
	}

	if isExactUnsafePointer(valueType) {
		return v.applyTypedNilUnsafePointerBox(valueType, false, rendered)
	}

	if accessor := typedNilContainerAccessorFor(valueType); accessor != "" {
		return parenthesizedOperand(rendered) + "." + accessor
	}

	if _, isPointer := v.paramPointerType(valueType); !isPointer {
		// No AST expression to test, so the func arm takes its conservative answer — a tuple
		// element deconstructed from a call result is exactly the shape that can be nil, and it is
		// neither a literal nor a method group.
		return v.applyTypedNilFuncBox(valueType, false, false, v.applyVariadicFuncBoxCast(valueType, rendered))
	}

	return rendered + "." + typedNilBoxAccessorFor(valueType)
}

// spreadResultForParam converts one result of a SOLE multi-value argument, `use(pair())`, into its parameter as the
// same value written as a direct argument converts: an EMPTY interface takes the typed-nil boundary by type (a nil
// pointer stays a typed nil), a non-empty interface takes convertToInterfaceType (a pointer's adapter), and a func
// parameter of another func type takes funcValueForResult's delegate conversion. The spread passed its temps bare, so
// a nil *T reached `any` as Go's nil interface (`%T` <nil>, `== nil` true) and a *T reached fmt.Stringer as the box
// itself (CS1503). The result is a converter-minted temp with no AST to prove non-null, hence the by-type forms, as
// visitReturnStmt's forwarded multi-value return uses them. A type-parameter slot is not an interface boundary.
func (v *Visitor) spreadResultForParam(target types.Type, source types.Type, rendered string) string {
	if target == nil || source == nil || types.Identical(target, source) {
		return rendered
	}

	if _, isTypeParam := types.Unalias(target).(*types.TypeParam); !isTypeParam {
		if isIface, isEmpty := isInterface(target); isIface {
			if !isEmpty {
				return v.convertToInterfaceType(target, source, rendered)
			}

			// An erased pointer-core result is its pointer's box already, so it takes the pointer's accessor.
			if v.typeIsErasedPointerCore(source) {
				return rendered + "." + TypedNilBoxAccessor
			}

			if typeParam, ok := types.Unalias(source).(*types.TypeParam); ok {
				return applyTypedNilTypeParamBox(typeParam, rendered)
			}

			return v.applyTypedNilPointerBoxToType(source, rendered)
		}
	}

	return v.funcValueForResult(target, source, rendered)
}

// applyVariadicFuncBoxCast casts an already-rendered VARIADIC func value to its Go func type's C#
// delegate so the empty-interface box carries the type Go names rather than the anonymous delegate
// C# synthesizes for a `params` method group or literal. A no-op for every other value shape, and
// for a value that already has the type (the cast is then redundant, never wrong).
//
// getCSharpTypeName renders a func type STRUCTURALLY through iifeDelegateType — the same function
// convTypeAssertExpr renders the assertion's target type with — so the boxing side and the reading
// side of a `x.(func(…))` are composed by one renderer and cannot drift.
func (v *Visitor) applyVariadicFuncBoxCast(valueType types.Type, rendered string) string {
	castType := v.variadicFuncBoxCastType(valueType)

	if castType == "" {
		return rendered
	}

	return fmt.Sprintf("((%s)(%s))", castType, rendered)
}

// methodValueRendersAsLambda reports whether value is a method value, `t.M`, rendered as a lambda that nothing encloses:
// `(nint p1) => t.M(p1)`. An interface's method value renders as a method group, and a variadic one already carries the
// cast to its Go func type.
func (v *Visitor) methodValueRendersAsLambda(value ast.Expr, rendered string) bool {
	selector, ok := value.(*ast.SelectorExpr)

	if !ok {
		return false
	}

	selection, ok := v.info.Selections[selector]

	return ok && selection.Kind() == types.MethodVal && strings.Contains(rendered, ") => ") && !wrappedWhole(rendered)
}

// variadicFuncBoxCastType names the delegate a value of valueType must be cast to when boxed into an
// EMPTY-interface slot, or "" when the value is not a variadic func. It is the answer for callers
// that carry a per-element CAST (composite literals' castArgToType) rather than a rendered string,
// so both consumers ask one function and the two slots cannot disagree.
func (v *Visitor) variadicFuncBoxCastType(valueType types.Type) string {
	if valueType == nil {
		return ""
	}

	sig, ok := valueType.Underlying().(*types.Signature)

	if !ok || !sig.Variadic() || sig.Params().Len() == 0 {
		return ""
	}

	return v.getCSharpTypeName(valueType)
}

// emptyInterfacePointerContexts returns `contexts` with the ident context's isPointer set when
// `value` is a pointer bound for an empty-interface slot, so a deref-aliased pointer renders as its
// BOX (`Ꮡp`) rather than as the value alias whose boxing would capture a copy of the pointee. The
// flag is inert for a pointer that already holds its own box (a plain local), so this only ever
// moves the aliased shapes.
func (v *Visitor) emptyInterfacePointerContexts(target types.Type, value ast.Expr, contexts []ExprContext) []ExprContext {
	if !v.pointerBoxesIntoEmptyInterface(target, value) {
		return contexts
	}

	return withPointerIdentContext(contexts)
}

// erasedPointerCoreInterfaceContexts is emptyInterfacePointerContexts' twin for a NON-empty interface slot: a value of an
// ERASED pointer-core type parameter is the box ж<S>, which the dynamic conversion asserts to the interface
// (convertToInterfaceTypeSlot). A deref-aliased PARAMETER of that type renders its value alias, the pointee, unless it
// is asked for its box, and then the interface held a copy of *n where Go's holds n. A value of any other type is left
// as it was, and so is a TYPE-PARAMETER slot, which is not an interface value.
func (v *Visitor) erasedPointerCoreInterfaceContexts(target types.Type, value ast.Expr, contexts []ExprContext) []ExprContext {
	if target == nil || value == nil {
		return contexts
	}

	if _, isTypeParam := types.Unalias(target).(*types.TypeParam); isTypeParam {
		return contexts
	}

	if isIface, isEmpty := isInterface(target); !isIface || isEmpty || !v.typeIsErasedPointerCore(v.getType(value, false)) {
		return contexts
	}

	return withPointerIdentContext(contexts)
}

// withPointerIdentContext returns `contexts` with the ident context's isPointer set, adding one when there is none.
func withPointerIdentContext(contexts []ExprContext) []ExprContext {
	result := make([]ExprContext, 0, len(contexts)+1)
	found := false

	for _, context := range contexts {
		if identContext, ok := context.(IdentContext); ok {
			identContext.isPointer = true
			result = append(result, identContext)
			found = true
			continue
		}

		result = append(result, context)
	}

	if !found {
		identContext := DefaultIdentContext()
		identContext.isPointer = true
		result = append(result, identContext)
	}

	return result
}

// pointerExprNeverRendersNull reports whether a pointer expression's RENDERING can never be a bare
// null reference, so the typed-nil accessor would be dead weight. Decided from the AST, not from
// the rendered text: an address-of (`&x`, including of a composite literal), a `new(T)`, and a
// nil→pointer CONVERSION (`(*T)(nil)`, which already renders the canonical instance) are the shapes
// that qualify. Everything else — an identifier, a field, an element, a call result — may be nil and
// is wrapped.
func (v *Visitor) pointerExprNeverRendersNull(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.ParenExpr:
		return v.pointerExprNeverRendersNull(expr.X)
	case *ast.UnaryExpr:
		return expr.Op == token.AND
	case *ast.CallExpr:
		if ident, ok := expr.Fun.(*ast.Ident); ok && ident.Name == "new" && v.identIsUniverseBuiltin(ident) {
			return true
		}

		// A pointer CONVERSION is exactly as null-able as its operand: `(*T)(nil)` already renders
		// the canonical instance, and `(*Buffer)(&b)` (log/slog's buffer pool) can no more be null
		// than the address it converts. Anything else — a conversion of an identifier, of an
		// unsafe.Pointer, of a call result — stays conservative and takes the accessor.
		if len(expr.Args) == 1 {
			if isConversion, _ := v.isTypeConversion(expr); isConversion {
				if tv, ok := v.info.Types[expr.Args[0]]; ok && tv.IsNil() && v.isPointerConversionTarget(expr.Fun) {
					return true
				}

				return v.pointerExprNeverRendersNull(expr.Args[0])
			}
		}
	}

	return false
}

// isPointerConversionTarget reports whether a conversion's Fun names a pointer type, unnamed (`*T`) or named
// (`type P *T`): only those render a nil operand as their canonical instance. Any other hop -- `unsafe.Pointer(nil)`,
// `uintptr(0)` -- renders a null reference, so an outer conversion that recurses into it must not take the inner nil
// as proof that the outer one cannot be null (`(*T)(unsafe.Pointer(nil))`).
func (v *Visitor) isPointerConversionTarget(fun ast.Expr) bool {
	tv, ok := v.info.Types[fun]

	if !ok || !tv.IsType() {
		return false
	}

	if _, isPointer := types.Unalias(tv.Type).(*types.Pointer); isPointer {
		return true
	}

	return isNamedPointerType(tv.Type)
}

// isNamedPointerType reports whether t is a DEFINED type whose underlying type is a pointer (`type P
// *T`), the type go2cs-gen renders as a single-field struct over its box, whose zero value is Go's nil. An
// alias of `*T` is the pointer itself and takes the pointer arm.
func isNamedPointerType(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	if !ok {
		return false
	}

	_, isPointer := named.Underlying().(*types.Pointer)

	return isPointer
}

// isExactUnsafePointer reports whether t IS unsafe.Pointer (through an alias), never a NAMED type over
// it: a defined `type P unsafe.Pointer` renders as its generated wrapper struct, which cannot be null
// and so has nothing to carry.
func isExactUnsafePointer(t types.Type) bool {
	basic, ok := types.Unalias(t).(*types.Basic)

	return ok && basic.Kind() == types.UnsafePointer
}

// applyTypedNilUnsafePointerBox carries unsafe.Pointer's Go type across the empty-interface boundary
// when the value can be null — the THIRD arm, beside the pointer and func ones. `unsafe.Pointer` is
// the hand-owned `class Pointer : StandardBox<uintptr>`, so a nil one renders `default`, a C# null
// that boxes as nothing: `any(unsafe.Pointer(nil))` reached reflect as the ZERO Value, and TestIsZero
// panicked "call of reflect.Value.IsZero on zero Value" at its `{unsafe.Pointer(nil), true}` row. The
// pointer arm's `OrTypedNil()` cannot serve it: that extension binds `ж<uintptr>` and would hand back
// ж<uintptr>'s nil box, a different dynamic type. So the canonical nil is the Pointer class's own,
// reached through a static call — the type name comes from the same renderer every other spelling of
// unsafe.Pointer uses.
func (v *Visitor) applyTypedNilUnsafePointerBox(valueType types.Type, neverNull bool, rendered string) string {
	if neverNull {
		return rendered
	}

	return fmt.Sprintf("%s.%s(%s)", v.getCSharpTypeName(valueType), TypedNilUnsafePointerAccessor, rendered)
}

// unsafePointerExprNeverRendersNull reports whether an unsafe.Pointer-typed expression's RENDERING
// provably cannot be null: a CONVERSION FROM A POINTER OR A uintptr constructs a Pointer
// (`new @unsafe.Pointer(…)` / `FromPinnedBox(…)`), and a nil box or a zero address constructs the
// structurally-nil one rather than a null reference. Everything else is left conservative: the nil
// conversion renders a cast of null (`(@unsafe.Pointer)default`, TestIsZero's row), a conversion of
// an operand that is ALREADY an unsafe.Pointer renders as that operand, and a variable, a field or a
// call result can each hold null.
func (v *Visitor) unsafePointerExprNeverRendersNull(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.ParenExpr:
		return v.unsafePointerExprNeverRendersNull(expr.X)
	case *ast.CallExpr:
		if len(expr.Args) != 1 {
			return false
		}

		// Asked of go/types directly: the converter's isTypeConversion answers false for
		// `unsafe.Pointer(&x)`, which it lowers through its own pinned-box route (FromPinnedBox).
		if tv, ok := v.info.Types[expr.Fun]; !ok || !tv.IsType() {
			return false
		}

		operandExpr := expr.Args[0]

		if tv, ok := v.info.Types[operandExpr]; ok && tv.IsNil() {
			return false
		}

		if ident, ok := operandExpr.(*ast.Ident); ok && ident.Name == "nil" {
			return false
		}

		operandType := v.getType(operandExpr, false)

		if operandType == nil {
			return false
		}

		switch operand := operandType.Underlying().(type) {
		case *types.Pointer:
			return true
		case *types.Basic:
			return operand.Kind() == types.Uintptr
		}
	}

	return false
}

// applyTypedNilFuncBox carries a FUNC value's Go type across the empty-interface boundary when the
// value can be null. It is the delegate-shaped sibling of the pointer arm's TypedNilBoxAccessor, and
// it exists because a CAST is not a value: `ж<T>` holds its pointee type so boxing it keeps the type,
// while `(object)(Action)null` is simply `null`. The variadic cast this boundary already applies
// therefore pins the dynamic type only for a NON-null func — which is why this runs AFTER it, over
// the cast's result, so the carrier's type word is the Go func type rather than C#'s natural one.
//
// A func type with an array or a one-way channel in its signature passes that signature, `OrTypedNilFunc("func([2])(->)")`
// (paramSigDims): the delegate type has neither, and here the static type still names them. It is asked of a func that
// cannot be null too, when the value itself has no record of them (funcExprHasNoRecord), cast to its delegate type first.
//
// A no-op for every other value shape, and for every other func that provably cannot be null.
func (v *Visitor) applyTypedNilFuncBox(valueType types.Type, neverNull bool, noRecord bool, rendered string) string {
	if rendered == "" || valueType == nil {
		return rendered
	}

	if signature := paramSigDims(valueType); signature != "" && (!neverNull || noRecord) {
		if neverNull {
			rendered = fmt.Sprintf("(%s)(%s)", v.getCSharpTypeName(valueType), rendered)
		}

		return "(" + rendered + ")." + strings.TrimSuffix(TypedNilFuncAccessor, ")") + "\"" + signature + "\")"
	}

	if neverNull {
		return rendered
	}

	if _, isFunc := valueType.Underlying().(*types.Signature); !isFunc {
		return rendered
	}

	// PARENTHESIZED, unlike the pointer arm's append. Member access binds tighter than a cast in C#,
	// so `(Action)(default).OrTypedNilFunc()` parses as `(Action)((default).OrTypedNilFunc())` —
	// the cast lands on the accessor's RESULT and the operand it was meant to type is bare `default`.
	// The pointer arm never meets this because its renderings arrive already parenthesized
	// (`((ж<T>)nil)`); a func's nil CONVERSION does not, and that is exactly the shape this arm
	// exists for. Measured on the emitted C#, not reasoned about.
	return "(" + rendered + ")." + TypedNilFuncAccessor
}

// funcExprHasNoRecord reports whether a func value that cannot be null is one whose signature nothing records: a method
// bound to a receiver, `x.M`, or an interface's method expression, `I.M`. The lengths and directions of a declared func are
// recorded with it, and a func literal states its own.
func (v *Visitor) funcExprHasNoRecord(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.ParenExpr:
		return v.funcExprHasNoRecord(expr.X)
	case *ast.SelectorExpr:
		selection, ok := v.info.Selections[expr]
		return ok && (selection.Kind() == types.MethodVal || selection.Kind() == types.MethodExpr && types.IsInterface(selection.Recv()))
	case *ast.CallExpr:
		if len(expr.Args) == 1 {
			if isConversion, _ := v.isTypeConversion(expr); isConversion {
				return v.funcExprHasNoRecord(expr.Args[0])
			}
		}
	}

	return false
}

// funcExprNeverRendersNull reports whether a func-typed expression's RENDERING provably cannot be a
// null delegate — the func arm's twin of pointerExprNeverRendersNull, and deliberately narrower.
//
// The shapes that qualify are the ones the corpus is almost entirely made of (censused at the
// boundary, 2026-09-01): a func LITERAL, which allocates a delegate, and a METHOD GROUP — an
// identifier naming a declared func, or a SELECTOR naming one through its package or receiver
// (`fmt.Sprint`). All are non-null by construction, and exempting them is what holds this change's
// footprint to the sites that can actually be nil.
//
// ⚠ The SELECTOR arm was missing from the first cut, and the census inherited the omission because
// the sizing probe reused this predicate: `text/template`'s `fmt.Sprint`/`Sprintf`/`Sprintln` were
// counted as nullable and reported as a 3-site production blast radius. They are method groups and
// can never be null. With the arm present the production radius is ZERO — every func the corpus
// boxes into `any` is provably non-null — and the treatment reaches only the test dimension, where
// typed nils are written deliberately. A predicate that a census is keyed on is a predicate whose
// gaps the census cannot see.
//
// A nil CONVERSION is NOT exempt, and that is the one place this differs from the pointer twin.
// `(*T)(nil)` already renders the canonical typed-nil box, so the pointer arm can pass it through;
// `(func())(nil)` renders `(Action)(default)` — a cast of null, i.e. precisely the shape that loses
// the type word — so it needs the carrier like any other nullable func. Reading that difference off
// the pointer arm rather than measuring it would have exempted the one expression TestMapOf uses.
func (v *Visitor) funcExprNeverRendersNull(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.ParenExpr:
		return v.funcExprNeverRendersNull(expr.X)
	case *ast.FuncLit:
		return true
	case *ast.Ident:
		_, isFunc := v.info.Uses[expr].(*types.Func)

		return isFunc
	case *ast.SelectorExpr:
		// A QUALIFIED method group — `fmt.Sprint`, or a method value read off a receiver. The
		// selection's object is what decides it, not the expression's shape: `x.f` where f is a
		// FIELD of func type is an ordinary nullable value and must fall through.
		if selection, ok := v.info.Selections[expr]; ok {
			_, isFunc := selection.Obj().(*types.Func)

			return isFunc
		}

		// No selection record: a package-qualified reference (`fmt.Sprint`), whose object is
		// recorded against the selector's own identifier.
		_, isFunc := v.info.Uses[expr.Sel].(*types.Func)

		return isFunc
	case *ast.IndexExpr:
		// An explicit INSTANTIATION of a generic func — `pick[string]` — is the same method group
		// as the bare identifier, with its type arguments spelled (`pick<@string>`), and can no
		// more be null. It is treated exactly as the function's own identifier is: the indexed
		// operand decides. An ordinary index — `table[0]` over a slice or map of funcs — has a
		// variable or call as its operand, is nullable, and falls through to false. Without this
		// arm the instantiation took the accessor and rendered `(pick<@string>).OrTypedNilFunc()`,
		// which C# refuses (CS0119: member access on a method group).
		return v.funcExprNeverRendersNull(expr.X)
	case *ast.IndexListExpr:
		// The same, for two or more type arguments (`pair[string, int]`).
		return v.funcExprNeverRendersNull(expr.X)
	case *ast.CallExpr:
		// A func CONVERSION is exactly as nullable as its operand — the pointer twin's own words for
		// the same shape. `Doubler(func(w int) int { … })` renders as a delegate CONSTRUCTION and can
		// no more be null than the literal it wraps (tests/Behavioral/MethodlessFuncTypeAssert is the
		// corpus instance, and it is where this arm was found missing).
		//
		// The DIFFERENCE from the pointer twin, and it is the whole reason this file exists: a NIL
		// conversion is not exempt here. `(*T)(nil)` already renders the canonical typed-nil box, so
		// the pointer arm passes it through; `(func())(nil)` renders `(Action)(default)` — a cast of
		// null — which is precisely the shape that loses the type word. Recursing into the operand
		// gives that for free: a nil operand is not provably non-null, so it takes the carrier.
		if len(expr.Args) == 1 {
			if isConversion, _ := v.isTypeConversion(expr); isConversion {
				return v.funcExprNeverRendersNull(expr.Args[0])
			}
		}

		return false
	}

	return false
}

// typedNilContainerAccessorFor is the boundary accessor for a value of an UNNAMED slice or map type whose element, key
// or value reaches an unnamed array, or "" for every other type (P2-DIMS-FOLLOWON E2). A NIL slice or map has no backing
// or store to record the lengths against, so reflect.TypeOf of a nil [][2]byte read [][?]uint8 where Go reads
// [][2]uint8. Here, at the conversion into an interface, the static type still names them: a slice passes its
// element's lengths, `OrTypedNil(2L)`, the list a creation site records (sliceElemArrayDims); a map passes its value's,
// and its key's first when the key holds an array, `OrTypedNilKeyDims([2L])`, the lists withMapDims records. golib
// boxes a non-nil value as before and a nil one as ONE interned box that carries them (golib PointerExtensions, in
// ж.PointerExtensions.NilContainers.cs).
//
// A NAMED slice or map type is left alone: it is a go2cs-gen wrapper, not slice<T> or map<K, V>, and its creation sites
// record against the inner value it wraps. A side that reaches only a NAMED array needs nothing, since a named array
// says its own length. A value of type-parameter type is not one of these, so a nil slice reaching `any` through a
// type parameter keeps the [?] floor (KnownIssues).
//
// An unnamed CHANNEL type with a direction is the third container. chan T, <-chan T and chan<- T emit as one channel<T>
// whose value carries the direction, and a value nothing stored into carries none: an element of `make([]<-chan int, 2)`,
// a map miss, a receive from a closed channel. A type assertion reads the direction (chanAssertDirections), so the box
// takes it from the static type here, whatever produced the value: `AsRecvOnly()`, or the whole cargo when the element
// is itself a channel or an array.
//
// One whose elements reach a func type with a length or a direction in its signature passes the signature,
// `fs.OrTypedNil("func([2])")` (chainSigDims), whatever produced it: no creation site records it.
func typedNilContainerAccessorFor(t types.Type) string {
	if t == nil {
		return ""
	}

	switch types.Unalias(t).(type) {
	case *types.Chan, *types.Slice, *types.Map:
		if signature := chainSigDims(t); signature != "" {
			return "OrTypedNil(\"" + signature + "\")"
		}
	}

	switch container := types.Unalias(t).(type) {
	case *types.Chan:
		if len(chanDirChain(container)) == 0 {
			return ""
		}

		if cargo := chanCargoExpr(container); cargo != "" {
			return "WithCargo(" + cargo + ")"
		}

		if container.Dir() == types.RecvOnly {
			return "AsRecvOnly()"
		}

		return "AsSendOnly()"
	case *types.Slice:
		if !reachesUnnamedArray(container.Elem()) {
			return ""
		}

		if dims := sliceElemArrayDims(container); len(dims) > 0 {
			return "OrTypedNil(" + dimsLiteralArgs(dims) + ")"
		}

		// The array lies under a second container, `[][][2]int`. No creation site records its length and no element
		// shows it, so a live value takes the accessor too, and golib records the length on its backing.
		return "OrTypedNil(" + dimsLiteralArgs(nilPointeeDims(container.Elem())) + ")"
	case *types.Map:
		var keyDims, dims []int64

		if reachesUnnamedArray(container.Key()) {
			keyDims = nilPointeeDims(container.Key())
		}

		if reachesUnnamedArray(container.Elem()) {
			dims = nilPointeeDims(container.Elem())
		}

		if len(keyDims) > 0 {
			args := "[" + dimsLiteralArgs(keyDims) + "]"

			if len(dims) > 0 {
				args += ", " + dimsLiteralArgs(dims)
			}

			return "OrTypedNilKeyDims(" + args + ")"
		}

		if len(dims) > 0 {
			return "OrTypedNil(" + dimsLiteralArgs(dims) + ")"
		}
	}

	return ""
}

// applyTypedNilContainerBox applies the container accessor to a value bound for an EMPTY-interface slot, unless the
// value provably cannot be nil: a composite literal, a `make`, or a slice of an array, whose backing or store
// already records the lengths. A no-op for every other value shape.
func (v *Visitor) applyTypedNilContainerBox(value ast.Expr, rendered string) string {
	if rendered == "" || value == nil {
		return rendered
	}

	accessor := typedNilContainerAccessorFor(v.getType(value, false))

	// Applied once: a slot reached by two of the boundary's routes keeps the first application.
	if accessor == "" || strings.HasSuffix(rendered, "."+accessor) {
		return rendered
	}

	if v.containerExprNeverRendersNil(value) && !nestedSliceOfArrays(v.getType(value, false)) && chainSigDims(v.getType(value, false)) == "" {
		return rendered
	}

	return parenthesizedOperand(rendered) + "." + accessor
}

// nestedSliceOfArrays reports whether t is an unnamed slice whose array lies under a second container (`[][][2]int`):
// the slices whose creation records no length.
func nestedSliceOfArrays(t types.Type) bool {
	slice, isSlice := types.Unalias(t).(*types.Slice)

	return isSlice && reachesUnnamedArray(slice.Elem()) && len(sliceElemArrayDims(slice)) == 0
}

// containerExprNeverRendersNil reports whether a slice-, map- or channel-typed expression already carries its type: a
// composite literal (even an empty one), a call of the built-in make, a directional channel type's nil conversion, or a
// slice expression over an array or a pointer to one (slicing a nil *[N]T panics before it can yield a nil slice).
func (v *Visitor) containerExprNeverRendersNil(value ast.Expr) bool {
	switch expr := ast.Unparen(value).(type) {
	case *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		if ident, isIdent := ast.Unparen(expr.Fun).(*ast.Ident); isIdent && ident.Name == "make" {
			_, isBuiltin := v.info.Uses[ident].(*types.Builtin)
			return isBuiltin
		}

		// A conversion of nil to a directional channel type renders golib's directional nil channel.
		if isConversion, _ := v.isTypeConversion(expr); isConversion && len(expr.Args) == 1 && chanDirCargoName(v.getType(expr, false)) != "" {
			return v.identIsUniverseNilExpr(ast.Unparen(expr.Args[0]))
		}
	case *ast.SliceExpr:
		operandType := v.getType(expr.X, false)

		if operandType == nil {
			return false
		}

		if pointer, isPointer := operandType.Underlying().(*types.Pointer); isPointer {
			operandType = pointer.Elem()
		}

		_, isArray := operandType.Underlying().(*types.Array)
		return isArray
	}

	return false
}
