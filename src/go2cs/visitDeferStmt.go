// visitDeferStmt.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (v *Visitor) visitDeferStmt(deferStmt *ast.DeferStmt) {
	// Capability 4 — this defer is emitted into the frame's FINALLY rather than registered
	// (deferFinallyLowering.go decided that before the body was visited). The statement position
	// carries only the reached-flag; the call is rendered here as an ORDINARY call — no lambda
	// conversion, because nothing is stored and so nothing is captured — and composed into the
	// finally once the body has rendered. This arm runs before the capture machinery below for
	// exactly that reason.
	if index, lowered := v.loweredDeferIndex[deferStmt]; lowered {
		v.loweredDefers[index].call = strings.TrimSpace(v.convCallExpr(deferStmt.Call, DefaultLambdaContext()))
		v.loweredDefers[index].aliasName = v.loweredCallAliasName(deferStmt.Call)

		v.outputBuilder.WriteString(v.newline)
		v.outputBuilder.WriteString(v.indent(v.indentLevel))
		v.outputBuilder.WriteString(loweredDeferFlagLine(v.loweredDefers[index].flagName, v.goSourceText(deferStmt)))

		return
	}

	if call := deferredRecoverCall(deferStmt, v.info); call != "" {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("defer(%s, ref %s);", call, v.goFrameName())

		return
	}

	// Analyze captures specifically for this defer statement. The seeded enter keeps the
	// enclosing lambda's capture renames visible while the EAGER call arguments render —
	// they are evaluated in the enclosing scope at defer time (see enterDeferGoLambdaConversion).
	v.enterDeferGoLambdaConversion(deferStmt)
	defer v.exitLambdaConversion()

	lambdaContext := DefaultLambdaContext()
	lambdaContext.deferOrGoCall = true
	lambdaContext.deferCall = true

	// A func-literal ARGUMENT of the deferred call — `defer once.Do(func() { stop() })`
	// (x/net/nettest conntest.go) — can capture enclosing-scope locals; the capture-snapshot
	// declarations (`var stopʗ1 = stop;`) must hoist BEFORE the `defer(...)` call, never emit
	// inline in its argument list (an invalid statement mid-expression → CS1001/CS1002/CS1003/
	// CS1026). Provide the hoist sink UNCONDITIONALLY so convFuncLit routes any argument
	// literal's captures here (threaded via convCallExpr → convExprList → the arg's
	// LambdaContext) — not only when the deferred CALLEE is itself a func literal.
	lambdaContext.deferredDecls = &strings.Builder{}

	// Go evaluates the function value and the arguments at the statement, reading their operands after the calls
	// in them (operandOrder.go); the prelude joins the statement's other hoisted declarations.
	savedOperandHoist := v.hoistedDecls
	v.hoistedDecls = lambdaContext.deferredDecls
	endOperandOrder := v.beginCallOperandOrder(deferStmt.Call)
	endSpreadCallee := v.beginSpreadCalleeOrder(deferStmt.Call)
	v.hoistedDecls = savedOperandHoist
	defer endOperandOrder()
	defer endSpreadCallee()

	paramCount := len(deferStmt.Call.Args)

	var renderLambdaParams bool

	// If we have a function literal, only prepare captures there, not on the DeferStmt. A
	// PARENTHESIZED literal is the same callee (see the twin in visitGoStmt).
	if funcLit, ok := ast.Unparen(deferStmt.Call.Fun).(*ast.FuncLit); ok {
		if captures, exists := v.lambdaCapture.stmtCaptures[deferStmt]; exists {
			v.lambdaCapture.stmtCaptures[funcLit] = captures

			// Delete captures from GoStmt to avoid double processing
			delete(v.lambdaCapture.stmtCaptures, deferStmt)
		}

		renderLambdaParams = false

		// A VARIADIC literal is the one callee shape the arity-N `defer` overload cannot take
		// directly — `params ꓸꓸꓸ@string` converts to no `Action<T1, T2>`, so its type arguments do
		// not infer (CS0411). Force the temp-parameter form, whose thunk INVOKES the literal
		// instead of handing it over; convCallExpr casts it to its golib family delegate so that
		// invocation binds. Go's defer-TIME argument evaluation is unaffected — the arguments are
		// still the eager ones, and `ᴛ1`/`ᴛ2` are what the thunk receives back at unwind.
		if paramCount > 0 && v.variadicFuncLitCallee(deferStmt.Call) != nil || goDeferIsWide(deferStmt.Call) {
			renderLambdaParams = true
		}
	} else {
		v.dropLateCalleeBoxCapture(deferStmt, deferStmt.Call)
		v.dropThunkCalleeCapture(deferStmt)
		v.dropInterfaceGroupCapture(deferStmt, deferStmt.Call)
		v.dropAddressedOperandCapture(deferStmt, deferStmt.Call)
		v.prepareStmtCaptures(deferStmt)

		// If call expression parameter counts match those of target function signature,
		// we can render call without lambda parameters
		renderLambdaParams = paramCount != v.getFunctionParamCount(deferStmt.Call.Fun) || goDeferIsWide(deferStmt.Call)

		// A method called through a shape witness (`defer PT(&v).Set(s)`, the pointer-method idiom) is a static call on
		// the witness, `PTΔSetter.Set(box, s)`, with no method group on the box to hand over: take the temp-parameter
		// form, whose thunk renders the call as an ordinary one (shapeWitnessCallParts).
		if _, _, witnessed := v.shapeWitnessCallParts(deferStmt.Call); witnessed {
			renderLambdaParams = true
		}

		// A BUILTIN callee (`defer close(returned)`, net dial) is generic with `in`
		// parameters — its method group neither infers nor converts to Action<T>
		// (CS1503). Render the temp-param lambda (`defer(ᴛ1 => close(ᴛ1), returned,
		// ref ᒐ)`) so the eager-argument form still evaluates the argument at defer time.
		if calleeIdent, ok := deferStmt.Call.Fun.(*ast.Ident); ok && paramCount > 0 {
			if _, isBuiltin := v.info.ObjectOf(calleeIdent).(*types.Builtin); isBuiltin {
				renderLambdaParams = true
			}
		}

		// A ж-box ref-LOWERED callee (A2, the §3.3 boxed carve-out): its `ref` parameters make
		// the method group inconvertible to Action<…>, so the deferred call always takes the
		// temp-param lambda form — eager arguments stay boxed and the thunk derives each ref at
		// invoke time (`ᴛ1 => f(ref ᴛ1.DerefOrNull())`), preserving Go's defer-time argument
		// evaluation.
		if paramCount > 0 && v.refLoweredCalleePositions(deferStmt.Call) != nil {
			renderLambdaParams = true
		}

		// An sstring TWIN callee has no single method group, so its method-group conversion to
		// golib's defer Action/Func is CS0123 (sstringTwinOperations.go). The temp-param lambda
		// form keeps the eager arguments as @string type arguments and its call binds the twin.
		if paramCount > 0 && v.callSStringTwinCallee(deferStmt.Call) != nil {
			renderLambdaParams = true
		}

		// A VALUE argument to an INTERFACE parameter (`defer AppendInvoke(&err, RemoveAll(dir))`): the
		// method group cannot convert, so take the temp-param lambda form (goDeferValueToInterfaceArg).
		if paramCount > 0 && v.goDeferValueToInterfaceArg(deferStmt.Call) {
			renderLambdaParams = true
		}

		// A sync/atomic call on a pointer slot's box renders its own operands, which fill the eager-argument slots in
		// the temp-param form (slotCallEmission).
		if paramCount > 0 && v.slotDeferredCall(deferStmt.Call) {
			renderLambdaParams = true
		}

		// A call that keeps its pointer arguments alive keeps them in the thunk (heldByThunk).
		if v.thunkHoldsPointers(deferStmt.Call) {
			renderLambdaParams = true
		}
	}

	// A VALUE-receiver method callee has no C# method group to pass: every Go named type emits a C#
	// struct and the method an extension on it, and C# cannot create a delegate from an extension
	// method over a value-type receiver (CS1113 — go-cmp's `defer s.curPtrs.Pop(px, py)`). Where the
	// method group was the form (no lambda already forced above), the receiver becomes the thunk's
	// FIRST eager argument instead — `defer((ᴛ0, ᴛ1) => ᴛ0.Pop(ᴛ1), Ꮡs.Value.curPtrs, k, ref ᒐ)` —
	// so it is copied when the defer statement runs, which is Go's rule for a method value's receiver.
	// A lambda over the receiver expression would read it at unwind instead (`s.cur = …` after the
	// defer would leak in). An INTERFACE receiver keeps its method group (a real C# instance method),
	// a POINTER receiver keeps the box-group machinery below, and a site that already takes the lambda
	// form for another reason is left exactly as it was.
	recvSnapshot := false

	if recvSig := v.deferCalleeValueReceiverMethod(deferStmt.Call); recvSig != nil {
		// Where the method group was the form: arity N with no lambda already forced, or the void nullary
		// callee the method-group trim served.
		methodGroupForm := !recvSig.Variadic() && (paramCount > 0 && !renderLambdaParams || paramCount == 0 && recvSig.Results().Len() == 0)

		// And where the LAMBDA was already the form (a result-returning nullary callee, a variadic callee)
		// over a FIELD or DEREFERENCED receiver: `() => Ꮡs.Value.cur.Close()` read the receiver when the
		// thunk ran, so `s.cur = …` after the defer leaked in (`close replaced` where Go prints `close
		// orig`). An IDENTIFIER receiver is already copied by the capture hoist (`var kʗ1 = k;`) and keeps
		// that form, unless it needs a clone: the capture copy shares its arrays, so `defer s.Report()` takes the
		// snapshot, which carries the clone (deferGoReceiverNeedsCopy). The receiver takes one of golib's 16
		// eager-argument slots (goDeferWideCall.go has more than 16).
		lambdaFormLateReceiver := !v.deferReceiverIsIdentifier(deferStmt.Call) || v.deferGoReceiverNeedsCopy(deferStmt.Call)

		recvSnapshot = methodGroupForm || lambdaFormLateReceiver
	}

	if recvSnapshot && paramCount > 0 {
		renderLambdaParams = true
	}

	// A MULTI-VALUE call as the SOLE argument (`defer f(g())`) always takes the temp-parameter
	// form: the eager argument is the whole tuple and the thunk spreads its components at unwind
	// (`ᴛ1 => f(ᴛ1.Item1, ᴛ1.Item2)`; see convExprList). The arity test above already forces it for
	// an ordinary callee — one argument against N>1 declared parameters — but a FUNC-LITERAL callee
	// (`defer func(n int, s string) { … }(g())`) reaches neither that test nor the variadic one, and
	// stating it here keeps the form independent of getFunctionParamCount's -1/0 fallbacks.
	if paramCount > 0 && v.multiValueSpreadArity(deferStmt.Call) > 1 {
		renderLambdaParams = true
	}

	// A SPREAD final argument (`f(xs...)`) is passed as the slice itself and spread inside the thunk
	// (`(ᴛ1, ᴛ2) => f(ᴛ1, ᴛ2.ꓸꓸꓸ)`; see convExprList): golib's variadic span is a ref struct, which no
	// generic type argument may be (CS9244), and a method group would take the span. Go evaluates the
	// slice, not a copy of its elements, at the statement, which the eager slice argument is.
	if paramCount > 0 && deferStmt.Call.Ellipsis.IsValid() {
		renderLambdaParams = true
	}

	if paramCount > 0 && v.calleeTakesProxy(deferStmt.Call) {
		renderLambdaParams = true
	}

	// An INTERFACE or POINTER receiver reached through an expression that is not a plain identifier (an
	// array, slice or map element, a field, a call result) is evaluated at the defer statement too. The
	// method-group form binds it there; the LAMBDA form read it when the thunk ran: `() => cʗ1[i].Close()`
	// indexed the array copy at unwind, and an array copy shares its elements, so `c[i] = other` after the
	// defer leaked in. Such a receiver takes the `ᴛ0` snapshot as well, and one Go reaches by its ADDRESS
	// snapshots the address (see lateReceiverSnapshot).
	var recvAddressOf ast.Expr

	if !recvSnapshot {
		recvSnapshot, recvAddressOf = v.lateReceiverSnapshot(deferStmt.Call, renderLambdaParams)

		if recvSnapshot && paramCount > 0 {
			renderLambdaParams = true
		}
	}

	// A spread's thunk reads a package-level receiver, or a func value, when it runs; Go reads them at the statement.
	spreadRecv, spreadCallee := v.spreadLateOperand(deferStmt.Call)

	if !recvSnapshot && (spreadRecv || spreadCallee) {
		recvSnapshot = true
	}

	// The callee's shape at a zero-argument call (the arity-0 rung below, and the callee snapshot ahead of it):
	// C# `defer` method implementation expects an Action delegate. The bare
	// method-group form (`defer(k.Close)`) binds only when the callee returns VOID —
	// an error-returning method (`defer k.Close()`, registry Key.Close in time's
	// zoneinfo_windows) is a Func<error> method group (CS1503 ×2). Keep the lambda
	// form there so the call's result is discarded, exactly Go's deferred-call
	// semantics.
	hasResults := false
	namedFuncType := false
	// go/types records the built-ins print and println without a variadic signature; golib's take a params array.
	variadicCallee := v.callFunIsUniversePrint(deferStmt.Call)

	if funType := v.getType(deferStmt.Call.Fun, false); funType != nil {
		if sig, ok := funType.(*types.Signature); ok {
			if sig.Results() != nil && sig.Results().Len() > 0 {
				hasResults = true
			}

			// A VARIADIC callee's C# form always carries the params parameter, so its
			// method group converts to no Action even when the Go call site passes zero
			// arguments — `defer Reset()` on `Reset(sig ...Signal)` trimmed to the group
			// was CS1503 (os/signal, 2026-08-27). Keep the lambda so the zero-operand
			// call invokes through the params overload; there are no arguments whose
			// defer-time evaluation the wrap could disturb.
			if sig.Variadic() {
				variadicCallee = true
			}
		}

		// A NAMED func-type callee (context.CancelFunc) is a DISTINCT C# delegate with
		// no conversion to Action — the bare trimmed form was CS1503 ×5 (net dial's
		// `defer cancel()`); keep the lambda so the invocation converts.
		if named, ok := types.Unalias(funType).(*types.Named); ok {
			if _, isSig := named.Underlying().(*types.Signature); isSig {
				namedFuncType = true
			}
		}
	}

	// A nil INTERFACE receiver panics at the statement (interfaceCalleeForm).
	interfaceCallee := v.interfaceMethodValue(deferStmt.Call.Fun)
	interfaceGroup := false

	if interfaceCallee {
		interfaceGroup, recvSnapshot = interfaceCalleeForm(paramCount, renderLambdaParams, variadicCallee)
	}

	if v.deferGoTypeParamThunkReceiver(deferStmt.Call, paramCount > 0 && renderLambdaParams || paramCount == 0 && (hasResults || variadicCallee)) {
		interfaceGroup, recvSnapshot = false, true
	}

	// A callee that is a function VALUE the thunk would read at unwind -- a call (`defer getf()("x", xs...)`), a field,
	// an element, a dereference, a package-level variable -- is read at the statement in Go: it takes the `ᴛ0` slot as
	// a spread's func value does (`defer(ᴛ0 => ᴛ0(), getv(), ref ᒐ)` at arity zero). The method-group form, and the
	// arity-0 trim to a group, already evaluate it at the statement; a multi-value spread's callee is
	// spreadLateOperand's. A local variable the statement copies is one too: the slot shows golib the function that is
	// deferred, which a thunk that captures it (`() => hʗ1()`) hides from a `recover` further down (GoFrame.RegisteredCall).
	if !recvSnapshot && (v.calleeIsLateValue(deferStmt.Call) || v.calleeIsCopiedValue(deferStmt.Call)) {
		if paramCount > 0 && renderLambdaParams || paramCount == 0 && (hasResults || namedFuncType || variadicCallee) {
			recvSnapshot, spreadCallee = true, true
		}
	}

	// A callee that RETURNS results does NOT need the temp-parameter form at arity N, and an
	// earlier cut of this file said it did. golib carries BOTH shapes of `defer` at every arity
	// with parameters -- `defer<T1, T2>(Action<T1, T2>, T1, T2, ref GoFrame)` and
	// `defer<T1, T2, TResult>(Func<T1, T2, TResult>, T1, T2, ref GoFrame)`, 17 Action forms and 16
	// Func forms in builtin.DeferRegistrations.cs -- so a result-returning callee passes as a bare
	// method group and the corpus has been compiling exactly that for months
	// (`defer(os.RemoveAll, @base, ref ᒐ)`, `defer(syscall.Close, fd, ref ᒐ)`).
	//
	// Arity ZERO is the real asymmetry and the arity-0 rung below is where it belongs: `defer` has
	// ONE nullary overload, `defer(Action, ref GoFrame)`, and no `Func<TResult>` form -- which is
	// why a nullary result-returning callee must be wrapped in a lambda and an arity-N one must not.
	//
	// The withdrawn rung was written to explain a CS0839 on a deferred syscall-funnel call, and it
	// explained nothing: that emission's empty argument slots came from convCallExpr intercepting
	// every funnel call ahead of the `callArgs` threading, which is fixed at the root in
	// convCallExpr now. The rung changed the malformed emission's SHAPE without filling a slot,
	// while rewriting six unrelated behavioral projects from a clean method group into a thunk that
	// costs a closure allocation per defer. Measured and withdrawn 2026-09-02; the overload table
	// is one grep and settles it, so check it before re-deriving this.

	// A CONSTANT argument renders inside the thunk's call instead of being captured, since it has the same
	// value whenever it is evaluated: `defer(() => fmt.Println("done"), ref ᒐ)` (goDeferConstArgs.go).
	var inlineConstArgs []bool

	if goDeferWideLiteral(deferStmt.Call) {
		recvSnapshot, spreadCallee = true, true
	}

	inlineConstArgs, renderLambdaParams = v.goDeferInlineForm(deferStmt.Call, renderLambdaParams, recvSnapshot)

	if paramCount > 0 {
		lambdaContext.callArgs = make([]string, paramCount)
		lambdaContext.renderParams = renderLambdaParams
		lambdaContext.inlineConstArgs = inlineConstArgs
	}

	result := strings.Builder{}
	wroteDecls := false

	savedCallSelector := v.deferGoCallSelector
	v.deferGoCallSelector, _ = ast.Unparen(deferStmt.Call.Fun).(*ast.SelectorExpr)

	// A Go func literal handed straight to defer is its own deferred function, and convFuncLit marks its lambda so the
	// file's record lists it (markDeferredClosureBody). Not the variadic form, whose thunk invokes the literal, so the
	// deferred function is the thunk; saved and restored, since the literal's body may hold a defer of its own.
	savedDeferredClosure := v.deferredClosureLit

	if funcLit, ok := ast.Unparen(deferStmt.Call.Fun).(*ast.FuncLit); ok && !renderLambdaParams {
		v.deferredClosureLit = funcLit
	} else {
		v.deferredClosureLit = nil
	}

	// A spread nested in an argument (`defer use(h() == f(g()))`) spills its results where Go evaluates them: into
	// the statement's prelude, with the operand hoists, so the eager argument reads the tuple temps. A method value's
	// receiver copy in an argument lands in the same prelude (deferGoArgSink), so the deferred call reads the copy.
	resultLiteral := v.resultLiteralCallee(deferStmt.Call)
	savedResultLiteral := v.deferGoResultLit
	v.deferGoResultLit = resultLiteral

	savedArgSink := v.deferGoArgSink
	savedArgumentHoist := v.hoistedDecls
	v.deferGoArgSink = lambdaContext.deferredDecls
	v.hoistedDecls = lambdaContext.deferredDecls
	callExpr := strings.TrimSpace(v.convCallExpr(deferStmt.Call, lambdaContext))
	v.hoistedDecls = savedArgumentHoist
	v.deferGoArgSink = savedArgSink
	v.deferGoCallSelector = savedCallSelector
	v.deferGoResultLit = savedResultLiteral

	v.deferredClosureLit = savedDeferredClosure

	// The receiver snapshot (see recvSnapshot): under the temp-parameter form the call renders as
	// `<receiver>.<method>(ᴛ1, …)`, so the receiver is exactly the text before the method name once that
	// known argument list is stripped — `Ꮡs.Value.cur` for a field, `Ꮡp.Value` for a pointer the value
	// method dereferences (Go copies `*p` at the defer statement too). The call is re-pointed at the
	// thunk's `ᴛ0` parameter. A rendering that does not split that way keeps the plain lambda.
	recvArg := ""

	if recvSnapshot {
		if head, ok := strings.CutSuffix(callExpr, v.thunkCallArgs(deferStmt.Call, paramCount)); ok {
			if spreadCallee {
				// The func value itself is the snapshot: `(ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2)`.
				recvArg = head
				callExpr = fmt.Sprintf("%s%d%s", TempVarMarker, 0, callExpr[len(head):])
			} else if dot := strings.LastIndex(head, "."); dot > 0 && isPlainIdentifier(head[dot+1:]) {
				if recvArg = v.promotedReceiverSnapshot(deferStmt.Call, head[:dot]); recvArg != "" {
					callExpr = fmt.Sprintf("%s%d%s", TempVarMarker, 0, callExpr[dot:])
				}
			}
		}

		if recvArg != "" && recvAddressOf != nil {
			recvArg = v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: recvAddressOf}, DefaultUnaryExprContext())
		} else if recvArg != "" {
			recvArg = v.deferGoReceiverCopy(deferStmt.Call, recvArg)

			if interfaceCallee {
				recvArg = nonNilInterface(recvArg)
			}
		}

		if recvArg != "" {
			if walk := v.deferGoPointerPromotedReceiver(deferStmt.Call); walk != "" {
				recvArg = walk
			}
		}
	}

	// A call through a shape witness passes its receiver as the static member's first argument, which is snapshot there.
	if recvArg == "" {
		recvArg, callExpr = v.witnessReceiverSnapshot(deferStmt.Call, callExpr)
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

	// Every registration names the frame it registers into — this function's own GoFrame local,
	// passed by reference because a ref struct cannot be captured (see goFrameOperations.go). The
	// arity-0 rung is one of the ladder like every other; the name carries no bang because there is
	// no longer a `defer`-named delegate parameter to disambiguate from.
	deferTarget := fmt.Sprintf(", ref %s);", v.goFrameName())

	// A callee that calls recover() must know this call is the deferred one (Go's direct-call rule, recoverForms.go):
	// the registration asks golib to mark the thread just before it runs.
	if packageDeferRecoverMarks[deferStmt] {
		deferTarget = fmt.Sprintf(", ref %s, recovers: true);", v.goFrameName())
	}

	// golib compares the function that asks for the mark with the one the defer names, so a marked func value is handed to it
	// as a delegate and not in a thunk's slot, which looks as the thunk of a named function with a func argument does.
	directCallee := ""

	if paramCount == 0 && spreadCallee && recvArg != "" && !variadicCallee && packageDeferRecoverMarks[deferStmt] {
		directCallee = v.deferredFuncValue(deferStmt.Call.Fun, recvArg)

		// The delegate of a defined func type is one of its underlying signature, so that signature's results count.
		if signature, ok := v.getType(deferStmt.Call.Fun, true).(*types.Signature); ok && directCallee != "" {
			hasResults = signature.Results().Len() > 0
		}
	}

	if paramCount == 0 {
		if (interfaceGroup || resultLiteral != nil || directCallee != "") && hasResults {
			result.WriteString("defer" + FuncValueMarker + "(") // golib's form for a func with a result
		} else {
			result.WriteString("defer(")
		}

		// A nullary deferred call on a POINTER-receiver method whose receiver is already a
		// pointer binds the BOX method group — the plain-call trim leaves the deref-alias form
		// (`Ꮡconf.Value.releaseSema`, net nss.go's `defer conf.releaseSema()`), a struct
		// VALUE against the [GoRecv] ref extension, which cannot create a delegate (CS1113).
		// `Ꮡconf.releaseSema` binds the ж<T> overload and captures the receiver at defer
		// time — exactly Go's binding.
		// The variadic-callee guard covers the box group too: a pointer-receiver variadic
		// method's box overload carries the same params parameter, so its group is exactly as
		// inconvertible as the plain one (`defer c.bump()` on `bump(deltas ...int)`).
		boxGroup := ""

		if !hasResults && !namedFuncType && !variadicCallee {
			boxGroup = v.pointerReceiverBoxMethodGroup(deferStmt.Call.Fun, false)
		}

		// The trim turns an invocation back into a method group, which golib's arity-0 `defer`
		// takes as its `Action`. A VARIADIC func literal has no method group to expose: what
		// convCallExpr produced is `((Actionꓸꓸꓸ<T>)(<literal>))()`, and trimming leaves the family
		// delegate itself, which is not an `Action` (CS1503) — and a VARIADIC named callee's
		// group carries the params parameter, inconvertible the same way. Keep the invocation
		// and let the lambda arm below wrap it.
		variadicLit := v.variadicFuncLitCallee(deferStmt.Call) != nil

		if directCallee != "" {
			callExpr = directCallee
		} else if recvArg != "" {
			callExpr = fmt.Sprintf("%s%d => %s%s, %s", TempVarMarker, 0, v.thunkBodySentinel(), callExpr, recvArg)
		} else if recvSnapshot {
			callExpr = "() => " + v.thunkBodySentinel() + callExpr
		} else if boxGroup != "" {
			callExpr = boxGroup
		} else if (!hasResults || interfaceGroup || resultLiteral != nil) && !namedFuncType && !variadicLit && !variadicCallee && strings.HasSuffix(callExpr, "()") {
			callExpr = strings.TrimSuffix(callExpr, "()")
		} else {
			callExpr = "() => " + v.thunkBodySentinel() + callExpr
		}

		result.WriteString(callExpr)
		result.WriteString(deferTarget)
	} else {
		result.WriteString("defer(")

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

			// The wrapper of `defer panic(v)` carries Go's name for it, which a traceback shows. C# takes an attribute
			// only ahead of a parenthesized parameter list.
			thunkName := panicThunkGoName(deferStmt)

			if thunkName != "" {
				result.WriteString("[GoFunc(" + csharpStringLiteral(thunkName) + ")] ")
			}

			if eagerCount+1-firstParam != 1 || thunkName != "" {
				result.WriteRune('(')
			}

			for i := firstParam; i <= eagerCount; i++ {
				if i > firstParam {
					result.WriteString(", ")
				}

				result.WriteString(fmt.Sprintf("%s%d", TempVarMarker, i))
			}

			if eagerCount+1-firstParam != 1 || thunkName != "" {
				result.WriteRune(')')
			}

			result.WriteString(" => ")
			result.WriteString(v.thunkBodySentinel())
			callExpr = v.heldByThunk(callExpr)
		} else {
			// A matching-arity pointer-receiver method group has the same CS1113 as the
			// nullary form (see above) — bind the BOX overload here too. A method WITH results
			// takes it as well: golib's arity-N defer has Func overloads, and the deref-alias
			// group (klog's `defer out.Write(b)` as `Ꮡout.Value.Write`) makes no delegate.
			if boxGroup := v.pointerReceiverBoxMethodGroup(deferStmt.Call.Fun, true); boxGroup != "" {
				callExpr = boxGroup
			}

			// The callee VALUE itself is handed to golib's `defer`, whose overloads take the structural
			// Action/Func delegates; a defined func type is a delegate of its own (database/sql's
			// `defer release(err)` through a releaseConn), so it converts to its underlying signature's.
			if funType := v.getType(deferStmt.Call.Fun, false); funType != nil {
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

		if len(eagerArgs) > goDeferMaxValues {
			eagerArgs = []string{"(" + strings.Join(eagerArgs, ", ") + ")"}
		}

		if len(eagerArgs) > 0 {
			result.WriteString(", ")
			result.WriteString(strings.Join(eagerArgs, ", "))
		}

		result.WriteString(deferTarget)
	}

	v.outputBuilder.WriteString(result.String())
}

// multiValueSpreadArity reports how many results a deferred/spawned call's SOLE argument
// spreads into the callee's parameter list — `defer f(g())` with `g` returning (int, string)
// — and 0 for every other shape. Go permits the spread ONLY when the multi-value call is the
// call's one and only argument, so the test is exactly that: one argument, itself a call,
// whose type is a tuple of more than one result.
//
// The shape needs the TEMP-PARAMETER form and a component-wise thunk body: C# has no splat, so
// the eager argument is the tuple itself (`g()`, evaluated once at the defer/go statement,
// which is Go's rule) and the thunk spreads its components when it runs (see convExprList's
// substitution site, the one place a deferred call's arguments are captured).
func (v *Visitor) multiValueSpreadArity(call *ast.CallExpr) int {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return 0
	}

	innerCall, isCall := ast.Unparen(call.Args[0]).(*ast.CallExpr)

	if !isCall {
		return 0
	}

	tuple, isTuple := v.getExprType(innerCall).(*types.Tuple)

	if !isTuple || tuple.Len() < 2 {
		return 0
	}

	return tuple.Len()
}

