// visitGoStmt.go - Gbtc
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
	"strings"
)

func (v *Visitor) visitGoStmt(goStmt *ast.GoStmt) {
	// Analyze captures specifically for this go statement. The seeded enter keeps the
	// enclosing lambda's capture renames visible while the EAGER call arguments render —
	// they are evaluated in the enclosing scope at spawn time (see enterDeferGoLambdaConversion).
	v.enterDeferGoLambdaConversion(goStmt)
	defer v.exitLambdaConversion()

	lambdaContext := DefaultLambdaContext()
	lambdaContext.deferOrGoCall = true
	paramCount := len(goStmt.Call.Args)

	// Capture-snapshot declarations belong BEFORE the goǃ statement — including those of a
	// func-literal ARGUMENT when the callee is a func-value ident (net lookup.go's
	// `go dnsWaitGroupDone(ch, func() {})`): without a hoist target the literal's decls
	// were written INLINE in the argument list (`goǃ(fʗ1, ch, var fʗ1 = f; () => {})`,
	// CS1003 ×4).
	lambdaContext.deferredDecls = &strings.Builder{}

	// Go evaluates the function value and the arguments at the statement, reading their operands after the calls
	// in them (operandOrder.go); the prelude joins the statement's other hoisted declarations.
	savedOperandHoist := v.hoistedDecls
	v.hoistedDecls = lambdaContext.deferredDecls
	endOperandOrder := v.beginCallOperandOrder(goStmt.Call)
	endSpreadCallee := v.beginSpreadCalleeOrder(goStmt.Call)
	v.hoistedDecls = savedOperandHoist
	defer endOperandOrder()
	defer endSpreadCallee()

	var renderLambdaParams bool

	// If we have a function literal, only prepare captures there, not on the GoStmt. A PARENTHESIZED
	// literal (`go (func() { … })()`, gopkg.in/check.v1's forkCall) is the same callee: taken as a
	// non-literal it prepared the statement's captures AND let the literal hoist its own, which then
	// had no statement to precede and was written inside the call (`goǃ((⏎var cʗ2 = cʗ1;⏎() => …`,
	// CS1002/CS1003/CS1026/CS1513).
	if funcLit, ok := ast.Unparen(goStmt.Call.Fun).(*ast.FuncLit); ok {
		if captures, exists := v.lambdaCapture.stmtCaptures[goStmt]; exists {
			v.lambdaCapture.stmtCaptures[funcLit] = captures

			// Delete captures from GoStmt to avoid double processing
			delete(v.lambdaCapture.stmtCaptures, goStmt)
		}

		// Same as the deferred form: a VARIADIC literal converts to no `Action<T1, T2>`, so the
		// arity-N `go` overload cannot infer its type arguments. Take the temp-parameter form,
		// which invokes the literal through the delegate cast convCallExpr applies.
		if paramCount > 0 && v.variadicFuncLitCallee(goStmt.Call) != nil || goDeferIsWide(goStmt.Call) {
			renderLambdaParams = true
		}
	} else {
		v.dropLateCalleeBoxCapture(goStmt, goStmt.Call)
		v.dropInterfaceGroupCapture(goStmt, goStmt.Call)
		v.dropAddressedOperandCapture(goStmt, goStmt.Call)
		v.prepareStmtCaptures(goStmt)

		// If call expression parameter counts match those of target function signature,
		// we can render call without lambda parameters
		renderLambdaParams = paramCount != v.getFunctionParamCount(goStmt.Call.Fun) || goDeferIsWide(goStmt.Call)
	}

	// Resolve the callee signature once (func-literal callees are excluded — convCallExpr
	// already renders those as a lambda): whether it returns a value, and whether it is a
	// NAMED func type. Both decide how the call is adapted to goǃ's void Action delegate below.
	hasResults := false
	namedFuncType := false
	// go/types records the built-ins print and println without a variadic signature; golib's take a params array.
	variadicCallee := v.callFunIsUniversePrint(goStmt.Call)

	if _, isFuncLit := ast.Unparen(goStmt.Call.Fun).(*ast.FuncLit); !isFuncLit {
		if funType := v.getType(goStmt.Call.Fun, false); funType != nil {
			if sig, ok := funType.(*types.Signature); ok {
				if sig.Results() != nil && sig.Results().Len() > 0 {
					hasResults = true
				}

				// A VARIADIC callee's C# form always carries the params parameter, so its
				// method group converts to neither Action nor WaitCallback even at a
				// zero-argument call site — the exact mirror of the defer arm's guard
				// (`go signalDone()` on `signalDone(chans ...chan struct{})` was CS1503).
				if sig.Variadic() {
					variadicCallee = true
				}
			}

			if named, ok := types.Unalias(funType).(*types.Named); ok {
				if _, isSig := named.Underlying().(*types.Signature); isSig {
					namedFuncType = true
				}
			}
		}
	}

	// A VALUE-receiver method callee cannot pass as a bare method group: every Go named type
	// emits a C# struct, the method an extension on it, and C# forbids creating a delegate
	// from an extension method over a value-type receiver (CS1113 — net/http/httputil's
	// `go spc.copyToBackend(errc)`, switchProtocolCopier). Such a callee takes the lambda
	// form instead; the receiver snapshot still evaluates at go-statement time. An INTERFACE
	// receiver keeps the method group (a genuine C# instance method binds delegates fine),
	// and pointer receivers keep the box-group machinery below.
	valueRecvMethodGroup := false

	if selectorExpr, ok := goStmt.Call.Fun.(*ast.SelectorExpr); ok {
		if funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func); ok {
			if sig, ok := funcObj.Type().(*types.Signature); ok && sig.Recv() != nil {
				if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); !isPtrRecv && !types.IsInterface(sig.Recv().Type()) {
					valueRecvMethodGroup = true
				}
			}
		}
	}

	// A value-returning callee passed as a BARE method group is a Func<...>. Force the temp-param
	// lambda form so convCallExpr renders `(ᴛ1, ᴛ2) => chunkedCopy(ᴛ1, ᴛ2)`, which converts to a
	// discarding Action — exactly Go's fire-and-forget goroutine semantics. This form is what first
	// fixed CS0407 "no overload matches the delegate" for x/net/nettest's `go chunkedCopy(c2, c2)`
	// (chunkedCopy returns error), and it mirrors the defer arm's result handling. goǃ also has
	// Func<..., TResult> twins (builtin.GoroutineLaunchers.cs), which a value-returning function
	// literal binds; whether a bare method group could bind them in place of this form is not
	// measured, so the form stays. A VALUE-receiver method group forces the same lambda form for
	// its CS1113 wall (above).
	if (hasResults || valueRecvMethodGroup) && paramCount > 0 {
		renderLambdaParams = true
	}

	// A BUILTIN callee is generic with `in` parameters — its method group neither infers nor
	// converts to Action<T> (`goǃ(close, ch)` — CS1503) — and `panic` is not rendered as a call
	// at all: the panic arm of convCallExpr fills the eager-argument slot ONLY under the
	// temp-param form, so without this `go panic(v)` emits `goǃ(throw panic(v), )` (CS0839, plus
	// a `throw` in argument position). Render the lambda (`goǃ(ᴛ1 => close(ᴛ1), ch)`) so the
	// eager argument still evaluates at spawn time. Exact mirror of the arm in visitDeferStmt.
	if calleeIdent, ok := goStmt.Call.Fun.(*ast.Ident); ok && paramCount > 0 {
		if _, isBuiltin := v.info.ObjectOf(calleeIdent).(*types.Builtin); isBuiltin {
			renderLambdaParams = true
		}
	}

	// A method called through a shape witness (`go PT(&v).Set(s)`, the pointer-method idiom) is a static call on the
	// witness, `PTΔSetter.Set(box, s)`, with no method group on the box to hand over: take the temp-parameter form,
	// whose thunk renders the call as an ordinary one. Exact mirror of the arm in visitDeferStmt.
	if _, _, witnessed := v.shapeWitnessCallParts(goStmt.Call); witnessed {
		renderLambdaParams = true
	}

	// A ж-box ref-LOWERED callee (A2, the §3.3 boxed carve-out): its `ref` parameters make the
	// method group inconvertible to goǃ's Action<…>, so the goroutine call always takes the
	// temp-param lambda form — eager arguments stay boxed and the thunk derives each ref at
	// invoke time (`ᴛ1 => f(ref ᴛ1.DerefOrNull())`), preserving Go's spawn-time argument
	// evaluation. (A func-literal callee never resolves to a lowered package function.)
	if paramCount > 0 && v.refLoweredCalleePositions(goStmt.Call) != nil {
		renderLambdaParams = true
	}

	// An sstring TWIN callee has no single method group (CS0123): take the lambda form, exact
	// mirror of the arm in visitDeferStmt.
	if paramCount > 0 && v.callSStringTwinCallee(goStmt.Call) != nil {
		renderLambdaParams = true
	}

	// A VALUE argument to an INTERFACE parameter cannot pass through the method group (CS0123): take the
	// lambda form. Exact mirror of the arm in visitDeferStmt (goDeferValueToInterfaceArg).
	if paramCount > 0 && v.goDeferValueToInterfaceArg(goStmt.Call) {
		renderLambdaParams = true
	}

	// A sync/atomic call on a pointer slot's box renders its own operands, which fill the eager-argument slots in the
	// temp-param form (slotCallEmission). Mirror of the arm in visitDeferStmt.
	if paramCount > 0 && v.slotDeferredCall(goStmt.Call) {
		renderLambdaParams = true
	}

	// A call that keeps its pointer arguments alive keeps them in the thunk (heldByThunk).
	if v.thunkHoldsPointers(goStmt.Call) {
		renderLambdaParams = true
	}

	// A MULTI-VALUE call as the SOLE argument (`go f(g())`) always takes the temp-parameter form —
	// exact mirror of the arm in visitDeferStmt. Go evaluates `g()` on the CURRENT goroutine at the
	// `go` statement and only `f` runs on the new one, so the whole tuple is the eager argument and
	// the thunk spreads its components (`ᴛ1 => f(ᴛ1.Item1, ᴛ1.Item2)`; see convExprList).
	if paramCount > 0 && v.multiValueSpreadArity(goStmt.Call) > 1 {
		renderLambdaParams = true
	}

	// A SPREAD final argument (`f(xs...)`) is passed as the slice itself and spread inside the thunk
	// (`(ᴛ1, ᴛ2) => f(ᴛ1, ᴛ2.ꓸꓸꓸ)`; see convExprList): golib's variadic span is a ref struct, which no
	// generic type argument may be (CS9244), and a method group would take the span. Go evaluates the
	// slice, not a copy of its elements, at the statement, which the eager slice argument is.
	if paramCount > 0 && goStmt.Call.Ellipsis.IsValid() {
		renderLambdaParams = true
	}

	if paramCount > 0 && v.calleeTakesProxy(goStmt.Call) {
		renderLambdaParams = true
	}

	// Go evaluates the receiver on the CURRENT goroutine at the `go` statement. The lambda form read it on the
	// new one when it ran: `() => cʗ1[i].Close()` indexed the array copy then, and an array copy shares its
	// elements, so `c[i] = other` after the statement leaked in. A VALUE receiver that is not a plain
	// identifier (a value method always takes the lambda form here), and an interface or pointer receiver
	// under the lambda form, take the `ᴛ0` snapshot instead -- exact mirror of the receiver snapshot in
	// visitDeferStmt. One Go reaches by its ADDRESS snapshots the address (see lateReceiverSnapshot).
	recvSnapshot := false

	var recvAddressOf ast.Expr

	if valueRecvMethodGroup {
		// An identifier receiver keeps its capture copy unless it needs a clone, which the snapshot carries.
		recvSnapshot = !v.deferReceiverIsIdentifier(goStmt.Call) || v.deferGoReceiverNeedsCopy(goStmt.Call)
	} else {
		recvSnapshot, recvAddressOf = v.lateReceiverSnapshot(goStmt.Call, renderLambdaParams)
	}

	// A spread's thunk reads a package-level receiver, or a func value, on the new goroutine; Go reads them here.
	spreadRecv, spreadCallee := v.spreadLateOperand(goStmt.Call)

	if !recvSnapshot && (spreadRecv || spreadCallee) {
		recvSnapshot = true
	}

	// A nil INTERFACE receiver panics at the statement (interfaceCalleeForm).
	interfaceCallee := v.interfaceMethodValue(goStmt.Call.Fun)
	interfaceGroup := false

	if interfaceCallee {
		interfaceGroup, recvSnapshot = interfaceCalleeForm(paramCount, renderLambdaParams, variadicCallee)

		if paramCount == 0 && hasResults {
			interfaceGroup, recvSnapshot = false, true // `goǃ` takes no group with a result
		}
	}

	if v.deferGoTypeParamThunkReceiver(goStmt.Call, paramCount > 0 && renderLambdaParams || paramCount == 0 && (hasResults || variadicCallee)) {
		interfaceGroup, recvSnapshot = false, true
	}

	// A callee that is a function VALUE (`go getw()("x", xs...)`, `go h.f(xs...)`) is read on the current goroutine in
	// Go -- exact mirror of the callee snapshot in visitDeferStmt.
	if !recvSnapshot && v.calleeIsLateValue(goStmt.Call) {
		if paramCount > 0 && renderLambdaParams || paramCount == 0 && (hasResults || namedFuncType || variadicCallee) {
			recvSnapshot, spreadCallee = true, true
		}
	}

	if recvSnapshot && paramCount > 0 {
		renderLambdaParams = true
	}

	// A CONSTANT argument renders inside the thunk's call instead of being captured, since it has the same
	// value whenever it is evaluated: `goǃ(() => fmt.Println("First"))` (goDeferConstArgs.go).
	var inlineConstArgs []bool

	if goDeferWideLiteral(goStmt.Call) {
		recvSnapshot, spreadCallee = true, true
	}

	inlineConstArgs, renderLambdaParams = v.goDeferInlineForm(goStmt.Call, renderLambdaParams, recvSnapshot)

	if paramCount > 0 {
		lambdaContext.callArgs = make([]string, paramCount)
		lambdaContext.renderParams = renderLambdaParams
		lambdaContext.inlineConstArgs = inlineConstArgs
	}

	result := strings.Builder{}
	wroteDecls := false

	savedCallSelector := v.deferGoCallSelector
	v.deferGoCallSelector, _ = ast.Unparen(goStmt.Call.Fun).(*ast.SelectorExpr)
	// A spread nested in an argument (`defer use(h() == f(g()))`) spills its results where Go evaluates them: into
	// the statement's prelude, with the operand hoists, so the eager argument reads the tuple temps. A method value's
	// receiver copy in an argument lands in the same prelude (deferGoArgSink), so the deferred call reads the copy.
	resultLiteral := v.resultLiteralCallee(goStmt.Call)
	savedResultLiteral := v.deferGoResultLit
	v.deferGoResultLit = resultLiteral

	savedArgSink := v.deferGoArgSink
	savedArgumentHoist := v.hoistedDecls
	v.deferGoArgSink = lambdaContext.deferredDecls
	v.hoistedDecls = lambdaContext.deferredDecls
	callExpr := strings.TrimSpace(v.convCallExpr(goStmt.Call, lambdaContext))
	v.hoistedDecls = savedArgumentHoist
	v.deferGoArgSink = savedArgSink
	v.deferGoCallSelector = savedCallSelector
	v.deferGoResultLit = savedResultLiteral

	// The receiver snapshot splits the rendered call exactly as visitDeferStmt's does.
	recvArg := ""

	if recvSnapshot {
		if head, ok := strings.CutSuffix(callExpr, v.thunkCallArgs(goStmt.Call, paramCount)); ok {
			if spreadCallee {
				recvArg = head
				callExpr = fmt.Sprintf("%s%d%s", TempVarMarker, 0, callExpr[len(head):])
			} else if dot := strings.LastIndex(head, "."); dot > 0 && isPlainIdentifier(head[dot+1:]) {
				if recvArg = v.promotedReceiverSnapshot(goStmt.Call, head[:dot]); recvArg != "" {
					callExpr = fmt.Sprintf("%s%d%s", TempVarMarker, 0, callExpr[dot:])
				}
			}
		}

		if recvArg != "" && recvAddressOf != nil {
			recvArg = v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: recvAddressOf}, DefaultUnaryExprContext())
		} else if recvArg != "" {
			recvArg = v.deferGoReceiverCopy(goStmt.Call, recvArg)

			if interfaceCallee {
				recvArg = nonNilInterface(recvArg)
			}
		}

		if recvArg != "" {
			if walk := v.deferGoPointerPromotedReceiver(goStmt.Call); walk != "" {
				recvArg = walk
			}
		}
	}

	// A call through a shape witness passes its receiver as the static member's first argument, which is snapshot there.
	if recvArg == "" {
		recvArg, callExpr = v.witnessReceiverSnapshot(goStmt.Call, callExpr)
	}

	decls := v.generateCaptureDeclarations()
	hasDecls := strings.TrimSpace(decls) != ""

	if hasDecls && lambdaContext.deferredDecls != nil && namesCaptureCopy(lambdaContext.deferredDecls.String(), decls) {
		// A hoisted operand reads a copy, `pair(len(slʗ2))` beside a receiver over sl: the copies stand first.
		result.WriteString(strings.TrimRight(decls, " \t\r\n"))
		result.WriteString(v.newline)
		result.WriteString(strings.TrimLeft(lambdaContext.deferredDecls.String(), "\r\n"))
		result.WriteString(v.indent(v.indentLevel))

		hasDecls, wroteDecls = false, true
	} else if lambdaContext.deferredDecls != nil && lambdaContext.deferredDecls.Len() > 0 {
		result.WriteString(lambdaContext.deferredDecls.String())

		// The prelude ends its own line, and the capture copies open with a newline and carry their own indent: joined
		// as they were, the two left a line holding only the indent between them.
		if hasDecls {
			decls = strings.TrimPrefix(decls, v.newline)
		} else {
			result.WriteString(v.indent(v.indentLevel))
		}

		wroteDecls = true
	}

	if hasDecls {
		result.WriteString(decls)
		wroteDecls = true
	}

	if !wroteDecls {
		result.WriteString(v.newline)
		result.WriteString(v.indent(v.indentLevel))
	}

	// A goroutine proved unable to recurse starts on golib's small stack reservation rather than the Go-scale default
	// (goroutineStackAnalysis.go); everything else keeps the default. The mark is a record in the info file, written from
	// the sentinel ahead of `go\u01C3`, so the statement reads as any other (goroutineStackRecords.go); an emission no info file
	// owns keeps the visible argument.
	bounded, _ := goroutineStackBounded(goStmt.Call, v.info)
	recorded := bounded && v.boundedGoRecordable()

	if recorded {
		result.WriteString(v.boundedGoSentinel(goStmt.Call))
	}

	// The following is basically "go!". We use the unicode bang-type character
	// as a valid C# identifier symbol, where the standard "!" is not. This is
	// to disambiguate the method name from the namespace when calling function.
	result.WriteString("go\u01C3(")

	if paramCount == 0 {
		// A pointer-receiver nullary callee binds the BOX method group (see
		// pointerReceiverBoxMethodGroup — the trimmed deref-alias form is CS1113). A NAMED
		// func-type or value-returning callee keeps the lambda form instead.
		// The variadic-callee guard covers the box group too — a pointer-receiver variadic
		// method's box overload carries the same params parameter (see the defer arm).
		boxGroup := ""

		if !hasResults && !namedFuncType && !variadicCallee {
			boxGroup = v.pointerReceiverBoxMethodGroup(goStmt.Call.Fun, false)
		}

		// C# `go` method implementation expects an Action (or WaitCallback delegate)
		// A VARIADIC func literal has no method group to expose — convCallExpr produced
		// `((Actionꓸꓸꓸ<T>)(<literal>))()` and the trim would leave the family delegate, which is
		// not an `Action` (CS1503) — and a VARIADIC named callee's group carries the params
		// parameter, inconvertible the same way. Keep the invocation and take the wrapping arm.
		variadicLit := v.variadicFuncLitCallee(goStmt.Call) != nil

		if recvArg != "" {
			callExpr = fmt.Sprintf("%s%d => %s%s, %s", TempVarMarker, 0, v.thunkBodySentinel(), callExpr, recvArg)
		} else if resultLiteral != nil && strings.HasSuffix(callExpr, "()") {
			// `goǃ` takes no func with a result at arity 0, and C# invokes no bare lambda: golib's `func` returns it.
			callExpr = "() => " + v.thunkBodySentinel() + "func(" + strings.TrimSuffix(callExpr, "()") + ")()"
		} else if boxGroup != "" {
			callExpr = boxGroup
		} else if (!hasResults || interfaceGroup) && !namedFuncType && !valueRecvMethodGroup && !variadicLit && !variadicCallee && strings.HasSuffix(callExpr, "()") {
			callExpr = strings.TrimSuffix(callExpr, "()") // Action delegate
		} else if (hasResults || namedFuncType || valueRecvMethodGroup || variadicLit || variadicCallee) && strings.HasSuffix(callExpr, "()") {
			// A NAMED func-type callee (context.CancelFunc) is a DISTINCT C# delegate with no
			// conversion to Action, and a value-returning callee's bare method group is a
			// Func<...> (CS0407); keep the invocation and wrap it in an Action lambda that
			// discards any result — exactly Go's fire-and-forget goroutine semantics. A nullary
			// VALUE-receiver method group keeps the invocation too (its trimmed form is CS1113).
			callExpr = "() => " + v.thunkBodySentinel() + callExpr
		} else {
			callExpr = "_ => " + v.thunkBodySentinel() + callExpr // WaitCallback delegate
		}

		result.WriteString(callExpr)
	} else {
		// The thunk's parameters are the arguments that stay eager; inlined constants take none.
		eagerCount := goDeferEagerCount(inlineConstArgs, paramCount)

		if renderLambdaParams {
			// A receiver snapshot leads the thunk's parameters as `ᴛ0` (and its eager arguments below).
			firstParam := 1

			if recvArg != "" {
				firstParam = 0
			}

			if eagerCount+1-firstParam > goDeferMaxValues {
				callExpr = goDeferTupleCall(callExpr, recvArg != "")
				firstParam, eagerCount = 1, 1
			}

			if eagerCount+1-firstParam != 1 {
				result.WriteRune('(')
			}

			for i := firstParam; i <= eagerCount; i++ {
				if i > firstParam {
					result.WriteString(", ")
				}

				result.WriteString(fmt.Sprintf("%s%d", TempVarMarker, i))
			}

			if eagerCount+1-firstParam != 1 {
				result.WriteRune(')')
			}

			result.WriteString(" => ")
			result.WriteString(v.thunkBodySentinel())
			callExpr = v.heldByThunk(callExpr)
		} else {
			// A matching-arity pointer-receiver method group has the same CS1113 as the
			// nullary form — the deref-alias render is a struct VALUE against the [GoRecv]
			// ref extension (os/exec's `go c.watchCtx(resultc)`); bind the BOX overload.
			if boxGroup := v.pointerReceiverBoxMethodGroup(goStmt.Call.Fun, false); boxGroup != "" {
				callExpr = boxGroup
			}

			// The callee VALUE itself is handed to goǃ, whose overloads take the structural Action/Func
			// delegates; a defined func type is a delegate of its own (context's `go f(cause)` through a
			// CancelCauseFunc), so it converts to its underlying signature's -- exact mirror of the arm in
			// visitDeferStmt. A nil value stays nil, as it does for a func value of an unnamed type.
			if funType := v.getType(goStmt.Call.Fun, false); funType != nil {
				if named, ok := types.Unalias(funType).(*types.Named); ok && named.TypeParams() == nil {
					if sig, isSig := named.Underlying().(*types.Signature); isSig && !signatureMentionsTypeParams(sig) {
						callExpr = v.nilSafeDelegateCopy(v.getCSharpTypeName(sig), callExpr)
					}
				}
			}
		}

		result.WriteString(callExpr)

		var eagerArgs []string

		if recvArg != "" {
			eagerArgs = append(eagerArgs, recvArg)
		}

		eagerArgs = append(eagerArgs, goDeferEagerArgs(inlineConstArgs, lambdaContext.callArgs)...)

		if len(eagerArgs) == 1 && v.goLiteralNeedsAnyArgument(goStmt.Call) {
			eagerArgs[0] = "(any)" + parenthesizedOperand(eagerArgs[0])
		}

		if len(eagerArgs) > goDeferMaxValues {
			eagerArgs = []string{"(" + strings.Join(eagerArgs, ", ") + ")"}
		}

		if len(eagerArgs) > 0 {
			result.WriteString(", ")
			result.WriteString(strings.Join(eagerArgs, ", "))
		}
	}

	if bounded && !recorded {
		result.WriteString(", GoStack.Bounded")
	}

	result.WriteString(");")

	v.outputBuilder.WriteString(result.String())
}

