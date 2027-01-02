// convExpr.go - Gbtc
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
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"strconv"
	"strings"
)

type KeyValueSource int

const (
	StructSource KeyValueSource = iota
	MapSource
	ArraySource
)

// ExprContext is the common shape of every per-expression conversion context (BasicLitContext,
// LambdaContext, CallExprContext, …). Callers hand convExpr a heterogeneous []ExprContext and the
// generic getExprContext picks out the one entry of the type a given expression kind cares about,
// so an expression deep in a tree can see the intent of the slot it is being emitted into.
//
// getDefault exists so getExprContext can produce a fully-initialized context when the caller
// supplied none of that type. It is declared on the interface — rather than looked up in a table —
// because Go can then call it on a ZERO value of the type parameter, which is the only handle
// getExprContext has before any real context exists.
type ExprContext interface {
	getDefault() StmtContext
}

type CallExprContext struct {
	u8StringArgOK  map[int]bool
	useGoStringArg map[int]bool
	argTypeIsPtr   map[int]bool
	interfaceTypes map[int]types.Type
	// nilArrayTypes carries a pointer-to-ARRAY parameter's type to the argument slot, so a bare
	// `nil` argument keeps the array length `array<E>` erases (arrayDimsNilCargo.go). Sibling of
	// interfaceTypes and populated in the same params walk; empty for every other call.
	nilArrayTypes map[int]types.Type
	// emptyInterfaceArgs marks arguments whose PARAMETER is a real empty interface (`any`):
	// a func-LITERAL argument there is natural-typed by C# (no delegate target), so its Go
	// result type must be stated explicitly or inference picks the arms' literal type
	// (`func(x int) int { return 0 }` inferred Func<nint, int> — Go int32! — collapsing
	// distinct Go func types under reflection; testing/quick's TestFailure #3). See convFuncLit.
	emptyInterfaceArgs map[int]bool
	// anyBoxedPtrArgs marks arguments (and composite-literal elements) whose slot is a real
	// EMPTY interface and whose value is a Go POINTER: the pointer crosses into interface space
	// carrying its type, so a null box renders as the canonical typed nil instead (see
	// typedNilInterfaceBoxing.go). Distinct from argTypeIsPtr, which decides the BOX-vs-value-
	// alias rendering and fires for pointer slots of every kind.
	anyBoxedPtrArgs map[int]bool
	// anyBoxedFuncArgs is the FUNC sibling of anyBoxedPtrArgs, at the same slots and for the same
	// reason: a Go func entering an EMPTY interface is a value WITH a dynamic type, and the managed
	// delegate that represents nil is a bare `null` which carries nothing once boxed. The keyed
	// composite-literal field and `panic`'s value already reach the treatment through their own
	// paths; these are the slots that did not (see typedNilInterfaceBoxing.go).
	//
	// There is no `delete`-on-an-`any`-keyed-map sibling, and that is a property of Go rather than
	// an omission: a func type is not comparable, so hashing one panics at run time
	// ("hash of unhashable type func(int) int") and the slot is unreachable for a func value.
	anyBoxedFuncArgs map[int]bool
	// anyBoxedUnsafePointerArgs is the unsafe.Pointer sibling of the two maps above, at the same
	// slots: unsafe.Pointer is a CLASS in the managed model, so a nil one is a bare `null` that boxes
	// as nothing (typedNilInterfaceBoxing.go's third arm). Marked only for an EXACT unsafe.Pointer —
	// a named type over it renders as its wrapper struct.
	anyBoxedUnsafePointerArgs map[int]bool
	// anyBoxedContainerArgs is the SLICE and MAP sibling, at the same slots: a nil slice or map whose element, key or
	// value reaches an unnamed array has no backing or store to carry the lengths, so it crosses as the interned box
	// that carries them (typedNilInterfaceBoxing.go's container arm, typedNilContainerAccessorFor).
	anyBoxedContainerArgs map[int]bool
	// castArgToNamedAny marks an argument that castArgToType casts to a defined empty interface, `type Any interface{}`: its name says
	// nothing about a constant, which takes Go's default type there as in an `any`.
	castArgToNamedAny map[int]bool
	// anyBoxedStatedArgs marks the values, at the same slots, whose Go type their C# type does not say (statedForInterface).
	anyBoxedStatedArgs map[int]bool
	// anyBoxedTypeParamArgs is the TYPE-PARAMETER sibling of the three maps above, at the same slots: inside a generic
	// body a value of type E may be a nil pointer, func or unsafe.Pointer at run time, so it takes golib's
	// OrTypedNilOf, which decides per type argument (typedNilInterfaceBoxing.go, applyTypedNilTypeParamBox).
	anyBoxedTypeParamArgs map[int]bool
	// corePointerArgTargets maps the arguments that cross between a parameter with one core pointer type and the
	// unnamed pointer it is a set of to their slot's type: a *T into a P slot is `P.FromBox(box)`, a P into a *T slot
	// is the box it holds (pointerIntoUnerasedPointerCore).
	corePointerArgTargets map[int]types.Type
	// genericResultInferredFuncArgs marks func-LITERAL arguments whose DECLARED parameter type
	// is a signature with a type parameter in its RESULT list (`OnceValue[T any](f func() T)`).
	// C# must infer that type argument FROM THE LAMBDA'S RETURN TYPE, so the arms' natural C#
	// type — not the declared Go result — decides it; a body that returns nothing inferable
	// (`panic`, `return nil`) fails outright (CS0411), and one whose natural type merely differs
	// (`return 42` → `Func<int>` where Go says `Func<nint>`) infers the WRONG delegate (CS0029).
	// convFuncLit states the declared result type explicitly for these. A type parameter that
	// appears only in the PARAMETER list (slices.SortFunc's `cmp func(a, b E) int`) is inferred
	// from the lambda's own typed parameters and is deliberately not marked (no churn). A func
	// literal passed eagerly to a go or defer call is marked too: golib's defer/goǃ are the generic
	// callee there, inferring their type parameter from the lambda the same way.
	genericResultInferredFuncArgs map[int]bool
	hasSpreadOperator             bool
	// spreadArgAsSlice routes an append spread operand AS THE SLICE IT IS (no `.ꓸꓸꓸ` span
	// projection) — the slice-shaped-spread arc: golib's ISlice<T>-taking append overloads carry
	// the window with nint lengths end to end, retiring the Span int32 ceiling at the call
	// boundary. Set only by the append builtin's spread classification; strings keep the span
	// route (their spread is a byte projection, not a slice).
	spreadArgAsSlice bool
	// spreadNilSlice is the operand a spread of untyped nil renders as, `f(nil...)` (spreadNilSlice in
	// convExprList.go); empty for any other call.
	spreadNilSlice string
	// appendTypeArgs carries explicit type arguments for the append builtin's emission
	// (`append<S, E>(…)`) — required when the slice-shaped spread's DESTINATION is a constrained
	// type parameter: the S-generic ISlice overload's T is not inferable from the operand, because
	// constraint surfaces do not participate in C# type inference.
	appendTypeArgs string
	keyValueSource KeyValueSource
	keyValueIdent  *ast.Ident
	// keyValueArrayBacked marks a keyed composite that is backed by a C# array/SparseArray (an
	// indexed slice/array literal, `[]T{i: v}`), not a real map. Its indexer takes a Go `int`
	// (nint), so a key whose Go type is a defined integer type must be cast to int (a `num:nint`
	// key like runtime's `lockRank` cannot implicitly narrow to the indexer type otherwise).
	keyValueArrayBacked bool
	// keyValueCompositeType carries the keyed composite's resolved type through to
	// KeyValueContext.compositeType (see that field's note; runtime/metrics CS1739).
	keyValueCompositeType types.Type
	forceMultiLine        bool
	sourceIsRuneArray     bool
	sourceIsTypeParams    bool
	callArgs              []string
	replacementArgs       []string
	castArgToType         map[int]string
	// castArgViaGoString marks a castArgToType argument whose rendering is a C# string expression (a
	// concatenation of string literals): it becomes an @string before the cast to a defined string type.
	castArgViaGoString map[int]bool
	// inlineConstArgs marks a deferred/spawned call's CONSTANT arguments that render inside the
	// thunk's call rather than as eager arguments (goDeferInlineConstArgs).
	inlineConstArgs []bool
	// suffixArgWith appends a member call to the indexed argument's RENDER — the suffix twin of
	// castArgToType's prefix cast, for a wrap that must read left-to-right off the value
	// (`ch.WithDirection(GoChanDir.Recv)`, the channel-direction narrowing at an argument
	// position — see chanDirNarrowedValue).
	suffixArgWith map[int]string
	// wrapArgWithNew wraps the indexed argument in a constructor call (`new slice<E>(arg)`) — the
	// S-where-[]E-expected materialization (see convExprList).
	wrapArgWithNew map[int]string
	// nilSafeDelegateArgs passes the indexed func-value argument to a slot of a DIFFERENT delegate type through the
	// nil-safe delegate copy, whose value is the target delegate's name: the bare delegate-copy constructor would
	// throw for a nil value, where Go passes nil (delegateArgWrap.go's nilSafeDelegateCopy).
	nilSafeDelegateArgs map[int]string
	// tupleSpreadParams is the parameter type each result of a SOLE multi-value argument lands in, `use(pair())`, so
	// convExprList's tuple expansion converts a func result whose type differs from its parameter's, as it converts
	// a written argument (nilSafeDelegateArgs). Nil for every other call.
	tupleSpreadParams []types.Type
	// wrapArgWithLambda re-wraps a FUNC-typed argument (a method group / func value) as a lambda
	// `(p0, p1) => value(p0, p1)` so the enclosing delegate's return/param positions can apply the
	// user-defined implicit conversion a C# method-group conversion won't (a constraint-proxy
	// `func() Point` field assigned `nistec.NewP224Point`, whose ж<P224Point> return needs the
	// proxy — CS0407). The map value is the comma-joined lambda parameter list ("" for niladic).
	wrapArgWithLambda map[int]string
	// proxyLitParamTypes carries, per FUNC-LITERAL argument index, the constraint-proxy C# type
	// each of that literal's own parameters must be DECLARED as (keyed by the literal's parameter
	// index). The sibling above serves a method-group argument at the same delegate position; this
	// serves the literal, which renders its own parameter list and so needs the proxy applied one
	// position further in. See constraintProxyLitTypes.
	proxyLitParamTypes map[int]map[int]string
	// proxyLitResultTypes is the same for the literal's results.
	proxyLitResultTypes map[int]map[int]string
	// cloneArrayArg appends the strongly-typed `.Clone()` to the indexed element — a POSITIONAL
	// composite-literal element that reads an ARRAY value out of existing storage (Go copies the
	// array into the composite's slot; the emitted struct copy would alias its backing — see
	// exprReadsValueNeedingClone). Applied before any interface conversion so an `any`/
	// interface slot boxes the clone. Keyed elements clone in convKeyValueExpr instead.
	cloneArrayArg map[int]bool
	// deferredDecls hoists a func-literal argument's capture declarations out of the call's
	// argument list (where a `var mʗ1 = m;` statement is invalid C#) up to the enclosing
	// statement. Threaded from the statement emitter (visitExprStmt/visitAssignStmt) through
	// convCallExpr → convExprList → the func-literal arg's convFuncLit. Nil when not hoisting.
	deferredDecls *strings.Builder
	// refLoweredTempArgs marks defer/go lambda-form positions whose callee parameter is ж-box
	// ref-LOWERED (A2, the boxed carve-out): the eager argument stays boxed, and the lambda
	// body's `ᴛN` marker renders as `ref ᴛN.DerefOrNull()` so the thunk derives the ref at
	// invoke time (see convExprList).
	refLoweredTempArgs map[int]bool
	// multiValueSpreadArity is the result count of a deferred/spawned call's SOLE argument when
	// that argument is a MULTI-VALUE call spreading into the callee's parameter list
	// (`defer f(g())`, g returning two results); 0 for every other shape. C# has no splat, so the
	// tuple itself is the eager argument the rung captures at defer/go time — Go's rule — and the
	// thunk's `ᴛ1` marker renders component-wise (`f(ᴛ1.Item1, ᴛ1.Item2)`) to spread it when the
	// call actually runs. Set by convCallExpr from multiValueSpreadArity; read in convExprList.
	multiValueSpreadArity int
}