func (v *Visitor) getFunctionParamCount(expr ast.Expr) int {
	tv, ok := v.info.Types[expr]

	if !ok {
		return 0
	}

	sig, ok := tv.Type.Underlying().(*types.Signature)

	if !ok {
		return 0
	}

	// Do not compare parameter counts when variadic parameters exist
	if sig.Variadic() {
		return -1
	}

	return sig.Params().Len()
}

// goDeferValueToInterfaceArg reports whether a go or defer call passes a VALUE argument to an INTERFACE
// parameter: a non-interface argument whose C# form is a value type (a named or basic number, a string, a
// struct, an array, a slice, a map, a channel) where the parameter is an interface or `any`. The method-group
// form infers its delegate from the ARGUMENT types (`defer(AppendInvoke, Ꮡerr, (RemoveAll)dir, ref ᒐ)` asks for
// `Action<ж<error>, RemoveAll>`), and C# converts a method group only through identity or reference
// conversions, never a boxing one, so the group does not match (CS0123, go.uber.org/multierr's
// ExampleAppendInvoke; the non-constant case C2 seat #33 left open). The temp-param form keeps the argument
// eager and converts it at the call, as an ordinary call does. A pointer, func or interface argument is a
// reference type (a pointer to an interface parameter arrives already wrapped in its adapter class), so it is
// not counted. A type parameter is a value at the CLR (no reference conversion to object), so it counts: a
// constrained T is passed as the T itself (Action<T>), and an unconstrained one takes the same form for one rule
// rather than leaning on which conversion the argument renderer chose. A constant argument is counted like any
// value: a package function with one already takes the thunk form (goDeferInlineForm), and a method now takes it
// too, its constants moving into the thunk. Only a method group is counted: a func literal or a func value is a
// delegate whose own type converts the argument.
func (v *Visitor) goDeferValueToInterfaceArg(call *ast.CallExpr) bool {
	// Only a METHOD GROUP is affected: a function or a method named directly (possibly instantiated). A func
	// VALUE (a variable, a field, a call result) is already a delegate, whose own type fixes the parameter
	// types, so `goǃ(fʗ1, (@string)"via func value")` converts the argument at the call and keeps its form.
	fun := ast.Unparen(call.Fun)

	switch index := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(index.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(index.X)
	}

	var callee types.Object

	switch name := fun.(type) {
	case *ast.Ident:
		callee = v.info.Uses[name]
	case *ast.SelectorExpr:
		callee = v.info.Uses[name.Sel]
	}

	function, isFunc := callee.(*types.Func)

	if !isFunc {
		return false
	}

	// A GENERIC function's group carries its type arguments, `show<@string>`, and so one parameter list. An argument of
	// a defined type, `type names []string` for a `[]T`, asks for `Action<names>`, which that list does not fit (CS0123,
	// J442). C# fits a plain function's group to the parameter's own type.
	generic := function.Signature().TypeParams().Len() > 0

	sig, ok := v.getType(call.Fun, false).(*types.Signature)

	if !ok {
		if t := v.getType(call.Fun, false); t != nil {
			sig, ok = t.Underlying().(*types.Signature)
		}
	}

	if !ok || sig == nil || sig.Variadic() || sig.Params().Len() != len(call.Args) {
		return false
	}

	for i, arg := range call.Args {
		paramType := sig.Params().At(i).Type()

		if _, isIface := paramType.Underlying().(*types.Interface); !isIface {
			if generic && definedTypeDiffers(v.info.TypeOf(arg), paramType) {
				return true
			}

			continue
		}

		argType := v.info.TypeOf(arg)

		if argType == nil || types.Identical(argType, paramType) {
			continue
		}

		// A type parameter's Underlying is its constraint interface, which the switch below would skip.
		if _, isTypeParam := types.Unalias(argType).(*types.TypeParam); isTypeParam {
			return true
		}

		switch t := argType.Underlying().(type) {
		case *types.Interface, *types.Pointer, *types.Signature:
			continue
		case *types.Basic:
			if t.Info()&types.IsUntyped != 0 || t.Kind() == types.UnsafePointer {
				continue
			}
		}

		return true
	}

	return false
}