// goLiteralNeedsAnyArgument reports whether call is a func literal of one parameter, an empty interface, called with a
// string or a numeric constant that is zero: `go func(x any) {…}(s)`, `go func(x any) {…}(0)`. Its lambda is a WaitCallback too, a void(object), and golib's goǃ of a WaitCallback goes
// on with the caller's file, a C# string that C# fills in, to which a Go string converts by itself. C# prefers that
// overload to the one that takes the argument as an object, so the goroutine ran with x nil, without a message. Cast to
// any, the argument fits only the parameter it is meant for. A defined string type has no such conversion.
//
// A constant zero went the same way: C# converts one of any numeric type to any enum, and a goǃ of a WaitCallback takes
// golib's GoStack next, whose zero is the default. A defined numeric type is a struct in C#, and never a constant.
func (v *Visitor) goLiteralNeedsAnyArgument(call *ast.CallExpr) bool {
	literal, ok := ast.Unparen(call.Fun).(*ast.FuncLit)

	if !ok || len(call.Args) != 1 {
		return false
	}

	sig, ok := v.info.TypeOf(literal).(*types.Signature)

	if !ok || sig.Variadic() || sig.Params().Len() != 1 || !isEmptyInterfaceTarget(sig.Params().At(0).Type()) {
		return false
	}

	argument := v.info.Types[call.Args[0]]
	basic, ok := types.Unalias(argument.Type).(*types.Basic)

	if !ok {
		return false
	}

	return basic.Info()&types.IsString != 0 || basic.Info()&types.IsNumeric != 0 && argument.Value != nil && constant.Sign(argument.Value) == 0
}