func DefaultCallExprContext() *CallExprContext {
	return &CallExprContext{
		u8StringArgOK:       make(map[int]bool),
		useGoStringArg:      make(map[int]bool),
		argTypeIsPtr:        make(map[int]bool),
		anyBoxedPtrArgs:     make(map[int]bool),
		anyBoxedFuncArgs:    make(map[int]bool),
		interfaceTypes:      make(map[int]types.Type),
		nilArrayTypes:       make(map[int]types.Type),
		hasSpreadOperator:   false,
		keyValueSource:      StructSource,
		keyValueIdent:       nil,
		keyValueArrayBacked: false,
		forceMultiLine:      false,
		sourceIsRuneArray:   false,
		sourceIsTypeParams:  false,
		callArgs:            nil,
		replacementArgs:     nil,
		castArgToType:       nil,
		deferredDecls:       nil,
	}
}

// markAnyBoxedUnsafePointerArg marks slot i for the typed-nil boundary's unsafe.Pointer arm (see
// anyBoxedUnsafePointerArgs). The map is created on first use: reading a nil map is safe, and the
// arm is rare, so no context pays for it until one of its slots does.
func (c *CallExprContext) markAnyBoxedUnsafePointerArg(i int) {
	if c.anyBoxedUnsafePointerArgs == nil {
		c.anyBoxedUnsafePointerArgs = make(map[int]bool)
	}

	c.anyBoxedUnsafePointerArgs[i] = true
}