// definedTypeDiffers reports whether an argument and its parameter are two C# types that Go assigns to one another without a
// conversion: one of them a defined type, over a slice, a map, an array or a struct. A func is converted to the parameter's
// delegate where the argument is written, a channel is the same C# type under both, and a pointer keeps its own form.
func definedTypeDiffers(argType, paramType types.Type) bool {
	if argType == nil || types.Identical(argType, paramType) || !types.Identical(argType.Underlying(), paramType.Underlying()) {
		return false
	}

	switch argType.Underlying().(type) {
	case *types.Slice, *types.Map, *types.Array, *types.Struct:
		return true
	}

	return false
}

// pointerReceiverBoxMethodGroup renders `X.M` as a BOX-bound method group for a nullary
// defer/go call whose method has a POINTER receiver and whose receiver ident is already
// pointer-typed (`defer conf.releaseSema()` with `conf *resolverConfig`): the plain call
// render deref-aliases the receiver (`Ꮡconf.Value.releaseSema()`), whose method-group
// trim is a struct VALUE against the [GoRecv] ref extension (CS1113). The box form binds
// the ж<T> overload and captures the receiver when the delegate is created — Go's
// binding time. Non-ident receivers keep the existing emission. allowResults admits a
// result-returning method, for the one caller whose delegate may be a Func: a deferred
// call with its arguments (golib's arity-N defer overloads).
func (v *Visitor) pointerReceiverBoxMethodGroup(fun ast.Expr, allowResults bool) string {
	selectorExpr, ok := fun.(*ast.SelectorExpr)

	if !ok {
		return ""
	}

	funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func)

	if !ok {
		return ""
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.Recv() == nil {
		return ""
	}

	// A result-returning method group is a Func<...>, which neither defer(Action) nor
	// go(Action) accepts - those keep the lambda form. A deferred call WITH arguments
	// binds defer<T.., TResult>(Func<T.., TResult>), so its caller allows results.
	if !allowResults && sig.Results() != nil && sig.Results().Len() > 0 {
		return ""
	}

	recvPtr, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer)

	if !isPtrRecv {
		return ""
	}

	recvType := v.getType(selectorExpr.X, false)

	if recvType == nil {
		return ""
	}

	methodSel := "." + v.convIdent(selectorExpr.Sel, v.getSelIdentContext(selectorExpr))

	if group := v.pointerPromotedBoxGroup(selectorExpr, methodSel); group != "" {
		return group
	}

	// The receiver is ALREADY a pointer (`defer conf.releaseSema()` with `conf *resolverConfig`):
	// an ident whose box is `Ꮡ`+name. A PROMOTED method (net's `defer zc.Unlock()` — Unlock on the
	// embedded sync.RWMutex) has no extension on the OUTER box type (CS1061), so only a method
	// declared DIRECTLY on the pointee takes the box group.
	if xPtr, alreadyPtr := types.Unalias(recvType).(*types.Pointer); alreadyPtr {
		identX, ok := selectorExpr.X.(*ast.Ident)

		if !ok {
			return ""
		}

		if !types.Identical(recvPtr.Elem(), xPtr.Elem()) && !v.promotedEntryReceiver(xPtr.Elem(), funcObj) {
			return ""
		}

		ptrContext := DefaultIdentContext()
		ptrContext.isPointer = true

		return v.convIdent(identX, ptrContext) + methodSel
	}

	// The receiver is a VALUE whose type is exactly the pointer-receiver's pointee — Go auto-takes
	// its address (`defer b.deck.reset()`, `deck pcDeck` a value field, `reset` a `*pcDeck` method;
	// runtime/pprof, database/sql, log/slog). The plain render deref-aliases the field to a value
	// (`Ꮡb.Value.deck`), whose method-group trim binds the `[GoRecv] ref` extension (CS1113).
	// Render `&receiver` through the address machinery — a boxed base gives an aliasing field-ref
	// `Ꮡb.of(T.Ꮡdeck)`, an escaping value local gives its box `Ꮡx`, a plain value gives the
	// `Ꮡ(value)` copy — then bind the method; the ж<T> overload forms a valid delegate captured at
	// defer time. Restricted to a NAMED value type (its RecvGenerator box overload exists) matching
	// the pointee exactly (a promoted/embedded method has no box extension on this type) -- except a defined type over
	// a named struct, whose promoted methods are entries of its own (definedTypePromotedForwarders.go), and a value whose
	// box forwards the method past an embed hidden from here (boxForwardsPastHiddenEmbed).
	if !types.Identical(recvPtr.Elem(), recvType) && !v.promotedEntryReceiver(recvType, funcObj) && !v.boxForwardsPastHiddenEmbed(selectorExpr) {
		return ""
	}

	// An alias is the type it names: `type Buf = bytes.Buffer`, `defer b.Reset()`.
	if _, ok := types.Unalias(recvType).(*types.Named); !ok {
		return ""
	}

	addr := v.convUnaryExpr(&ast.UnaryExpr{Op: token.AND, X: selectorExpr.X}, DefaultUnaryExprContext())

	if addr == "" {
		return ""
	}

	return addr + methodSel
}

// boxForwardsPastHiddenEmbed reports whether a pointer-receiver method is promoted to a VALUE receiver through value
// embeds only, one of them another package's unexported struct: `defer c.Close()` with `var c low.Conn`,
// `type Conn struct{ base }` and Close on *base. No walk can name `base` from here, so the plain call has no hop to end
// on, and its group binds the `ref` forwarder of the struct (`Ꮡc.Value.Close`: CS1113, and CS1503 with arguments). The
// struct's box has a forwarder too, which the method value `c.Close` binds: `Ꮡc.Close`.
func (v *Visitor) boxForwardsPastHiddenEmbed(selectorExpr *ast.SelectorExpr) bool {
	sel := v.info.Selections[selectorExpr]

	if sel == nil || sel.Kind() != types.MethodVal {
		return false
	}

	path, crossesPointer := promotedPath(sel)

	return !crossesPointer && firstForeignUnexportedHop(v.pkg, path) >= 0
}

// pointerPromotedBoxGroup binds a pointer-receiver method PROMOTED through an embedded pointer to that pointer's box:
// `defer o.Move(7)` with `type outer struct{ *point }` and `Move` on `*point` is `defer(oʗ1.point.Move, …)`. Go evaluates
// the method value's receiver, the embedded pointer, at the statement, and the delegate binds the ж<point> overload there.
// The outer value has no box overload to bind (CS1503 with CS1620 and CS1615 for `oʗ1.Move`, CS1113 at arity zero), and
// through a pointer to the outer struct the deref-alias group (`op.Value.Move`) has none either. Each embed on the way is
// walked by name, a pointer embed before the last dereferenced (crossPackagePromotionHop). An unexported embed of another
// package, which C# keeps internal, is skipped where Go promotes the next, exported, embed onto the struct holding it
// (nameablePromotionPath): `hʗ1.Chain.Value.Tally.Plus` over `type Chain struct{ link }`, `type link struct{ *Tally }`.
// Where it is not, the box is one of the struct that holds the unexported embed (lastPointerEmbedBox). "" for any other selection.
func (v *Visitor) pointerPromotedBoxGroup(selectorExpr *ast.SelectorExpr, methodSel string) string {
	if box := v.pointerMethodFinalBox(selectorExpr, false); box != "" {
		return v.nilCheckedFinalBox(selectorExpr, box) + methodSel
	}

	return ""
}

// pointerPromotedBox renders the embedded pointer a pointerPromotedBoxPath method is called on, walked from the
// receiver expression as pointerPromotedBoxGroup names it (`oʗ1.point`, `op.Value.point`). The temp-parameter form of
// a deferred or spawned call takes it as the thunk's `ᴛ0` (deferGoPointerPromotedReceiver), so a method with a result,
// whose group no nullary `defer` takes, still binds the pointer at the statement. "" for any other selection.
func (v *Visitor) pointerPromotedBox(selectorExpr *ast.SelectorExpr) string {
	if pointerPromotedBoxPath(v.info.Selections[selectorExpr]) == nil {
		return ""
	}

	return v.pointerPromotedBoxFrom(selectorExpr, v.convExpr(selectorExpr.X, nil))
}

// pointerPromotedBoxFrom is pointerPromotedBox from a receiver expression already rendered as base, which a method
// value's receiver temp renders at its hoist site.
func (v *Visitor) pointerPromotedBoxFrom(selectorExpr *ast.SelectorExpr, base string) string {
	return v.lastPointerEmbedBox(selectorExpr, base, pointerPromotedBoxPath(v.info.Selections[selectorExpr]), nil)
}