// markAnyBoxedStatedArg marks slot i for statedForInterface (see anyBoxedStatedArgs), creating the map on first use.
func (c *CallExprContext) markAnyBoxedStatedArg(i int) {
	if c.anyBoxedStatedArgs == nil {
		c.anyBoxedStatedArgs = make(map[int]bool)
	}

	c.anyBoxedStatedArgs[i] = true
}

// markAnyBoxedContainerArg marks slot i for the typed-nil boundary's container arm (see anyBoxedContainerArgs),
// created on first use as the unsafe.Pointer marker is.
func (c *CallExprContext) markAnyBoxedContainerArg(i int) {
	if c.anyBoxedContainerArgs == nil {
		c.anyBoxedContainerArgs = make(map[int]bool)
	}

	c.anyBoxedContainerArgs[i] = true
}

// markAnyBoxedTypeParamArg marks slot i for the typed-nil boundary's type-parameter arm (see anyBoxedTypeParamArgs),
// created on first use as the unsafe.Pointer marker is.
func (c *CallExprContext) markAnyBoxedTypeParamArg(i int) {
	if c.anyBoxedTypeParamArgs == nil {
		c.anyBoxedTypeParamArgs = make(map[int]bool)
	}

	c.anyBoxedTypeParamArgs[i] = true
}

// getDefault is what makes *CallExprContext satisfy ExprContext, and that conformance is
// load-bearing even though nothing calls this method: convExprList builds
// `[]ExprContext{basicLitContext, identContext, keyValueContext, lambdaContext, callContext}`, and
// the call context could not go into that slice without it. Dead-code analyzers cannot see
// interface satisfaction as a use, so they flag this — keep it.
//
// Unlike its ten siblings it is never reached THROUGH the dispatcher: no code instantiates
// getExprContext[CallExprContext], because callers that want the call context already hold it as a
// typed *CallExprContext parameter. (It could not work that way either — getExprContext calls
// getDefault on a zero value, and the zero *CallExprContext is nil, which this value receiver
// would dereference.) The body still returns a real default so the method is honest rather than a
// panic waiting to happen.
func (c CallExprContext) getDefault() StmtContext {
	return DefaultCallExprContext()
}

type BasicLitContext struct {
	u8StringOK        bool
	sourceIsRuneArray bool
	castToGoString    bool

	// spanTargetUnsupported marks a slot that cannot accept a bare `ReadOnlySpan<byte>` value —
	// an `any`/interface (object) position, a ValueTuple element, an attribute argument, panic's
	// object parameter. It is the signal convBinaryExpr uses to suppress the `u8` form inside a
	// string CONCATENATION, whose RESULT lands in that slot: two u8 literal operands fold to a
	// single span (C# folds utf8 literal constants), which then has no boxing conversion to
	// object — `print("\n" + "\t")` in runtime's newstack diagnostics is CS1503.
	//
	// It is deliberately INDEPENDENT of u8StringOK rather than derived from it, and every site
	// that renders a literal into a span-hostile slot must set it explicitly. The two answer
	// different questions — the literal flags say how a STANDALONE literal renders, this says
	// whether the slot tolerates a span — and deriving one from the other couples them wrongly:
	// flipping a site's literal rendering to the combined `(@string)"…"u8` form (which those slots
	// DO accept, since the cast makes it an @string) would silently re-enable u8 inside that site's
	// concatenations and break the build.
	spanTargetUnsupported bool
}

func DefaultBasicLitContext() BasicLitContext {
	return BasicLitContext{
		u8StringOK:            true,
		sourceIsRuneArray:     false,
		castToGoString:        false,
		spanTargetUnsupported: false,
	}
}

// plainBasicLitContext renders a string literal as the bare C# literal: no `u8`, no `(@string)` cast.
func plainBasicLitContext() BasicLitContext {
	context := DefaultBasicLitContext()
	context.u8StringOK = false

	return context
}

func (c BasicLitContext) getDefault() StmtContext {
	return DefaultBasicLitContext()
}

type ArrayTypeContext struct {
	compositeInitializer bool
	indexedInitializer   bool
	maxLength            int

	// maxLengthElemFactory is the element-construction expression the `array<T>(maxLength)` render
	// must ALSO pass — non-empty only when the element's own zero value has to be constructed
	// (arrayElemFactory: another unnamed fixed array, or a struct needing its constructor). A
	// constant-INDEXED fixed-array literal (`[4][3]uint8{1: {…}}`) fills every unset index with
	// `default(T)`, which for those element types is not usable storage, so the gaps came out
	// zero-LENGTH — the same defect the positional padding carries a factory for, reached by the
	// indexed route. Empty for every other element type, so the plain `(N)` render is unchanged.
	maxLengthElemFactory string
}

func DefaultArrayTypeContext() ArrayTypeContext {
	return ArrayTypeContext{
		compositeInitializer: false,
		indexedInitializer:   false,
		maxLength:            0,
		maxLengthElemFactory: "",
	}
}

// lengthArgs renders the constructor arguments an `array<T>(…)` render owes for this context: the
// maximum length, plus the element factory when one is owed. Shared by the three sites that emit
// that form (the unnamed render in convArrayType, the aliased one in convCompositeLit, and the
// named-array wrapper's), so a factory can never reach one of them and be missed by the others.
func (c ArrayTypeContext) lengthArgs() string {
	return arrayLengthArgs(strconv.Itoa(c.maxLength), c.maxLengthElemFactory)
}

func (c ArrayTypeContext) getDefault() StmtContext {
	return DefaultArrayTypeContext()
}