// lastPointerEmbedBox renders the embedded pointer that ends path, a promotion path's prefix through a pointer embed,
// walked from the receiver expression rendered as base: each hop by name, and an exported field Go promotes past
// another package's unexported embed in that embed's place (nameablePromotionPath). "" when the walk cannot name that
// pointer. below is the value embed under it on the way to the method, if any.
func (v *Visitor) lastPointerEmbedBox(selectorExpr *ast.SelectorExpr, base string, path []*types.Var, below *types.Var) string {
	if len(path) == 0 || base == "" {
		return ""
	}

	last := path[len(path)-1]
	xType := v.info.TypeOf(selectorExpr.X)
	walked := v.nameablePromotionPath(xType, path)
	_, xIsPtr := types.Unalias(xType).Underlying().(*types.Pointer)

	// Past an embed that nothing here can name, the box is one of a copy of the struct that holds it. The copy keeps the
	// pointer, and the struct's own forwarder calls the method on it; the pointers above that one are bound below the copy.
	if len(walked) == 0 || walked[len(walked)-1] != last {
		hidden := v.hiddenPointerPath(xType, path)

		if hidden == nil {
			return ""
		}

		holder := boundHiddenEmbed(crossPackagePromotionHop(base, xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X), xType, walked), hidden[:len(hidden)-1], xType, path)

		// Go takes the address of a value below the pointer here, and panics where that is nil.
		if below != nil {
			hidden = append(slices.Clone(hidden), below)
			holder = fmt.Sprintf("builtin.nonnilEmbed(%s, %s)", holder, hiddenEmbedNames(hidden, xType, path))
		}

		return fmt.Sprintf("%s(%s)", AddressPrefix, holder)
	}

	owner := xType

	if len(walked) > 1 {
		owner = walked[len(walked)-2].Type()
	}

	walk := crossPackagePromotionHop(base, xIsPtr && !v.exprIsDerefAliasedPointer(selectorExpr.X), xType, walked[:len(walked)-1])
	name := getCoreSanitizedIdentifier(last.Name())

	if fieldCollidesWithOwnerType(last.Name(), owner) {
		name = typeCollidingFieldName(name)
	}

	return walk + "." + name
}

// pointerMethodFinalBox renders, at the statement, the receiver of a POINTER-receiver method promoted through a pointer:
// the box of the LAST pointer on its path. Go evaluates every pointer on the path there, and a value embed below the
// last one lies at a fixed place in that pointer's pointee, so the method's promoted forwarder on the box reaches the
// value Go's call does. The box is the embedded pointer the method is declared on (pointerPromotedBox), or the one a
// value embed holding the method lies below: `t.ptrThenValue.Value.midv` for `defer t.Show()` over
// `type twoPtrValue struct{ *ptrThenValue }`, `type ptrThenValue struct{ *midv }`, `type midv struct{ point }` with
// Show on *point; or the receiver variable's own pointer when no embed is one. A deferred or spawned call whose only
// pointer embed lies above a value tail of its own package renders that walk in the call itself
// (`Ꮡop.Value.midv.of(midv.Ꮡpoint).Show()`), whose method group binds it, so "" leaves that call as it is unless
// allHops is set: for a method value, and for a receiver variable a later write can re-point
// (liveReceiverRootChanges). "" for any other selection. Where the walk to the box would name another package's
// unexported embed, the box is one of the struct that holds that embed (lastPointerEmbedBox).
func (v *Visitor) pointerMethodFinalBox(selectorExpr *ast.SelectorExpr, allHops bool) string {
	return v.pointerMethodFinalBoxFrom(selectorExpr, v.convExpr(selectorExpr.X, nil), allHops)
}

// pointerMethodFinalBoxFrom is pointerMethodFinalBox from a receiver expression already rendered as base.
func (v *Visitor) pointerMethodFinalBoxFrom(selectorExpr *ast.SelectorExpr, base string, allHops bool) string {
	if box := v.pointerPromotedBoxFrom(selectorExpr, base); box != "" {
		return box
	}

	path, lastPtr := pointerMethodValueTail(v.info.Selections[selectorExpr])

	if path == nil || base == "" {
		return ""
	}

	// The call's own walk names every hop of a path in this package; one past another package's unexported embed calls
	// the forwarder of the struct holding it, which reads the pointers when the call runs.
	if !allHops && promotedPointerEmbedCount(path) < 2 && firstForeignUnexportedHop(v.pkg, path) < 0 {
		return ""
	}

	if lastPtr >= 0 {
		box := v.lastPointerEmbedBox(selectorExpr, base, path[:lastPtr+1], path[lastPtr+1])

		if box != "" && v.promotedBindCanPanic(selectorExpr) {
			return v.valueEmbedAddress(box, path[lastPtr].Type(), path[lastPtr+1:])
		}

		return box
	}

	// No embed is a pointer: the receiver expression is, and its box is the receiver.
	if _, xIsPtr := types.Unalias(v.info.TypeOf(selectorExpr.X)).Underlying().(*types.Pointer); !xIsPtr {
		return ""
	}

	if v.exprIsDerefAliasedPointer(selectorExpr.X) {
		ident, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident)

		if !isIdent {
			return ""
		}

		base = v.pointerIdentBox(ident)
	}

	if v.promotedBindCanPanic(selectorExpr) {
		return v.valueEmbedAddress(base, v.info.TypeOf(selectorExpr.X), path)
	}

	return base
}

// nilCheckedFinalBox is box, the pointerMethodFinalBox of a selection, where the program binds the method and does not call
// it at once: `var recvʗ1 = t.mid.nilcheck();` for `f := t.Show` over `type top struct{ *mid }`, `type mid struct{ midv }`
// with Show on *midv. Go's receiver is the address of the value embed below the pointer, `&t.mid.midv`, which panics there
// when the pointer is nil. A path that ends at the pointer itself binds a nil receiver, as Go does, and needs no check. Where
// every hop has a name the box is the embed's own address, which panics by itself (promotedBindCanPanic); the check is for a
// path below another package's unexported embed.
func (v *Visitor) nilCheckedFinalBox(selectorExpr *ast.SelectorExpr, box string) string {
	if path, _ := pointerMethodValueTail(v.info.Selections[selectorExpr]); path == nil || box == "" || firstForeignUnexportedHop(v.pkg, path) < 0 {
		return box
	}

	return box + ".nilcheck()"
}

// promotedBindCanPanic reports whether binding the POINTER method selectorExpr selects can panic because a value embed
// lies below a pointer: `o.m` over `type outer struct{ part }` is `(&o.part).m`, which Go evaluates where the func value
// is made, and there a nil o panics. The box of o alone would bind, and fail when the func is called. False where a hop
// cannot be named from here (testing.T's `common`): that func value still fails at its call.
func (v *Visitor) promotedBindCanPanic(selectorExpr *ast.SelectorExpr) bool {
	path, lastPtr := pointerMethodValueTail(v.info.Selections[selectorExpr])

	return path != nil && firstForeignUnexportedHop(v.pkg, path) < 0 &&
		(lastPtr >= 0 || isPointer(v.info.TypeOf(selectorExpr.X)) && v.pointerCanBeNil(selectorExpr.X))
}

// valueEmbedAddress renders the box of the embed at the end of path, a chain of value embeds, from the box of the struct
// that pointer points to: `o.of(outer.Ꮡpart)`.
func (v *Visitor) valueEmbedAddress(box string, pointer types.Type, path []*types.Var) string {
	owner := promotionDeref(pointer)

	for _, hop := range path {
		ownerTypeName := convertToCSTypeName(v.getAliasQualifiedTypeName(owner, false))
		box = fmt.Sprintf("%s.of(%s.%s%s)", box, v.boxAccessorType(ownerTypeName, "", owner), AddressPrefix,
			removeLeadingSanitizationMarker(embedHopName(hop, owner)))
		owner = hop.Type()
	}

	return box
}

// pointerMethodFinalBoxType is the type of the box pointerMethodFinalBox renders for a selection.
func (v *Visitor) pointerMethodFinalBoxType(selectorExpr *ast.SelectorExpr) types.Type {
	sel, xType := v.info.Selections[selectorExpr], v.info.TypeOf(selectorExpr.X)
	path := pointerPromotedBoxPath(sel)

	if tail, lastPtr := pointerMethodValueTail(sel); path == nil && tail != nil {
		if v.promotedBindCanPanic(selectorExpr) {
			return types.NewPointer(tail[len(tail)-1].Type())
		}

		if lastPtr >= 0 {
			path = tail[:lastPtr+1]
		}
	}

	if path == nil {
		return xType
	}

	// The struct that the walk stops at, past which lastPointerEmbedBox cannot name an embed.
	if walked := nameablePromotionPath(v.pkg, xType, path); len(walked) == 0 {
		return types.NewPointer(promotionDeref(xType))
	} else if stop := walked[len(walked)-1]; stop != path[len(path)-1] {
		return types.NewPointer(promotionDeref(stop.Type()))
	}

	return path[len(path)-1].Type()
}

// pointerMethodValueTail returns the promotion path of a POINTER-receiver method declared on a VALUE embed that the path
// crosses a pointer to reach, and the index of the last pointer embed on it (-1 when only the receiver expression is a
// pointer); nil for any other selection.
func pointerMethodValueTail(sel *types.Selection) ([]*types.Var, int) {
	sig := methodValueSignature(sel)

	if sig == nil || types.IsInterface(sig.Recv().Type()) {
		return nil, -1
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); !isPtrRecv {
		return nil, -1
	}

	path := promotedPathCrossingPointer(sel)

	if len(path) == 0 {
		return nil, -1
	}

	lastPtr := -1

	for i, field := range path {
		if _, isPtr := types.Unalias(field.Type()).(*types.Pointer); isPtr {
			lastPtr = i
		}
	}

	if lastPtr == len(path)-1 {
		return nil, -1
	}

	return path, lastPtr
}

// promotedPointerEmbedCount counts the pointer embeds on a promotion path.
func promotedPointerEmbedCount(path []*types.Var) int {
	count := 0

	for _, field := range path {
		if _, isPtr := types.Unalias(field.Type()).(*types.Pointer); isPtr {
			count++
		}
	}

	return count
}

// deferCalleeValueReceiverMethod returns the signature of a deferred call's callee when it is a method VALUE
// with a VALUE receiver of a non-interface type, reached on a value: the method emits as a C# extension over
// a value type, which no delegate can be created from (CS1113), so the call cannot hand golib's defer a method
// group, and the receiver is the value Go copies at the defer statement. Nil for every other callee.
func (v *Visitor) deferCalleeValueReceiverMethod(call *ast.CallExpr) *types.Signature {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !ok {
		return nil
	}

	funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func)

	if !ok {
		return nil
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.Recv() == nil {
		return nil
	}

	_, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer)

	if isPtrRecv || types.IsInterface(sig.Recv().Type()) {
		return nil
	}

	// A method VALUE only: a method EXPRESSION (`T.M(x)`) has a type before the dot, not a receiver, and
	// keeps its existing emission. An implicitly dereferenced pointer (`p.M()` with `p *T`) qualifies:
	// its receiver text is the dereference, which the snapshot copies.
	if selection, ok := v.info.Selections[selectorExpr]; !ok || selection.Kind() != types.MethodVal {
		return nil
	}

	return sig
}

// deferReceiverIsIdentifier reports whether a deferred method call's receiver is a plain identifier reached
// without an implicit dereference that the capture hoist copies at the defer statement already. One the lambda reads
// live is not (identReadLiveInLambda): `go n.send(ch); n = -1000` sent -1000 for a named int n. Nor is a method
// promoted through a pointer, whose copy is the embed and not the identifier (deferGoPointerPromotedReceiver).
func (v *Visitor) deferReceiverIsIdentifier(call *ast.CallExpr) bool {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !ok {
		return false
	}

	ident, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident)

	if !isIdent || v.identReadLiveInLambda(ident) {
		return false
	}

	selection, ok := v.info.Selections[selectorExpr]

	return ok && !selection.Indirect() && pointerPromotedValuePath(selection) == nil
}

// identReadLiveInLambda reports whether a lambda that names ident reads the variable when it runs rather than a copy
// the capture hoist takes ahead of the statement: a package-level variable (a static, never captured), a local the
// capture analysis leaves to C#'s own capture (a basic-typed value that does not escape, see shouldCapture), and a
// local already referenced through its box. A closure must see later writes, so for it that is right; a method value's
// receiver is copied where Go evaluates it, so a lambda standing for one must not read it live.
func (v *Visitor) identReadLiveInLambda(ident *ast.Ident) bool {
	varObj, ok := v.info.ObjectOf(ident).(*types.Var)

	if !ok {
		return false
	}

	if varObj.Pkg() != nil && varObj.Parent() == varObj.Pkg().Scope() {
		return true
	}

	if v.isLambdaBoxRefVar(varObj) {
		return true
	}

	if _, isBasic := varObj.Type().Underlying().(*types.Basic); isBasic {
		return !v.identEscapesHeap[varObj]
	}

	// A func-typed variable is copied only when it escapes (capturedLambdaVarRequiresCopy takes no func type), which a
	// local does (an inherently-heap type) and a parameter, a receiver or a named result does not: `peek := v.Peek;
	// v = g` on a parameter `v NF` called g.
	if _, isFunc := varObj.Type().Underlying().(*types.Signature); isFunc {
		return !v.identEscapesHeap[varObj]
	}

	return false
}

// lateReceiver describes the receiver of a deferred or spawned method VALUE that deferGoLateReceiver selects.
type lateReceiver struct {
	sig       *types.Signature
	x         ast.Expr
	addressed bool
}

// deferGoLateReceiver selects a deferred or spawned call `X.M(…)` whose callee is a method VALUE with an INTERFACE
// or POINTER receiver and whose receiver expression X is not a plain identifier: an array, slice or map element,
// a field, a dereference or a call result (`defer c[i].Close()`, `defer res.Body.Close()`, `go Client(c,
// cfg).Handshake()`). Go evaluates X at the statement. `addressed` marks a pointer method on an addressable VALUE
// (`defer v[i].Close()` on a `[N]conn`): Go evaluates `&v[i]` there, so the call sees a later write to the
// element through that address. Nil for every other callee: a value receiver is deferCalleeValueReceiverMethod's,
// an identifier is copied by the capture hoist, and an addressed receiver keeps its existing emission when its
// box has no method extension (a method promoted through an embedded field, unless that field is hidden from here:
// boxForwardsPastHiddenEmbed) or the address would bind a copy
// (another package's variable, the documented cross-package limitation).
func (v *Visitor) deferGoLateReceiver(call *ast.CallExpr) *lateReceiver {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !ok {
		return nil
	}

	selection, ok := v.info.Selections[selectorExpr]

	if !ok || selection.Kind() != types.MethodVal {
		return nil
	}

	// A pointer method promoted through an embedded pointer is called on that pointer, which Go evaluates at the
	// statement on any receiver expression, an identifier too: its capture copy shares a pointer that holds the embed
	// (`defer op.Get()` with `op *outer`, or `m.Get()` two pointer embeds down). The method group binds it
	// (pointerPromotedBoxGroup); the lambda form takes it as the snapshot (deferGoPointerPromotedReceiver). So is a
	// pointer method on a VALUE embed below a pointer embed, called on that value's address: `defer op.Show()` with
	// `type ptrThenValue struct{ *midv }`, `type midv struct{ point }` takes `Ꮡop.Value.midv.of(midv.Ꮡpoint)` there.
	if pointerPromotedBoxPath(selection) != nil || pointerMethodBelowPointerEmbed(selection) {
		if sig, isSig := selection.Obj().Type().(*types.Signature); isSig {
			return &lateReceiver{sig: sig, x: selectorExpr.X}
		}
	}

	// The receiver is a variable a later write can re-point while the thunk reads it when it runs: a parameter, receiver
	// or named result reassigned or addressed in the function, or a package variable (liveReceiverRootChanges). Go reads
	// it at the statement: `defer o.Get(); o = other` calls Get on the first o.
	if ident, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident); isIdent {
		if v.liveReceiverRootChanges(ident) {
			if sig, isSig := selection.Obj().Type().(*types.Signature); isSig && sig.Recv() != nil {
				if recvIsPointerOrInterface(sig, v.info.TypeOf(ident)) {
					return &lateReceiver{sig: sig, x: selectorExpr.X}
				}
			}
		}

		return nil
	}

	funcObj, ok := v.info.ObjectOf(selectorExpr.Sel).(*types.Func)

	if !ok {
		return nil
	}

	sig, ok := funcObj.Type().(*types.Signature)

	if !ok || sig.Recv() == nil {
		return nil
	}

	if types.IsInterface(sig.Recv().Type()) {
		return &lateReceiver{sig: sig, x: selectorExpr.X}
	}

	recvPtr, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer)

	if !isPtrRecv {
		return nil
	}

	xType := v.info.TypeOf(selectorExpr.X)

	if xType == nil {
		return nil
	}

	if _, xIsPtr := xType.Underlying().(*types.Pointer); xIsPtr {
		return &lateReceiver{sig: sig, x: selectorExpr.X}
	}

	if v.promotedThroughValueEmbeds(selectorExpr) {
		return &lateReceiver{sig: sig, x: selectorExpr.X}
	}

	if _, named := types.Unalias(xType).(*types.Named); !named || !types.Identical(recvPtr.Elem(), xType) && !v.boxForwardsPastHiddenEmbed(selectorExpr) || v.rootedInOtherPackage(selectorExpr.X) {
		return nil
	}

	return &lateReceiver{sig: sig, x: selectorExpr.X, addressed: true}
}

// promotedThroughValueEmbeds reports whether a pointer-receiver method is promoted to a VALUE receiver expression, not a
// plain identifier, through value embeds that can all be named from here: `defer s[i].Flush()` with
// `type conn struct{ base }` and Flush on *base. The call is written on the embed's own box,
// `Ꮡ(s, i).of(conn.Ꮡbase).Flush()`, so that box is the receiver the thunk saves at the statement, where Go evaluates
// `&s[i].base`.
func (v *Visitor) promotedThroughValueEmbeds(selectorExpr *ast.SelectorExpr) bool {
	if _, isIdent := ast.Unparen(selectorExpr.X).(*ast.Ident); isIdent || v.rootedInOtherPackage(selectorExpr.X) {
		return false
	}

	sig := methodValueSignature(v.info.Selections[selectorExpr])

	if sig == nil {
		return false
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); !isPtrRecv {
		return false
	}

	path, crossesPointer := promotedPath(v.info.Selections[selectorExpr])

	return len(path) > 0 && !crossesPointer && firstForeignUnexportedHop(v.pkg, path) < 0
}

// promotedReceiverSnapshot is the text of a deferred or spawned call's receiver the thunk saves as its `ᴛ0`, given the text
// the call is made on. A promotedThroughValueEmbeds call is made on the embed's box, `….of(conn.Ꮡbase)`, which is what Go
// saves. Written any other way (`(~c).Flush()` for `(*c).Flush()`, `pa.at<conn>(i).Flush()` through a pointer to an
// array) it is saved as the method value `x.M` binds it, the address of x (methodValueReceiverAddress), and "" says that
// this address is a copy's, which would take the method's writes. Any other receiver is saved as it is written.
func (v *Visitor) promotedReceiverSnapshot(call *ast.CallExpr, receiver string) string {
	selectorExpr, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !ok || !v.promotedThroughValueEmbeds(selectorExpr) {
		return receiver
	}

	if view := strings.LastIndex(receiver, ".of("); view > 0 && strings.HasSuffix(receiver, ")") && strings.Count(receiver[view:], "(") == strings.Count(receiver[view:], ")") {
		return receiver
	}

	if address := v.methodValueReceiverAddress(selectorExpr); !receiverAddressIsCopyBox(address, false) {
		return address
	}

	return ""
}

// recvIsPointerOrInterface reports whether a method's receiver is the VALUE of a receiver variable of type xType: an
// interface method, or a pointer method on a pointer variable. A pointer method on an addressable value variable is
// called on the variable's address, which a later write does not move, and a value method's copy is
// deferCalleeValueReceiverMethod's.
func recvIsPointerOrInterface(sig *types.Signature, xType types.Type) bool {
	if types.IsInterface(sig.Recv().Type()) {
		return true
	}

	if _, isPtrRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer); !isPtrRecv || xType == nil {
		return false
	}

	_, xIsPtr := types.Unalias(xType).Underlying().(*types.Pointer)

	return xIsPtr
}

// liveReceiverRootChanges reports whether a deferred, spawned or method-value receiver variable can hold another value
// when the call runs than at the statement, where the converted thunk reads the variable itself rather than a capture
// copy: a package variable, which any function the body calls may write, and a parameter, receiver or named result of
// the function that is assigned, incremented, addressed or assigned by a range clause anywhere in it (paramReassigned;
// its closures included), and a named result of a function with a return that has operands, which assigns it before
// the deferred calls run (namedResultAssignedByReturn). A local the capture hoist copies at the statement is never one;
// a local the lambda reads live (identReadLiveInLambda) is one when it is written the same way.
func (v *Visitor) liveReceiverRootChanges(ident *ast.Ident) bool {
	obj, ok := v.info.Uses[ident].(*types.Var)

	if !ok || obj.IsField() {
		return false
	}

	if obj.Pkg() != nil && obj.Parent() == obj.Pkg().Scope() {
		return true
	}

	if v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil {
		return false
	}

	if !funcDeclParameterLike(v.currentFuncDecl, v.info, obj) && !v.identReadLiveInLambda(ident) {
		return false
	}

	return paramReassigned(v.info, v.currentFuncDecl.Body, obj) || namedResultAssignedByReturn(v.currentFuncDecl, v.info, obj)
}