type LambdaContext struct {
	isAssignment  bool
	isCallExpr    bool
	renderParams  bool
	isPointerCast bool
	// inferredDelegate marks the right side of a `:=`: C# types the variable from the lambda, so the lambda states
	// what its arms would hide (see funcLitHidesInterfaceResult).
	inferredDelegate bool
	// untypedInterfaceTarget marks a func literal converted into an `any` parameter slot: it is
	// natural-typed by C# (no delegate target type), so convFuncLit states its Go result type
	// explicitly (see CallExprContext.emptyInterfaceArgs).
	untypedInterfaceTarget bool
	// genericResultInferenceTarget marks a func literal whose result type a generic callee's
	// type argument is inferred FROM (see CallExprContext.genericResultInferredFuncArgs).
	genericResultInferenceTarget bool
	deferredDecls                *strings.Builder
	callArgs                     []string
	// inlineConstArgs marks which of a deferred/spawned call's arguments are constants that render
	// inside the thunk's call (goDeferInlineConstArgs); their callArgs entries stay empty.
	inlineConstArgs []bool
	// isIIFE marks an immediately-invoked, no-argument function literal — emitted as a
	// `func((defer, recover) => body)` execution-context call so it runs with its OWN
	// defer/recover scope (a bare C# lambda cannot be invoked directly, and an inner defer
	// must not bind to the enclosing function's wrapper). See convCallExpr / convFuncLit.
	isIIFE bool
	// iifeTyped marks an IIFE spelled through golib's `func(…)` ladder: its lambda states its result type
	// and parameter types (`nint (nint a) => …`), since there is no delegate cast to supply them.
	iifeTyped bool
	// deferOrGoCall marks a call that is the target of a defer/go statement. Such a
	// `defer func(){…}()` / `go func(){…}()` literal must NOT be treated as an IIFE — the
	// deferred/goroutine body is inlined by visitDeferStmt/visitGoStmt.
	deferOrGoCall bool
	// deferCall marks specifically a defer-statement target. A deferred closure's recover()
	// recovers the *enclosing* function (which is itself wrapped, since it contains the defer
	// statement), so the closure must NOT get its own func() execution context. (A goroutine or
	// assigned closure is independent and does get one when it uses defer/recover.)
	deferCall bool
	// suppressGenericTypeArgs tells convSelectorExpr NOT to append a generic function's inferred
	// type arguments (the method-group-value path). Set when the selector is the BASE (X) of an
	// explicit-instantiation IndexExpr (`pkg.Func[T]`): convIndexExpr renders the `<T>` itself, so
	// convSelectorExpr appending them too produced `pkg.Func<T><T>` (CS1525/CS0119/CS8124 across
	// encoding/gob/xml/asn1/json, text/template, debug/*, unique).
	suppressGenericTypeArgs bool
	// localFuncName, when non-empty, emits the literal as a C# LOCAL FUNCTION of that name —
	// `<result> <name>(<params>) { … }` — instead of a lambda bound to a variable. A lambda that
	// captures anything costs a display-class allocation PLUS a delegate allocation every time it
	// is evaluated; a local function that is only ever CALLED captures through a by-ref struct
	// closure and allocates nothing. Set by visitAssignStmt for the `name := func(…){…}` shape
	// whose variable is only ever called (see localFunctionDefine).
	localFuncName string
	// pullName, when non-empty, emits a qualifying iterator literal as a C# iterator local function of that name
	// (pullIterator.go).
	pullName string
	// proxyParamTypes, keyed by the literal's own parameter index, names the constraint-proxy C#
	// type that parameter must be DECLARED as — set for a func LITERAL argument of a generic call
	// whose type argument resolved to a proxy. convFuncLit declares those parameters at the proxy
	// under synthesized names and opens the body with the natural-typed alias. See
	// constraintProxyLitTypes.
	proxyParamTypes map[int]string
	// proxyResultTypes names, by result index, the constraint proxy a result type the literal states must be.
	proxyResultTypes map[int]string
}

func DefaultLambdaContext() LambdaContext {
	return LambdaContext{
		isAssignment:  false,
		isCallExpr:    false,
		renderParams:  false,
		isPointerCast: false,
		deferredDecls: nil,
		callArgs:      nil,
		isIIFE:        false,
	}
}

func (c LambdaContext) getDefault() StmtContext {
	return DefaultLambdaContext()
}

type UnaryExprContext struct {
	isTupleResult bool

	// deferredDecls threads the enclosing statement's hoist target through `&composite`
	// operands so a func-literal FIELD value's capture decls hoist (elf file.go's
	// `&readSeekerFromReader{reset: func() {…}}` in return position, CS1003 ×6).
	deferredDecls *strings.Builder
}

func DefaultUnaryExprContext() UnaryExprContext {
	return UnaryExprContext{
		isTupleResult: false,
	}
}

func (c UnaryExprContext) getDefault() StmtContext {
	return DefaultUnaryExprContext()
}

type IndexExprContext struct {
	// isTupleResult marks a map index used in comma-ok form (`v, ok := m[k]`), so it is
	// emitted via golib's two-value indexer `m[key, ꟷ]` (returning `(value, present)`).
	isTupleResult bool
	// isAssignmentTarget marks an index expression that IS the assignment LHS
	// (`req.Header[k] = vv`): its BASE converts in assignment context, so a pointer
	// auto-deref takes the writable `.Value` path. The read form `(~req).Header[k] = vv`
	// indexer-sets a map-wrapper FIELD of an rvalue struct copy (CS0131, net/http client's
	// redirect loop). Distinct from LambdaContext.isAssignment, which also rides along RHS
	// conversions of an assignment statement — index READS there must keep the deref form.
	isAssignmentTarget bool
	// commaOkTarget is what a comma-ok read's value is stored in, nil where the caller does not say, and
	// commaOkInPlace that the statement copies the value into that target itself. See commaOkValueCopy.
	commaOkTarget  ast.Expr
	commaOkInPlace bool
	// takeContainer names the indexed container, as rendered, by a temporary that holds it, nil where it is read in place.
	takeContainer func(container string) string
}

func DefaultIndexExprContext() IndexExprContext {
	return IndexExprContext{
		isTupleResult:      false,
		isAssignmentTarget: false,
	}
}

func (c IndexExprContext) getDefault() StmtContext {
	return DefaultIndexExprContext()
}

type IdentContext struct {
	// nilArrayTarget is the STATIC target type of a bare `nil` whose destination is an undefined
	// pointer to an array. `*[3]int` renders as `ж<array<nint>>` and `array<E>` cannot hold the 3,
	// so the length rides the value (arrayDimsNilCargo.go) -- and it can only be attached where the
	// target is still known, which is the position, not convIdent. Nil for every other expression.
	nilArrayTarget types.Type

	// isField marks a FIELD selection (vs a method/function name) — fields skip the
	// function-name Main→ΔMain special (see convIdent's isMethod arm).
	isField bool

	isPointer bool
	isType    bool
	isMethod  bool
	// suppressGenericTypeArgs tells convIdent NOT to append a generic function's inferred
	// instantiation to a bare function reference. Two callers set it, for the two reasons the
	// append would be wrong: a call's CALLEE (`Reverse(s)`), whose type arguments convCallExpr
	// owns and emits only where C# cannot infer — appending here as well would write every
	// generic call in the corpus out longhand; and the BASE of an explicit instantiation
	// (`Equal[Slice]`), where convIndexExpr/convIndexListExpr append the list themselves and a
	// second copy would emit `Equal<Slice, E><Slice>`. Twin of the LambdaContext field of the
	// same name, which gates the identical selector-form path in convSelectorExpr.
	suppressGenericTypeArgs bool
	ident                   *ast.Ident
	// fieldCollidesWithType marks a struct-field selector whose name equals its enclosing
	// struct's type name. C# forbids a member sharing the enclosing type's name (CS0542), so
	// the field is emitted with the disambiguation marker (matching its renamed declaration).
	fieldCollidesWithType bool
}

func DefaultIdentContext() IdentContext {
	return IdentContext{
		isPointer:               false,
		isType:                  false,
		isMethod:                false,
		suppressGenericTypeArgs: false,
		ident:                   nil,
		fieldCollidesWithType:   false,
	}
}

func (c IdentContext) getDefault() StmtContext {
	return DefaultIdentContext()
}

type KeyValueContext struct {
	// deferredDecls threads the enclosing statement's hoist target into a KEYED composite
	// VALUE's conversion — a func-literal field value with captures otherwise dumps its
	// snapshot decls INLINE in the argument list (elf file.go's readSeekerFromReader{reset:
	// func() {…zrd…}}, CS1003 syntax cascade ×6).
	deferredDecls *strings.Builder

	source      KeyValueSource
	ident       *ast.Ident
	arrayBacked bool

	// compositeType carries the keyed composite literal's resolved type so a struct-field key
	// can detect the field-named-like-its-own-type collision (the declaration applies
	// typeCollidingFieldName; the keyed ctor argument must match — runtime/metrics CS1739).
	compositeType types.Type
}

func DefaultKeyValueContext() KeyValueContext {
	return KeyValueContext{
		source:      StructSource,
		ident:       nil,
		arrayBacked: false,
	}
}

func (c KeyValueContext) getDefault() StmtContext {
	return DefaultKeyValueContext()
}

// Handles pattern match expressions, e.g.: "x is 1 or > 3"
type PatternMatchExprContext struct {
	usePattenMatch bool
	declareIsExpr  bool
}

func DefaultPatternMatchExprContext() PatternMatchExprContext {
	return PatternMatchExprContext{
		usePattenMatch: false,
		declareIsExpr:  false,
	}
}

func (c PatternMatchExprContext) getDefault() StmtContext {
	return DefaultPatternMatchExprContext()
}

type StarExprContext struct {
	inParenExpr bool
	inLhsAssign bool
}

func DefaultStarExprContext() StarExprContext {
	return StarExprContext{
		inParenExpr: false,
		inLhsAssign: false,
	}
}

func (c StarExprContext) getDefault() StmtContext {
	return DefaultStarExprContext()
}

func getExprContext[TContext ExprContext](contexts []ExprContext) TContext {
	var zeroValue TContext

	if len(contexts) == 0 {
		return zeroValue.getDefault().(TContext)
	}

	for _, context := range contexts {
		if context != nil {
			if targetContext, ok := context.(TContext); ok {
				return targetContext
			}
		}
	}

	return zeroValue.getDefault().(TContext)
}

func (v *Visitor) convExpr(expr ast.Expr, contexts []ExprContext) string {
	// A bidirectional channel filling a directional literal slot or send operand takes the direction
	// re-stamp (markChanDirNarrowSlots), around whatever renders it, a hoisted temp included.
	if narrowed, marked := v.chanDirNarrowedSlot(expr, contexts); marked {
		return narrowed
	}

	// Several values, one of which moves between a type parameter and its func type (makeFuncTypeParamConversionsExplicit).
	if sources := funcTypeParamTuples[expr]; sources != nil {
		return v.convFuncTypeParamTuple(expr, sources, contexts)
	}

	// A slice filling a slot of a type parameter with that core type is wrapped in it (markSliceIntoTypeParamSlots).
	if wrapped, marked := v.sliceIntoTypeParamSlot(expr, contexts); marked {
		return wrapped
	}

	// A struct moving between another package's named type and a third one's unnamed type (markForeignStructMove).
	if moved, marked := v.foreignStructMoveSlot(expr, contexts); marked {
		return moved
	}

	// A constant that is zero in Go and minus zero in C#, `float32(0) * -1.5` (literalFloatConstFold.go).
	if folded := v.foldedSignedZeroConst(expr); folded != "" {
		return folded
	}

	// A call or receive the statement hoisted into its prelude reads its temp here (operandOrder.go).
	if name, hoisted := v.operandTemps[expr]; hoisted {
		return name
	}

	// A value of a defined array type stored into an inline array goes in as the array it is defined over (inlineArrayNamed.go).
	if stored, marked := v.inlineArrayStoredValue(expr, contexts); marked {
		return stored
	}

	// An array field another package lays out inline, read as a value: its array<T> copy (inlineArrayValueRead.go).
	if array, isValue := v.inlineArrayValueRead(expr); isValue {
		return v.inlineArrayBoxCopy(v.convExprCore(expr, contexts), v.info.TypeOf(expr), array)
	}

	// Go gives an untyped constant the type of the numeric TYPE PARAMETER it meets -- `return 1` in a func
	// returning T, `var x T = 1 << n`, an argument for a T parameter, a []T element, the left operand of a
	// shift typed T -- and C# has no implicit conversion from a numeric literal to a type parameter (CS0029,
	// or CS0030 for a cast). So the outermost such constant is materialized once through golib's
	// ConvertToType<T>, the same helper a `T(x)` conversion takes, and the constant inside renders as it
	// always has: `ConvertToType<T>(1 << 3)`. A set that mixes integer and float kinds, or holds only floats,
	// takes it too (`v * 3` with T ~int32 | ~float64 is `v * builtin.ConvertToType<T>(3)`). A constant
	// EXPRESSION goes in folded, `v + 1<<40` as `v + builtin.ConvertToType<T>(1099511627776L)`, since C#
	// would compute it in int (typeParamConstText).
	if tp := v.typeParamConstType(expr); tp != nil && !v.renderingTypeParamConst {
		v.renderingTypeParamConst = true
		inner := v.convExprCore(expr, contexts)
		v.renderingTypeParamConst = false

		// A string constant typed as a `~string` parameter (`return "k"`, `t == "on"`) takes golib's
		// StringToType<T>, the string counterpart: an overload of ConvertToType would compete with the numeric
		// ones, since @string converts implicitly from rune.
		if typeParamIsString(tp) {
			return fmt.Sprintf("builtin.StringToType<%s>(%s)", v.getCSharpTypeName(tp), stripOuterParens(inner))
		}

		text := v.typeParamConstText(expr, stripOuterParens(inner))

		// A float32 instance of the type parameter takes Go's float32 rounding of the exact constant, which can
		// differ from the float32 rounding of its double: 1 + 2^-24 + 2^-60 rounds to the float32 tie 1 + 2^-24
		// as a double, and then to 1, where Go's single rounding gives 1 + 2^-23. Only there does the call carry
		// the float32 value too, for golib's two-value ConvertToType to hand a float32-kind T.
		// The two parts of a complex constant round the same way for a complex64 instance.
		if f32Text, differs := float32OnceRoundedText(v.info.Types[expr].Value); differs && typeParamHoldsFloat32(tp) {
			return fmt.Sprintf("builtin.ConvertToType<%s>(%s, %s)", v.getCSharpTypeName(tp), text, f32Text)
		}

		return fmt.Sprintf("builtin.ConvertToType<%s>(%s)", v.getCSharpTypeName(tp), text)
	}

	if lit := v.float32ConstRefLiteral(expr); lit != "" {
		return lit
	}

	// A constant with a step that C# does not compute as Go does (constStepOutOfReach.go).
	if folded := v.foldedStepOutOfReach(expr); folded != "" {
		return folded
	}

	// A complex constant in a real slot, and a named float constant in a complex one (constSlotKind.go).
	if text := v.constSlotKindText(expr); text != "" {
		return text
	}

	return v.boolTypeParamText(expr, v.convExprCore(expr, contexts))
}