// namedResultAssignedByReturn reports whether obj is a named result of funcDecl, or of a function literal in its body,
// whose function has a return statement with operands: `return b` assigns every named result before the deferred
// calls run. A return inside a nested function literal is that literal's own.
func namedResultAssignedByReturn(funcDecl *ast.FuncDecl, info *types.Info, obj *types.Var) bool {
	declaresResult := func(results *ast.FieldList) bool {
		if results == nil {
			return false
		}

		for _, field := range results.List {
			for _, name := range field.Names {
				if info.Defs[name] == obj {
					return true
				}
			}
		}

		return false
	}

	returnsOperands := func(body *ast.BlockStmt) bool {
		found := false

		ast.Inspect(body, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				if len(node.Results) > 0 {
					found = true
				}
			}

			return !found
		})

		return found
	}

	if declaresResult(funcDecl.Type.Results) {
		return funcDecl.Body != nil && returnsOperands(funcDecl.Body)
	}

	assigned := false

	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		if lit, isLit := n.(*ast.FuncLit); isLit && declaresResult(lit.Type.Results) {
			assigned = returnsOperands(lit.Body)
			return false
		}

		return !assigned
	})

	return assigned
}

// funcDeclParameterLike reports whether obj is a receiver, parameter or named result of funcDecl or of a function literal
// in its body.
func funcDeclParameterLike(funcDecl *ast.FuncDecl, info *types.Info, obj *types.Var) bool {
	declares := func(lists ...*ast.FieldList) bool {
		for _, list := range lists {
			if list == nil {
				continue
			}

			for _, field := range list.List {
				for _, name := range field.Names {
					if info.Defs[name] == obj {
						return true
					}
				}
			}
		}

		return false
	}

	if declares(funcDecl.Recv, funcDecl.Type.Params, funcDecl.Type.Results) {
		return true
	}

	found := false

	ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
		if lit, isLit := n.(*ast.FuncLit); isLit && declares(lit.Type.Params, lit.Type.Results) {
			found = true
		}

		return !found
	})

	return found
}

// rootedInOtherPackage reports whether an element or field chain starts at another package's variable
// (`otherpkg.V.f[i]`).
func (v *Visitor) rootedInOtherPackage(expr ast.Expr) bool {
	for {
		switch node := ast.Unparen(expr).(type) {
		case *ast.IndexExpr:
			expr = node.X
		case *ast.StarExpr:
			expr = node.X
		case *ast.SelectorExpr:
			if ident, ok := node.X.(*ast.Ident); ok {
				_, isPkg := v.info.ObjectOf(ident).(*types.PkgName)
				return isPkg
			}

			expr = node.X
		default:
			return false
		}
	}
}

// lateReceiverSnapshot decides whether a deferred or spawned call's late receiver (see deferGoLateReceiver) takes
// the `ᴛ0` snapshot: wherever the call is not a method group that binds the receiver at the statement already.
// An addressed receiver returns the expression whose ADDRESS is the snapshot. Its every form is evaluated at the
// statement (the method group, or the snapshot), and the snapshot is the form wherever the method group is not.
func (v *Visitor) lateReceiverSnapshot(call *ast.CallExpr, renderLambdaParams bool) (bool, ast.Expr) {
	lateRecv := v.deferGoLateReceiver(call)
	paramCount := len(call.Args)

	if lateRecv == nil {
		return false, nil
	}

	results := lateRecv.sig.Results().Len() > 0

	if lateRecv.addressed {
		methodGroupForm := paramCount > 0 && !renderLambdaParams || paramCount == 0 && !results && !lateRecv.sig.Variadic()

		return !methodGroupForm, lateRecv.x
	}

	lambdaForm := paramCount > 0 && renderLambdaParams || paramCount == 0 && (results || lateRecv.sig.Variadic())

	return lambdaForm, nil
}

// thunkCallArgs is the argument list a go or defer statement's temp-parameter thunk renders its call with: `(ᴛ1, ᴛ2)`;
// when the call's one argument is a multi-value spread, the tuple's components `(ᴛ1.Item1, ᴛ1.Item2)`; and when its
// final argument is a slice spread (`xs...`), that parameter spread `(ᴛ1, ᴛ2.ꓸꓸꓸ)` (convExprList).
func (v *Visitor) thunkCallArgs(call *ast.CallExpr, paramCount int) string {
	var args []string

	if arity := v.multiValueSpreadArity(call); arity > 1 {
		spreadTuple, _ := v.getExprType(ast.Unparen(call.Args[0])).(*types.Tuple)
		params := v.soleTupleSpreadParams(call)

		for i := range arity {
			args = append(args, v.spreadThunkComponent(i, params, spreadTuple))
		}
	} else {
		for i := 1; i <= paramCount; i++ {
			args = append(args, fmt.Sprintf("%s%d", TempVarMarker, i))
		}

		if len(args) > 0 && call.Ellipsis.IsValid() {
			args[len(args)-1] += "." + EllipsisOperator
		}
	}

	return "(" + strings.Join(args, ", ") + ")"
}

// spreadThunkComponent is component index of a go or defer thunk's spread tuple, `ᴛ1.Item2`. A result whose func type
// differs from the parameter it lands in converts there, as a plain call's spread does (convExprList, funcValueForResult):
// `defer useNamed(two())` with `two` returning `func(error)` and the parameter a named `Stop` passes
// `(ᴛ1.Item2 is {} fnᴛ1 ? new Stop(fnᴛ1) : null)`, where C# would refuse the bare delegate (CS1503).
// An interface parameter takes the interface boundary the same way (spreadResultForParam).
func (v *Visitor) spreadThunkComponent(index int, params []types.Type, tuple *types.Tuple) string {
	component := fmt.Sprintf("%s1.Item%d", TempVarMarker, index+1)

	if tuple == nil || index >= tuple.Len() || index >= len(params) {
		return component
	}

	return v.spreadResultForParam(params[index], tuple.At(index).Type(), component)
}

// calleeIsLateValue reports whether a go or defer statement's callee is a function value that a thunk calling it
// would read when it runs, where Go reads it at the statement: a call (`getf()(…)`), or what lateFuncValue names. A
// multi-value spread's callee is spreadLateOperand's.
func (v *Visitor) calleeIsLateValue(call *ast.CallExpr) bool {
	if v.multiValueSpreadArity(call) > 1 {
		return false
	}

	if _, isCall := ast.Unparen(call.Fun).(*ast.CallExpr); isCall {
		return true
	}

	return v.lateFuncValue(call.Fun)
}

// lateFuncValue reports whether a callee is a func VALUE that a thunk would read when it runs: a variable (package-level
// or local, a parameter or a named result included), a field, an element, a dereference or a type assertion. A declared
// function, a method and a generic instantiation are names, not values. A local the statement's capture copies holds
// is read at the statement already; one it does not copy (a parameter, a named result, a local a func literal reads
// or writes, an outer local deferred inside a literal, a boxed callee) can be assigned before the deferred call runs.
func (v *Visitor) lateFuncValue(fun ast.Expr) bool {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.Ident:
		if _, isVar := v.info.ObjectOf(fun).(*types.Var); !isVar {
			return false
		}

		// A local the statement copies (`var cancelʗ1 = cancel;`) is already read at the statement.
		return !v.calleeHasCaptureCopy(fun)
	case *ast.SelectorExpr:
		selection, isSelection := v.info.Selections[fun]

		if !isSelection {
			// A package-qualified name: a func variable of that package is read like any other.
			_, isVar := v.info.ObjectOf(fun.Sel).(*types.Var)
			return isVar
		}

		return selection.Kind() == types.FieldVal
	case *ast.IndexExpr:
		// An instantiation of a generic func (`f[int](g())`) is a name, not a value: only a function is indexed by
		// a type.
		if funType := v.info.TypeOf(fun.X); funType != nil {
			if _, isFunc := funType.Underlying().(*types.Signature); isFunc {
				return false
			}
		}

		return true
	case *ast.StarExpr, *ast.TypeAssertExpr:
		return true
	}

	return false
}

// isPackageVar reports whether an expression is an identifier naming a package-level variable.
func (v *Visitor) isPackageVar(expr ast.Expr) bool {
	ident, isIdent := ast.Unparen(expr).(*ast.Ident)

	if !isIdent {
		return false
	}

	variable, isVar := v.info.ObjectOf(ident).(*types.Var)

	return isVar && variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope()
}

// spreadLateOperand reports what a go or defer statement whose own call is a multi-value spread (`defer gt.m(g())`)
// must snapshot at the statement, where Go evaluates the function value and the receiver, because the thunk would
// read it when it runs: a receiver that is a package-level variable (recv; a local one is copied by the capture
// hoist, and a pointer method on an addressable value reads the same storage either way), or a callee that is a func
// VALUE other than a local variable: a package-level variable, a field, an element (callee). A receiver that is not
// a plain identifier is the late-receiver rules' (deferCalleeValueReceiverMethod, deferGoLateReceiver).
func (v *Visitor) spreadLateOperand(call *ast.CallExpr) (recv, callee bool) {
	if v.multiValueSpreadArity(call) < 2 {
		return false, false
	}

	selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)

	if !isSelector {
		return false, v.lateFuncValue(call.Fun)
	}

	selection, isSelection := v.info.Selections[selector]

	if !isSelection || selection.Kind() != types.MethodVal {
		return false, v.lateFuncValue(call.Fun)
	}

	if !v.isPackageVar(selector.X) {
		return false, false
	}

	signature, isSignature := selection.Obj().Type().(*types.Signature)

	if !isSignature || signature.Recv() == nil {
		return false, false
	}

	_, pointerMethod := types.Unalias(signature.Recv().Type()).(*types.Pointer)
	_, pointerOperand := v.info.TypeOf(selector.X).Underlying().(*types.Pointer)

	return !pointerMethod || pointerOperand, false
}

// addressedLateReceiverBox returns the root variable of a deferred or spawned call's late receiver that Go reaches
// by its address (see deferGoLateReceiver) when that variable is heap-boxed (`v` of `defer v[i].Close()`), or nil.
// Every form of such a call evaluates the address at the statement, through the variable's box, so capture
// analysis takes no copy of it: a copy has no box, and `Ꮡvʗ1.at<conn>(0)` named one that does not exist (CS0103).
// Any other root keeps its capture copy, through which the address reads the same storage.
func (v *Visitor) addressedLateReceiverBox(call *ast.CallExpr) *ast.Ident {
	lateRecv := v.deferGoLateReceiver(call)

	if lateRecv == nil || !lateRecv.addressed {
		return nil
	}

	expr := lateRecv.x

	for {
		switch node := ast.Unparen(expr).(type) {
		case *ast.IndexExpr:
			expr = node.X
		case *ast.SelectorExpr:
			expr = node.X
		case *ast.StarExpr:
			expr = node.X
		case *ast.Ident:
			if v.isHeapBoxedExpr(node) {
				return node
			}

			return nil
		default:
			return nil
		}
	}
}