// float32ConstRefLiteral renders a constant expression that names an untyped constant, in a float32-kind slot
// (`float32(c)`, `var f float32 = -c`, a float32 argument or operand), as Go's float32 value, the exact constant
// rounded once, where the emitted C# would land elsewhere. An UntypedFloat holds the constant's double and the slot
// rounds that again: tie = 1 + 2^-24 + 2^-60 is the float32 tie 1 + 2^-24 as a double, which rounds to even, 1, where
// Go gives 1 + 2^-23. The emitted value is steppedEmittedValue's double rounded to float32; the literal is taken where
// it differs from Go's, or where the emission is not modelled (a constant past 64 bits, a GoBigConst). A bare untyped
// INTEGER constant within 64 bits converts from its long once, as Go does, and keeps its form, as does every
// expression whose emission already gives Go's value; "" is returned for those. A named float32 type keeps its type
// with a cast.
func (v *Visitor) float32ConstRefLiteral(expr ast.Expr) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Type == nil || tv.Value == nil || (tv.Value.Kind() != constant.Int && tv.Value.Kind() != constant.Float) {
		return ""
	}

	if basic, ok := tv.Type.Underlying().(*types.Basic); !ok || basic.Kind() != types.Float32 {
		return ""
	}

	if !v.containsUntypedNamedConstRef(expr) {
		return ""
	}

	// go/types records a typed float32 constant already rounded to float32: Go's value.
	goValue, _ := constant.Float32Val(constant.ToFloat(tv.Value))

	if v.isNamedConstRef(expr) {
		if basic, ok := v.namedConstRefType(expr).(*types.Basic); ok && (basic.Kind() == types.UntypedInt || basic.Kind() == types.UntypedRune) {
			if _, fits := constant.Int64Val(constant.ToInt(tv.Value)); fits {
				return ""
			}
		}
	}

	// A conversion to float32 is left to its argument, which go/types types float32 too and which meets this hook in
	// turn: `float32(MaxFloat32)` keeps its form where its double already rounds to Go's float32, and
	// `float32(tie)` is `(float32)/* tie */ 1.0000001F`.
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok && len(call.Args) == 1 {
		if isConversion, _ := v.isTypeConversion(call); isConversion {
			return ""
		}
	}

	if stepped, ok := v.steppedEmittedValue(expr); ok && float32(stepped) == goValue {
		return ""
	}

	lit := fmt.Sprintf("/* %s */ %sF", strings.TrimSpace(v.getPrintedNode(expr)), strconv.FormatFloat(float64(goValue), 'g', -1, 32))

	if _, isNamed := types.Unalias(tv.Type).(*types.Named); isNamed {
		return fmt.Sprintf("((%s)(%s))", convertToCSTypeName(v.getAliasQualifiedTypeName(tv.Type, false)), lit)
	}

	return lit
}

// typeParamConstType reports the numeric type parameter Go types a constant expression as, or nil: the
// condition under which convExpr materializes it through ConvertToType<T>.
func (v *Visitor) typeParamConstType(expr ast.Expr) *types.TypeParam {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil || tv.Type == nil {
		return nil
	}

	if tp, ok := types.Unalias(tv.Type).(*types.TypeParam); ok && (typeParamIsNumeric(tp) || typeParamIsString(tp)) {
		return tp
	}

	return nil
}

// typeParamConstText renders the inside of the ConvertToType<T> that materializes a constant as a numeric
// type parameter. A literal and a named constant keep their own rendering (`3`, `3000000000`, `0.5D`, `five`):
// C# gives each its exact value, and golib's long, ulong and double overloads take any of them. So does an
// operator form whose value fits int32 (`1 << 3`), since a subtree whose own value leaves int32 is untyped and
// overflowingConstLiteral has already folded it (`1099511627776L >> 20`). Any other operator form is FOLDED to
// the exact value Go computes, because C# would evaluate it in its own int arithmetic: `1<<40` masks its shift
// count to 5 bits and reads 256, `1<<31` reads -2147483648, and `1<<64` reads 1. A float operator form folds
// too, even inside int32. The fold carries the suffix that picks golib's overload: L or UL past int32, and D
// for a value that is not an integer or that fits no 64-bit integer,
// and a fold that swallows a named constant keeps its source as a comment, as the other constant folds do
// (floatContextConstLiteral).
//
// A constant with an imaginary part, which only a set of complex types holds, always goes in as its exact value
// (`2D.i()`, `1D + 2D.i()`), whatever form it was written in: C# computes a mixed real and complex expression with
// other signs of zero than Go's exact constant (complexConstLiteral), and a named one is an UntypedComplex, which
// converts implicitly to long and would bind that overload. One written with a zero imaginary part (`1 + 0i`) is the
// real number it equals.
func (v *Visitor) typeParamConstText(expr ast.Expr, rendered string) string {
	tv, ok := v.info.Types[expr]

	if !ok || tv.Value == nil {
		return rendered
	}

	var text string
	fitsInt32 := false

	value := tv.Value
	complexForm := value.Kind() == constant.Complex

	if complexForm {
		if constant.Sign(constant.Imag(value)) != 0 {
			complexText, representable := exactComplexConstString(value, false)

			if !representable {
				return rendered
			}

			return v.withFoldedConstSource(expr, complexText)
		}

		value = constant.Real(value)
	}

	// A float-kind value with no fraction (`1 << 40 * 1.5`, which a set holding an integer requires) renders
	// as the integer it is. It is not exact in C# even inside int32: a double computes (0.1 + 0.2) * 10 as
	// 3.0000000000000004 where Go's constant is 3, so only an INTEGER form inside int32 keeps its source.
	floatForm := value.Kind() == constant.Float

	if floatForm {
		if integral := constant.ToInt(value); integral.Kind() == constant.Int {
			value = integral
		}
	}

	switch value.Kind() {
	case constant.Int:
		if i, exact := constant.Int64Val(value); exact {
			inInt32 := i >= math.MinInt32 && i <= math.MaxInt32
			fitsInt32 = inInt32 && !floatForm && !complexForm

			if inInt32 {
				text = strconv.FormatInt(i, 10)
			} else {
				text = strconv.FormatInt(i, 10) + "L"
			}
		} else if u, exact := constant.Uint64Val(value); exact {
			text = strconv.FormatUint(u, 10) + "UL"
		} else if f, _ := constant.Float64Val(value); !math.IsInf(f, 0) {
			// Past 64 bits only a float set holds the value (`v / (1 << 64)`), and C# would read the shift as
			// `1 << 0`. It goes in as a double, with its exact digits, as plain float code folds it.
			text = value.ExactString() + "D"
		}
	case constant.Float:
		if f, _ := constant.Float64Val(value); !math.IsInf(f, 0) {
			text = strconv.FormatFloat(f, 'g', -1, 64) + "D"
		}
	}

	// A literal or named constant keeps its form only where some golib overload holds its value: past 64 bits
	// neither a C# integer literal (CS1021) nor a GoBigConst reference converts, so such a value goes in folded
	// as the double the text above spells, whatever form it was written in.
	beyond64 := false

	if value.Kind() == constant.Int {
		_, fitsInt64 := constant.Int64Val(value)
		_, fitsUint64 := constant.Uint64Val(value)
		beyond64 = !fitsInt64 && !fitsUint64
	}

	// A named UNTYPED FLOAT constant renders as golib's UntypedFloat, which converts implicitly to long as well as to
	// double, and C# overload resolution prefers ConvertToType<T>(long) for it: `const h = 0.5` materialized as a
	// float64 T read 0. A named untyped INTEGER constant past int64 binds the same long overload with its bit pattern,
	// which converts signed: `const ubig = 1<<63 + 1<<39 + 1` read negative at a float64 T. Such a reference goes in
	// folded, as the double or the UL literal it is.
	namedUntypedMisbinds := false

	if basic, ok := v.namedConstRefType(expr).(*types.Basic); ok {
		switch basic.Kind() {
		case types.UntypedFloat:
			namedUntypedMisbinds = true
		case types.UntypedInt, types.UntypedRune:
			if value.Kind() == constant.Int {
				_, fitsInt64 := constant.Int64Val(value)
				namedUntypedMisbinds = !fitsInt64
			}
		}
	}

	keepsForm := fitsInt32 || !beyond64 && !complexForm && (isBareNumericLiteral(expr) || v.isNamedConstRef(expr) && !namedUntypedMisbinds)

	if text == "" || keepsForm {
		return rendered
	}

	return v.withFoldedConstSource(expr, text)
}

// withFoldedConstSource is a folded constant's text, led by its Go source as a comment where the fold swallows the name
// of a constant.
func (v *Visitor) withFoldedConstSource(expr ast.Expr, text string) string {
	if v.containsUntypedNamedConstRef(expr) {
		return fmt.Sprintf("/* %s */ %s", strings.TrimSpace(v.getPrintedNode(expr)), text)
	}

	return text
}

// float32OnceRoundedText renders Go's float32 value of a constant, or its complex64 value where it has an imaginary
// part, each part the exact value rounded once, and reports whether any part differs from the float32 rounding of its
// float64 value.
func float32OnceRoundedText(val constant.Value) (string, bool) {
	if val != nil && val.Kind() == constant.Complex {
		if constant.Sign(constant.Imag(val)) != 0 {
			_, realDiffers := float32OnceRounded(constant.Real(val))
			_, imagDiffers := float32OnceRounded(constant.Imag(val))
			text, representable := exactComplexConstString(val, true)

			return text, representable && (realDiffers || imagDiffers)
		}

		val = constant.Real(val)
	}

	f32, differs := float32OnceRounded(val)

	return strconv.FormatFloat(float64(f32), 'g', -1, 32) + "F", differs
}

// float32OnceRounded returns Go's float32 value for a numeric constant, the exact value rounded once, and reports
// whether it differs from the float32 rounding of the constant's float64 value (a double rounding).
func float32OnceRounded(val constant.Value) (float32, bool) {
	if val == nil || (val.Kind() != constant.Int && val.Kind() != constant.Float) {
		return 0, false
	}

	exact32, _ := constant.Float32Val(constant.ToFloat(val))
	f64, _ := constant.Float64Val(constant.ToFloat(val))

	return exact32, float32(f64) != exact32
}

// typeParamHoldsFloat32 reports whether a type parameter's type set holds a type that rounds to float32: float32 itself
// or a type defined over it (`~float32`), or complex64, whose two parts are float32.
func typeParamHoldsFloat32(tp *types.TypeParam) bool {
	return typeSetHoldsFloat32(tp.Constraint(), map[types.Type]bool{})
}

func typeSetHoldsFloat32(t types.Type, seen map[types.Type]bool) bool {
	if t == nil || seen[t] {
		return false
	}

	seen[t] = true

	switch u := t.Underlying().(type) {
	case *types.Interface:
		for i := range u.NumEmbeddeds() {
			if typeSetHoldsFloat32(u.EmbeddedType(i), seen) {
				return true
			}
		}
	case *types.Union:
		for i := range u.Len() {
			if typeSetHoldsFloat32(u.Term(i).Type(), seen) {
				return true
			}
		}
	case *types.Basic:
		return u.Kind() == types.Float32 || u.Kind() == types.Complex64
	}

	return false
}

// isBareNumericLiteral reports whether expr is an integer or float literal, signed or parenthesized.
func isBareNumericLiteral(expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return e.Kind == token.INT || e.Kind == token.FLOAT
	case *ast.UnaryExpr:
		return (e.Op == token.SUB || e.Op == token.ADD) && isBareNumericLiteral(e.X)
	}

	return false
}

// isNamedConstRef reports whether expr names a constant, `five` or `pkg.Five`.
func (v *Visitor) isNamedConstRef(expr ast.Expr) bool {
	var ident *ast.Ident

	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		ident = e
	case *ast.SelectorExpr:
		ident = e.Sel
	default:
		return false
	}

	_, isConst := v.info.ObjectOf(ident).(*types.Const)

	return isConst
}

// namedConstRefType answers the declared type of the constant a named constant reference names (UntypedFloat for
// `const c = 0.5`, not the type the reference takes in its slot), or nil when expr names none.
func (v *Visitor) namedConstRefType(expr ast.Expr) types.Type {
	var ident *ast.Ident

	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		ident = e
	case *ast.SelectorExpr:
		ident = e.Sel
	default:
		return nil
	}

	if constObj, ok := v.info.ObjectOf(ident).(*types.Const); ok {
		return constObj.Type()
	}

	return nil
}