// lateCalleeBox returns a deferred or spawned call's callee when it is a heap-boxed variable (`w` of `defer w("x")`
// where a func literal assigns w), or nil. Every form of such a call reads the callee at the statement: the `ᴛ0` slot
// (calleeIsLateValue) or a method group, through the variable's box.
func (v *Visitor) lateCalleeBox(call *ast.CallExpr) *ast.Ident {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	if !ok {
		return nil
	}

	if _, isVar := v.info.ObjectOf(ident).(*types.Var); !isVar || !v.isHeapBoxedExpr(ident) {
		return nil
	}

	return ident
}

// dropLateCalleeBoxCapture removes a heap-boxed callee (lateCalleeBox) and the heap-boxed root of an addressed late
// receiver (addressedLateReceiverBox) from the statement's capture copies before they are named, so the statement
// reads the box itself. A copy has no box, and `Ꮡwʗ1.ValueSlot` or `Ꮡ(Ꮡvʗ1.ValueSlot, 0)` named one that does not
// exist (CS0103). It runs at emission, because a func literal later in the function can be what boxes the variable,
// after capture analysis has passed the statement.
func (v *Visitor) dropLateCalleeBoxCapture(stmt ast.Stmt, call *ast.CallExpr) {
	if box := v.lateCalleeBox(call); box != nil {
		delete(v.lambdaCapture.stmtCaptures[stmt], box)
	}

	if box := v.addressedLateReceiverBox(call); box != nil {
		delete(v.lambdaCapture.stmtCaptures[stmt], box)
	}
}

// dropThunkCalleeCapture removes a deferred local func variable from the statement's capture copies when a thunk calls it: a
// func of a defined type, one with results or a variadic one. The thunk's `ᴛ0` slot reads the variable at the statement
// (`defer(ᴛ0 => ᴛ0(), cancel, ref ᒐ)`), so a copy of it has no use.
func (v *Visitor) dropThunkCalleeCapture(deferStmt *ast.DeferStmt) {
	ident, ok := ast.Unparen(deferStmt.Call.Fun).(*ast.Ident)

	if !ok || !v.calleeIsVariable(ident) {
		return
	}

	funcType := v.info.TypeOf(ident)
	signature, ok := funcType.Underlying().(*types.Signature)

	if !ok {
		return
	}

	_, defined := types.Unalias(funcType).(*types.Named)

	if signature.Variadic() || len(deferStmt.Call.Args) == 0 && (defined || signature.Results().Len() > 0) {
		delete(v.lambdaCapture.stmtCaptures[deferStmt], ident)
	}
}

// deferredFuncValue is a deferred func value as the plain delegate golib's `defer` and `deferᶠ` take, or "" where its type
// has no name in scope. One of a defined func type converts to that delegate, and a nil one stays nil.
func (v *Visitor) deferredFuncValue(fun ast.Expr, rendered string) string {
	funcType := v.getType(fun, false)

	if funcType == nil {
		return ""
	}

	signature, ok := funcType.Underlying().(*types.Signature)

	if !ok || signatureMentionsTypeParams(signature) && !v.typeParamsDeclaredByCurrentFunc(signature) {
		return ""
	}

	if _, defined := types.Unalias(funcType).(*types.Named); !defined {
		return rendered
	}

	return v.nilSafeDelegateCopy(v.getCSharpTypeName(signature), rendered)
}

// calleeIsCopiedValue reports whether a deferred call's callee is a local func variable that the statement copies.
func (v *Visitor) calleeIsCopiedValue(call *ast.CallExpr) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	return ok && v.multiValueSpreadArity(call) < 2 && v.calleeIsVariable(ident)
}

func (v *Visitor) calleeIsVariable(callee *ast.Ident) bool {
	_, isVar := v.info.ObjectOf(callee).(*types.Var)

	return isVar
}

// dropAddressedOperandCapture removes a variable from the statement's capture copies when a call that the statement makes
// at once gets its address: `x` of `defer pick(&x.n)()`, `defer x.next()()`, `defer sum(x.k[:])()` and
// `defer see(x.n)(bump(&x.n))`. Go makes a call inside the callee, and one in an argument, at the statement, and it reads a
// callee that is a func value there (`defer x.fs[0](bump(&x.n))`). So does every form of the emission (lateFuncValue), so
// there is nothing to capture, and the call wrote to the copy (`var xʗ1 = x; defer(pick(ref xʗ1.n), …)`), which nothing
// reads. The receiver of the deferred call itself, `x` of `defer x.close()`, is not one of them: see
// addressedLateReceiverBox and captureModeMethodValueReceiver. It keeps its copy beside an argument too, because the
// emission evaluates such an argument before it makes the copy.
func (v *Visitor) dropAddressedOperandCapture(stmt ast.Stmt, call *ast.CallExpr) {
	captures := v.lambdaCapture.stmtCaptures[stmt]

	if len(captures) == 0 {
		return
	}

	var early []ast.Expr

	if v.lateFuncValue(call.Fun) {
		early = append(early, call.Fun)
	} else {
		ast.Inspect(call.Fun, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				early = append(early, node)

				return false
			}

			return true
		})
	}

	if len(early) == 0 {
		return
	}

	readLate := map[types.Object]bool{}

	for ident := range captures {
		isEarly := slices.ContainsFunc(early, func(expr ast.Expr) bool {
			return expr.Pos() <= ident.Pos() && ident.Pos() < expr.End()
		})

		if !isEarly {
			readLate[v.info.ObjectOf(ident)] = true
		}
	}

	addressed := v.addressedRoots(early)

	for obj := range v.addressedRoots(call.Args) {
		if !readLate[obj] {
			addressed[obj] = true
		}
	}

	for ident := range captures {
		if addressed[v.info.ObjectOf(ident)] {
			delete(captures, ident)
		}
	}
}

// addressedRoots returns the variables whose own storage exprs take the address of, outside func literals: by `&x.n`, by
// slicing an array, `x.k[:]`, and by a pointer method on a value, `x.next()`.
func (v *Visitor) addressedRoots(exprs []ast.Expr) map[types.Object]bool {
	addressed := map[types.Object]bool{}

	addRoot := func(expr ast.Expr) {
		if root := v.receiverStorageRoot(expr); root != nil {
			addressed[v.info.ObjectOf(root)] = true
		}
	}

	for _, expr := range exprs {
		ast.Inspect(expr, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.UnaryExpr:
				if node.Op == token.AND {
					addRoot(node.X)
				}
			case *ast.SliceExpr:
				if _, isArray := arrayCore(v.getType(node.X, false)); isArray {
					addRoot(node.X)
				}
			case *ast.SelectorExpr:
				if v.implicitAddressReceiver(node) {
					addRoot(node.X)
				}
			}

			return true
		})
	}

	return addressed
}

// implicitAddressReceiver reports whether selector is a pointer method on an addressable value, for which Go takes the
// value's address (`x.next()` with `func (c *cell) next()`).
func (v *Visitor) implicitAddressReceiver(selector *ast.SelectorExpr) bool {
	selection, ok := v.info.Selections[selector]

	if !ok || selection.Kind() != types.MethodVal {
		return false
	}

	signature, ok := selection.Obj().Type().(*types.Signature)

	if !ok || signature.Recv() == nil {
		return false
	}

	_, pointerMethod := types.Unalias(signature.Recv().Type()).(*types.Pointer)
	_, pointerOperand := v.info.TypeOf(selector.X).Underlying().(*types.Pointer)

	return pointerMethod && !pointerOperand
}

// calleeHasCaptureCopy reports whether the go or defer statement being converted copies callee into a capture variable
// (prepareStmtCaptures), which reads it at the statement.
func (v *Visitor) calleeHasCaptureCopy(callee *ast.Ident) bool {
	if v.lambdaCapture == nil {
		return false
	}

	info, ok := v.lambdaCapture.pendingCaptures[callee.Name]

	return ok && info.origIdent == callee
}

// isPlainIdentifier reports whether s is a single C# identifier (no member access, call or cast).
func isPlainIdentifier(s string) bool {
	if s == "" {
		return false
	}

	for i, r := range s {
		if r == '@' && i == 0 || isIdentifierRune(r) && !(i == 0 && unicode.IsDigit(r)) {
			continue
		}

		return false
	}

	return true
}

// loweredDeferFlagLine is a lowered defer's statement-position line: its reached flag, led by the Go defer statement
// as a block comment (the owner's form, COORD 2026-11-13 06:30Z), so the defer reads where Go wrote it while the call
// itself runs from the finally. A text holding "*/" would close that comment early, so it trails the flag as a line
// comment instead; today's lowering gates admit no argument, so no lowered defer reaches that form.
func loweredDeferFlagLine(flagName string, deferText string) string {
	switch {
	case deferText == "":
		return fmt.Sprintf("%s = true;", flagName)
	case strings.Contains(deferText, "*/"):
		return fmt.Sprintf("%s = true; // %s", flagName, deferText)
	default:
		return fmt.Sprintf("/* %s */ %s = true;", deferText, flagName)
	}
}

// goSourceText is node's Go source as go/printer writes it, on one line (every whitespace run one space); "" when it
// does not print.
func (v *Visitor) goSourceText(node ast.Node) string {
	fset := v.fset

	if fset == nil {
		fset = token.NewFileSet()
	}

	var text bytes.Buffer

	if err := printer.Fprint(&text, fset, node); err != nil {
		return ""
	}

	return strings.Join(strings.Fields(text.String()), " ")
}

// namesCaptureCopy reports whether hoisted, the operands that a defer or go statement evaluates ahead of itself, reads a variable
// that copies, the statement's capture declarations, declares. Both are C# text.
func namesCaptureCopy(hoisted, copies string) bool {
	isIdentifierRune := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

	for _, line := range strings.Split(copies, "\n") {
		declared, _, found := strings.Cut(line, " = ")
		words := strings.Fields(declared)

		if !found || len(words) == 0 {
			continue
		}

		name := words[len(words)-1]

		for before, rest := "", hoisted; ; {
			head, tail, found := strings.Cut(rest, name)

			if !found {
				break
			}

			before += head
			last, _ := utf8.DecodeLastRuneInString(before)
			next, _ := utf8.DecodeRuneInString(tail)

			if !isIdentifierRune(last) && !isIdentifierRune(next) {
				return true
			}

			before, rest = before+name, tail
		}
	}

	return false
}

// resultLiteralCallee returns the callee of a deferred or started call when it is a func literal with results and no
// variadic parameter: `defer func() any { … }()`, `go func(n int) error { … }(1)`. Go drops the results. The literal is an
// argument of golib's generic `defer` or `go`, which reads the result type off the lambda, so the lambda states it.
func (v *Visitor) resultLiteralCallee(call *ast.CallExpr) *ast.FuncLit {
	if funcLit, isLit := ast.Unparen(call.Fun).(*ast.FuncLit); isLit {
		if sig, ok := v.getType(funcLit, false).(*types.Signature); ok && sig.Results().Len() > 0 && !sig.Variadic() {
			return funcLit
		}
	}

	return nil
}