// convExprCore is convExpr without the type-parameter constant materialization.
func (v *Visitor) convExprCore(expr ast.Expr, contexts []ExprContext) string {
	switch exprType := expr.(type) {
	case *ast.ArrayType:
		context := getExprContext[ArrayTypeContext](contexts)
		return v.convArrayType(exprType, context)
	case *ast.BasicLit:
		// Tier C: a string literal the whole-package hoist pre-pass resolved to a package-scoped
		// `static readonly` field renders as that field's NAME — a pure substitution, since the
		// pre-pass already proved the slot accepts an @string (or, pre-boxed, an object). Every
		// other literal renders exactly as it always has. See hoistedLiteralOperations.go.
		if name := hoistedLiteralName(exprType); name != "" {
			return name
		}

		// A plain-mode literal whose slot takes neither the bare C# literal nor a field renders the cached
		// cast, `(@string)"…"`: one conversion per literal, and the C# type fixed at @string.
		if isCastStringLiteral(exprType) {
			return "(@string)" + v.convBasicLit(exprType, plainBasicLitContext())
		}

		context := getExprContext[BasicLitContext](contexts)

		// A PLAIN literal (the pre-pass proved its slot is typed exactly `string`) renders as the
		// bare C# literal, `"hello"`; golib's implicit @string(string) shares one conversion per
		// literal. See hoistedLiteralOperations.go.
		if isPlainStringLiteral(exprType) {
			context = plainBasicLitContext()
		}

		// A plain-mode go/defer argument claims no field (goDeferConstArgs.go). Moved into the thunk's
		// call it takes an ordinary argument's form; kept as an eager argument it is the at-site
		// `(@string)"…"`, so the capture list infers @string, Go's own type for the literal.
		if plainIfInlined, ok := goDeferArgLiteral(exprType); ok {
			if !v.renderingInlinedGoDeferArg {
				return "(@string)" + v.convBasicLit(exprType, plainBasicLitContext())
			}

			if plainIfInlined {
				context = plainBasicLitContext()
			}
		}

		return v.convBasicLit(exprType, context)
	case *ast.BinaryExpr:
		context := getExprContext[PatternMatchExprContext](contexts)
		litContext := getExprContext[BasicLitContext](contexts)
		return v.convBinaryExpr(exprType, context, litContext)
	case *ast.CallExpr:
		context := getExprContext[LambdaContext](contexts)
		return v.convCallExpr(exprType, context)
	case *ast.ChanType:
		return v.convChanType(exprType)
	case *ast.CompositeLit:
		context := getExprContext[KeyValueContext](contexts)

		// Adopt the ambient LambdaContext's hoist target when the KeyValueContext carries
		// none — a `&composite` in RETURN position arrives without a KeyValueContext, and a
		// func-literal FIELD value's capture decls otherwise dump inline (elf file.go's
		// `&readSeekerFromReader{reset: func() {…}}`, CS1003 cascade ×6).
		if context.deferredDecls == nil {
			if lambdaContext := getExprContext[LambdaContext](contexts); lambdaContext.deferredDecls != nil {
				context.deferredDecls = lambdaContext.deferredDecls
			}
		}

		// A slice-of-array literal records its element length HERE: this is a creation site, and the
		// length is statically known here and nowhere downstream once the literal is empty.
		return v.withMapDims(v.withSliceElemDims(v.convCompositeLit(exprType, context), v.getType(exprType, false)), v.getType(exprType, false))
	case *ast.FuncLit:
		context := getExprContext[LambdaContext](contexts)
		return v.convFuncLit(exprType, context)
	case *ast.FuncType:
		// A func TYPE in expression position — the target of a conversion like
		// `(func())(nil)` (reflect FuncOf's prototype) — renders as its C# delegate type name.
		return convertToCSTypeName(v.getExpressionTypeName(exprType, false))
	case *ast.Ident:
		context := getExprContext[IdentContext](contexts)
		rendered := v.convIdent(exprType, context)

		// A BigInteger-backed untyped const reference carries no implicit conversion to a
		// built-in numeric type, so EVERY concrete numeric context must cast it. The cast belongs
		// here, at the shared ident rendering, rather than in the comparison arm alone: any other
		// arm that reaches such a const needs exactly the same cast.
		if cast := v.bigIntegerConstMaterialization(exprType, rendered); cast != "" {
			return cast
		}

		return rendered
	case *ast.IndexExpr:
		context := getExprContext[IndexExprContext](contexts)
		return v.convIndexExpr(exprType, context)
	case *ast.IndexListExpr:
		return v.convIndexListExpr(exprType)
	case *ast.KeyValueExpr:
		context := getExprContext[KeyValueContext](contexts)
		return v.convKeyValueExpr(exprType, context)
	case *ast.MapType:
		return v.convMapType(exprType)
	case *ast.ParenExpr:
		context := getExprContext[LambdaContext](contexts)
		litContext := getExprContext[BasicLitContext](contexts)
		return v.convParenExpr(exprType, context, litContext)
	case *ast.SelectorExpr:
		context := getExprContext[LambdaContext](contexts)
		rendered := v.convSelectorExpr(exprType, context)

		// A method value that C# may drop with its nil check: of a variable (droppedMethodValues.go), or one that nothing takes
		// (markDiscardedValue).
		if packageDroppedMethodValues[exprType] || v.discardedMethodValues[exprType] {
			rendered = v.nonNilMethodValue(exprType, rendered)
		}

		// A package-qualified BigInteger-backed const (`math.MaxUint64 * 2`-class) takes the
		// same concrete-context cast as the bare-ident form above.
		if cast := v.bigIntegerConstMaterialization(exprType, rendered); cast != "" {
			return cast
		}

		return rendered
	case *ast.SliceExpr:
		// A sliced string literal in a slot that takes no span (slicedLiteralStrings.go).
		if v.slicedLiteralStrings[exprType] {
			return "(@string)" + v.convSliceExpr(exprType)
		}

		// Slicing an ARRAY creates a slice, and `arr[:0]` creates one with nothing to observe: the
		// record goes on the array's own backing store, which every later reslice shares and so
		// inherits. Slicing a SLICE re-records the same dims against the same backing, which is a
		// no-op — the wrapper is answered unchanged for every type that is not a slice-of-array.
		return v.withSliceElemDims(v.convSliceExpr(exprType), v.getType(exprType, false))
	case *ast.StarExpr:
		context := getExprContext[StarExprContext](contexts)
		return v.convStarExpr(exprType, context)
	case *ast.TypeAssertExpr:
		return v.convTypeAssertExpr(exprType)
	case *ast.StructType:
		context := getExprContext[IdentContext](contexts)
		return v.convStructType(exprType, context)
	case *ast.InterfaceType:
		context := getExprContext[IdentContext](contexts)
		return v.convInterfaceType(exprType, context)
	case *ast.UnaryExpr:
		context := getExprContext[UnaryExprContext](contexts)

		// Adopt the ambient hoist target (see UnaryExprContext.deferredDecls).
		if context.deferredDecls == nil {
			if lambdaContext := getExprContext[LambdaContext](contexts); lambdaContext.deferredDecls != nil {
				context.deferredDecls = lambdaContext.deferredDecls
			}
		}

		return v.convUnaryExpr(exprType, context)
	case *ast.BadExpr:
		v.showWarning("@convExpr - BadExpr encountered: %#v", exprType)
		return ""
	default:
		panic(fmt.Sprintf("@convExpr - Unexpected Expr type: %#v", v.getPrintedNode(exprType)))
	}
}
