// convExprList.go - Gbtc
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
	"sort"
	"strings"
	"unicode"
)

// isSimpleIdentifierName reports whether s is a bare (possibly @-escaped) identifier —
// used to recognize a C# named-argument label ahead of a `: ` separator.
func isSimpleIdentifierName(s string) bool {
	s = strings.TrimPrefix(s, "@")

	if s == "" {
		return false
	}

	for i, r := range s {
		if unicode.IsLetter(r) || r == '_' || (i > 0 && unicode.IsDigit(r)) {
			continue
		}

		return false
	}

	return true
}

// writeListComments writes the free comments ahead of one item of a list that spans lines — a composite
// literal's elements or a call's arguments — where Go has them. A comment on the line where the previous
// item (or the opening brace) ends trails that line; any other takes a line of its own, at indentLevel,
// after the blank line Go has above it. open is the list's opening bracket, prevEnd where the previous
// item ends and limit where the next one starts. Only comments after open are the list's: a list can be
// rendered before the code ahead of it is written (a lowered switch renders its next case's condition
// before the body above it), and a comment there belongs to that code. It reports whether what it wrote
// ends in a line comment, after which the next item must start a new line, and the last Go line it wrote
// (prevEnd's line when it wrote nothing), which is where a blank line above the next item is measured from.
func (v *Visitor) writeListComments(builder *strings.Builder, open, prevEnd, limit token.Pos, indentLevel int) (bool, int) {
	if !v.options.includeComments || !prevEnd.IsValid() || !limit.IsValid() {
		if !prevEnd.IsValid() {
			return false, 0
		}

		return false, v.goLine(prevEnd)
	}

	prevLine := v.goLine(prevEnd)
	lastLine := prevLine
	handledPos := []token.Pos{}
	endsInLineComment := false

	first := sort.Search(len(v.sortedCommentPos), func(i int) bool { return v.sortedCommentPos[i] > open })

	for _, pos := range v.sortedCommentPos[first:] {
		if pos >= limit {
			break
		}

		comment, found := v.standAloneComments[pos]

		if !found {
			continue
		}

		line := v.goLine(pos)

		if pos > prevEnd && line == prevLine {
			builder.WriteString(" ")
		} else {
			if pos > prevEnd && line > lastLine+1 {
				builder.WriteString(v.newline)
			}

			builder.WriteString(v.newline)
			builder.WriteString(v.indent(indentLevel))
		}

		builder.WriteString(strings.ReplaceAll(comment, "\n", v.newline))
		// A comment from before prevEnd, such as one trailing the last element of a nested literal that the
		// nested list left unwritten, does not move the line a blank above the next item is measured from.
		lastLine = max(lastLine, line+strings.Count(comment, "\n"))
		endsInLineComment = strings.HasPrefix(comment, "//")

		delete(v.standAloneComments, pos)
		handledPos = append(handledPos, pos)
	}

	for _, pos := range handledPos {
		v.sortedCommentPos = removeCommentPos(v.sortedCommentPos, pos)
	}

	return endsInLineComment, lastLine
}

// lineStartPos returns the position where Go line `line` of the file holding at begins, for goBlankLineBetween.
func (v *Visitor) lineStartPos(line int, at token.Pos) token.Pos {
	if v.file == nil {
		v.file = v.fset.File(at)
	}

	return v.file.LineStart(line)
}

func (v *Visitor) convExprList(exprs []ast.Expr, prevEndPos token.Pos, callContext *CallExprContext) string {
	// A collection expression's elements are this list's only (see collectionExpressionElements), so it is taken
	// before anything else converts: a list nested inside an element is a call's arguments or a literal that
	// sets its own.
	collectionElements := v.collectionExpressionElements
	v.collectionExpressionElements = false

	if len(exprs) == 0 {
		return ""
	}

	result := &strings.Builder{}

	keyValueContext := DefaultKeyValueContext()
	forceMultiLine := false
	hasSpreadOperator := false
	var interfaceTypes map[int]types.Type
	var callArgs []string
	var replacementArgs []string

	if callContext != nil {
		keyValueContext.source = callContext.keyValueSource
		keyValueContext.ident = callContext.keyValueIdent
		keyValueContext.arrayBacked = callContext.keyValueArrayBacked
		keyValueContext.compositeType = callContext.keyValueCompositeType
		keyValueContext.deferredDecls = callContext.deferredDecls
		forceMultiLine = callContext.forceMultiLine
		hasSpreadOperator = callContext.hasSpreadOperator
		interfaceTypes = callContext.interfaceTypes
		callArgs = callContext.callArgs
		replacementArgs = callContext.replacementArgs
	}

	for i, expr := range exprs {
		exprOnNewLine := false

		if forceMultiLine {
			result.WriteString(v.newline)
			result.WriteString(v.indent(v.indentLevel))
		} else {
			if i == 0 && prevEndPos.IsValid() {
				exprOnNewLine = v.isLineFeedBetween(prevEndPos, expr.Pos())

				if endsInLineComment, _ := v.writeListComments(result, prevEndPos, prevEndPos, expr.Pos(), v.indentLevel+1); endsInLineComment {
					exprOnNewLine = true
				}
			} else {
				result.WriteRune(',')
				exprOnNewLine = v.isLineFeedBetween(exprs[i-1].End(), expr.Pos())

				endsInLineComment, lastLine := v.writeListComments(result, prevEndPos, exprs[i-1].End(), expr.Pos(), v.indentLevel+1)

				if endsInLineComment {
					exprOnNewLine = true
				}

				// Go's blank line between two items, or between a comment and the item it leads, in every
				// conversion as between statements (writeStatementGap). It is measured from the last line written,
				// so the blank above a comment, which writeListComments writes, is not written twice; a line an
				// omitted comment covers is not blank.
				if exprOnNewLine && v.goBlankLineBetween(v.lineStartPos(lastLine, expr.Pos()), expr.Pos()) {
					result.WriteString(v.newline)
				}
			}

			if forceMultiLine || exprOnNewLine {
				result.WriteString(v.newline)
				v.indentLevel++
				result.WriteString(v.indent(v.indentLevel))
			} else if i > 0 {
				result.WriteRune(' ')
			}
		}

		basicLitContext := DefaultBasicLitContext()
		identContext := DefaultIdentContext()

		// A go/defer call's CONSTANT argument that renders inside the thunk's call (goDeferConstArgs.go)
		// renders exactly as an ordinary call's argument: none of the capture list's inference casts apply.
		inlined := callArgs != nil && callContext.inlineConstArgs != nil && i < len(callContext.inlineConstArgs) && callContext.inlineConstArgs[i]
		eagerArg := callArgs != nil && !inlined

		// A bare `nil` bound for a pointer-to-ARRAY parameter carries the array length that
		// `array<E>` erases; convCallExpr's params walk recorded the target type per argument index.
		// Set ON THIS identContext rather than appended as a second one: getExprContext returns the
		// FIRST match in the slice, so an appended IdentContext behind this one is unreachable.
		if callContext != nil && callContext.nilArrayTypes != nil {
			identContext.nilArrayTarget = callContext.nilArrayTypes[i]
		}

		// Check for call context, such as arguments allows u8 strings or is a pointer type
		if callContext != nil {
			// Index out of bounds default to false here, so variadic params are handled correctly
			basicLitContext.u8StringOK = callContext.u8StringArgOK[i] && !eagerArg
			basicLitContext.sourceIsRuneArray = callContext.sourceIsRuneArray

			// The argument slot tolerates a bare span only when the literal itself renders as one:
			// an `any`/interface parameter (useGoStringArg — the combined `(@string)"…"u8` form),
			// a non-empty-interface parameter (u8 off entirely) and a deferred call's generic
			// type-parameter slot (callArgs != nil) all reject a raw ReadOnlySpan<byte>, so a
			// literal CONCAT in those positions keeps its plain-string operands. See
			// BasicLitContext.spanTargetUnsupported.
			basicLitContext.spanTargetUnsupported = !callContext.u8StringArgOK[i] || callContext.useGoStringArg[i] || eagerArg

			// A DEFERRED call's args feed generic defer type parameters: a u8 span cannot be
			// a generic type argument (u8StringOK forced off above), so a Go-string literal arg
			// takes the explicit (@string) cast instead — otherwise the parameter infers as C#
			// string and the method-group-to-Action conversion fails (fmt's
			// `defer p.catchPanic(p.arg, verb, "Format")`, CS0123 x4).
			//
			// EVERY literal in the capture list, not only one in a slot that accepts u8: a variadic
			// tail element (past the parameter array, so u8StringArgOK reads false) and an `any`
			// slot such as panic's took no cast, so `defer note("a", "b")` and
			// `defer panic("from defer")` inferred T = System.String. Each happened to be correct
			// (the thunk converts at the call; panic normalizes), and GO2CS0004 reports exactly that
			// inference (A2) once plain literals made the analyzer read converted code: measured on
			// DeferVariadicCallee, DeferPanicArg and DeferLambdaParam. The cast makes T = @string, Go's
			// own type for the literal.
			basicLitContext.castToGoString = callContext.useGoStringArg[i] || eagerArg

			// Check if the argument is a pointer type
			identContext.isPointer = callContext.argTypeIsPtr[i]

			// A parenthesised identifier renders through convParenExpr, which does not hand the pointer
			// context on to the name, so the pointer argument is peeled: `PP((v))` passes `Ꮡv` as `PP(v)` does.
			if identContext.isPointer {
				if ident, ok := ast.Unparen(expr).(*ast.Ident); ok {
					expr = ident
				}
			}

			// Check if the argument is a type parameter
			identContext.isType = callContext.sourceIsTypeParams
		}

		// A func-literal argument needs a LambdaContext carrying the call's deferredDecls builder so
		// its capture declarations hoist to the enclosing statement instead of emitting inline in
		// the argument list (invalid C#). Harmless for non-func-literal args.
		lambdaContext := DefaultLambdaContext()

		if callContext != nil {
			lambdaContext.deferredDecls = callContext.deferredDecls
			lambdaContext.untypedInterfaceTarget = callContext.emptyInterfaceArgs[i]
			lambdaContext.genericResultInferenceTarget = callContext.genericResultInferredFuncArgs[i]

			// A func-literal argument at a constraint-proxy delegate position declares its proxied
			// parameters at the proxy type (see CallExprContext.proxyLitParamTypes).
			if callContext.proxyLitParamTypes != nil {
				lambdaContext.proxyParamTypes = callContext.proxyLitParamTypes[i]
				lambdaContext.proxyResultTypes = callContext.proxyLitResultTypes[i]
			}
		}

		contexts := []ExprContext{basicLitContext, identContext, keyValueContext, lambdaContext, callContext}

		// The string-literal arm reads whether this argument is an inlined go/defer constant
		// (renderingInlinedGoDeferArg), so it takes an ordinary argument's form, not the at-site cast.
		savedInlined := v.renderingInlinedGoDeferArg
		v.renderingInlinedGoDeferArg = inlined

		var resultExpr string

		// A SPREAD argument (`append(p, d.globalColorTable...)`, gif reader.go) passes the
		// slice's ELEMENTS — already the variadic element type — so the per-argument
		// interface conversion must not fire: it wrapped the whole Palette in a single
		// Color VALUE adapter (no ꓸꓸꓸ member, CS1061) and RECORDED a bogus
		// GoImplement<Palette, Color> whose generated impl couldn't compile (CS1503).
		spreadArg := hasSpreadOperator && i == len(exprs)-1

		// Go expands a MULTI-VALUE call's results into the enclosing call's parameters —
		// `compInfo(nfcData.lookup(s))` (norm forminfo.go): lookup returns (uint16, int)
		// feeding compInfo(v, sz). C# has no splat, so the inner call hoists into temp
		// markers passed expanded (`var (ᴛ1, ᴛ2) = …; compInfo(ᴛ1, ᴛ2)`; CS7036 ×4).
		// Gated to the single-argument shape with a hoist target; defer/go marker paths
		// (callArgs) keep their own machinery. A STATEMENT-level call (`registerCover2(
		// deps.InitRuntimeCoverage())`, testing) carries no deferredDecls — its enclosing
		// ExprStmt provides v.hoistedDecls instead — so fall back to that pre-statement sink.
		tupleExpanded := false

		var tupleHoist *strings.Builder
		globalFieldHoist := false

		if callContext != nil && callContext.deferredDecls != nil {
			tupleHoist = callContext.deferredDecls
		} else if v.hoistedDecls != nil {
			tupleHoist = v.hoistedDecls
		} else if !v.inFunction && v.globalDeclHoist != nil {
			// A PACKAGE-LEVEL var initializer (`var debug = template.Must(template.New("RPC
			// debug").Parse(debugText))`, net/rpc debug.go) has no statement sink at all; the
			// spill becomes a hidden once-evaluated static tuple FIELD flushed before the
			// var's own field (mirroring visitPackageTupleVarSpec's holder emission). A RELOCATED
			// var's initializer runs in its init method instead, so the spill stays a statement
			// there (see globalDeclHoistStatements).
			tupleHoist = v.globalDeclHoist
			globalFieldHoist = !v.globalDeclHoistStatements
		}

		// Inside the right operand of an && or || the spread sequences in the operand itself, never ahead of the
		// statement, which would run it whatever the left operand was (convShortCircuitOperand).
		shortCircuit := v.shortCircuitPrefix != nil

		if len(exprs) == 1 && callArgs == nil && !spreadArg && (tupleHoist != nil || shortCircuit) {
			if innerCall, isCall := expr.(*ast.CallExpr); isCall {
				if tuple, isTuple := v.getExprType(innerCall).(*types.Tuple); isTuple && tuple.Len() > 1 {
					queuedBefore := len(v.pendingSyscallKeepAlive)
					savedSpreadSink := v.overlappedDoorSpreadSink
					v.overlappedDoorSpreadSink = !shortCircuit && !globalFieldHoist
					innerExpr := v.convExpr(innerCall, contexts)
					v.overlappedDoorSpreadSink = savedSpreadSink
					tempNames := make([]string, tuple.Len())

					if shortCircuit {
						counterBefore := v.tupleTempIndex
						tempNames = v.reserveStatementTemps(tuple.Len())
						v.shortCircuitTempCount += v.tupleTempIndex - counterBefore
						v.shortCircuitPrefix.WriteString(fmt.Sprintf("%s is var (%s) && ", innerExpr, strings.Join(tempNames, ", ")))
					} else if globalFieldHoist {
						// Hidden tuple holder field; the arguments read its components.
						tempName := getGlobalTempVarName("tuple") + CapturedVarMarker
						componentTypes := make([]string, tuple.Len())

						for ti := range tuple.Len() {
							componentTypes[ti] = v.getCSharpTypeName(tuple.At(ti).Type())
							tempNames[ti] = fmt.Sprintf("%s.Item%d", tempName, ti+1)
						}

						tupleHoist.WriteString(fmt.Sprintf("internal static (%s) %s = %s;", strings.Join(componentTypes, ", "), tempName, innerExpr))
						tupleHoist.WriteString(v.newline)
					} else {
						// Per-file monotonic marker index: two expansions in nested scopes of one
						// function otherwise collide (norm's Properties if-arm + tail, CS0136 ×4). The
						// numbers stay clear of the function's switch temps (tempNumbering.go).
						tempNames = v.reserveStatementTemps(tuple.Len())

						// Right after an operand hoist, which ends its own line (afterOperandHoist), the spread
						// continues the prelude without a blank line.
						tupleHoist.WriteString(v.afterOperandHoist(tupleHoist, v.newline))
						tupleHoist.WriteString(v.indent(v.indentLevel))
						tupleHoist.WriteString(fmt.Sprintf("var (%s) = %s;", strings.Join(tempNames, ", "), innerExpr))
						tupleHoist.WriteString(v.newline)

						// The user-owned IOCP door's after-call statements run right after the call, ahead of
						// any condition its results feed (overlappedDoor.go).
						for _, statement := range v.takeOverlappedDoorStatements(queuedBefore) {
							tupleHoist.WriteString(v.indent(v.indentLevel))
							tupleHoist.WriteString(statement)
							tupleHoist.WriteString(v.newline)
						}
					}

					// A result converts into its parameter as a written argument does: a func of another func type
					// through a new delegate (`use(context.WithCancelCause(p))` with `cancel func(error)`), and an
					// interface parameter across the interface boundary (spreadResultForParam).
					if callContext != nil && callContext.tupleSpreadParams != nil {
						for ti := range tuple.Len() {
							if ti < len(callContext.tupleSpreadParams) {
								tempNames[ti] = v.spreadResultForParam(callContext.tupleSpreadParams[ti], tuple.At(ti).Type(), tempNames[ti])
							}
						}
					}

					resultExpr = strings.Join(tempNames, ", ")
					tupleExpanded = true
				}
			}
		}

		// A positional composite-literal element that reads an ARRAY value out of existing
		// storage appends the strongly-typed `.Clone()` (Go copies the array into the slot; the
		// emitted struct copy would alias its backing) — applied to the element's own rendering,
		// BEFORE any interface conversion, so an `any`/interface slot boxes the clone.
		cloneArrayElement := callContext != nil && callContext.cloneArrayArg != nil && callContext.cloneArrayArg[i]

		// Routed through appendValueClone so a `~`-prefixed deref rendering is wrapped
		// before the suffix binds (C# postfix beats unary); byte-neutral for every other shape.
		clonedElement := func(rendered string) string {
			if !cloneArrayElement {
				return rendered
			}

			return appendValueClone(rendered, v.getExprType(expr))
		}

		// A TOTAL replacement (no DynamicCastArgMarker) supplies the argument's complete text —
		// the ж-box A2 `ref` argument forms — so the default render is SKIPPED entirely: running
		// it would only re-hoist any nested capture declarations (duplicate `var xʗ1 = x;`,
		// CS0128) and waste the walk. A replacement CONTAINING the marker still needs the default
		// render to substitute in (the dynamic-struct and widen shapes).
		totalReplacement := replacementArgs != nil && i < len(replacementArgs) && len(replacementArgs[i]) > 0 &&
			!strings.Contains(replacementArgs[i], DynamicCastArgMarker)

		if tupleExpanded {
			// expanded above — skip the per-argument conversion chain
		} else if totalReplacement {
			resultExpr = replacementArgs[i]
		} else if interfaceType, ok := interfaceTypes[i]; ok && interfaceType != nil && !spreadArg {
			// A POINTER argument converting to an interface must render as the pointer VALUE —
			// the box `Ꮡfs`, not the deref'd receiver ref-local `fs` — since Go's interface
			// holds the *T and the pointer-adapter emission wraps the box itself
			// (`new runtimeSourceᴵSource(Ꮡfs)`; math/rand's read call, CS1503).
			if _, argIsPtr := types.Unalias(v.getType(expr, false)).(*types.Pointer); argIsPtr {
				identContext.isPointer = true
				contexts = []ExprContext{basicLitContext, identContext, keyValueContext, lambdaContext, callContext}
			}

			resultExpr = v.convertToInterfaceType(interfaceType, v.getType(expr, false), clonedElement(v.convExpr(expr, v.erasedPointerCoreInterfaceContexts(interfaceType, expr, contexts))))
		} else {
			resultExpr = clonedElement(v.convExpr(expr, contexts))
		}

		// The crossing between a parameter with one core pointer type and its unnamed pointer
		// (pointerIntoUnerasedPointerCore): `use[P](q)` passes `P.FromBox(Ꮡq)`, `plain(p)` the box p holds.
		if slotType, ok := callContext.corePointerArgTarget(i); ok && !spreadArg && !totalReplacement {
			if converted, ok := v.pointerIntoUnerasedPointerCore(slotType, expr, resultExpr); ok {
				resultExpr = converted
			}
		}

		// A POINTER crossing into an EMPTY-interface slot — an `any` parameter, the variadic
		// `...any` of the fmt family, an `[]any{…}` element — carries its Go type across, so a
		// null box renders as the canonical typed nil (typedNilInterfaceBoxing.go). The
		// box-vs-value-alias half of the same boundary is already applied above, through
		// argTypeIsPtr's identContext.isPointer.
		if callContext != nil && callContext.anyBoxedPtrArgs[i] && !spreadArg && !totalReplacement {
			resultExpr = v.withPointerBoundaryAccessor(expr, resultExpr)
		}

		// The FUNC twin of the boundary above. applyTypedNilFuncBox is a no-op for every non-func
		// shape and for a func that provably cannot be null, so the marker selects the SLOT and the
		// predicate decides the VALUE — which is what keeps the treatment off the 93-of-99 method
		// groups and literals the corpus is almost entirely made of. It parenthesizes, unlike the
		// pointer arm's append: member access binds tighter than a cast in C#, and a func's nil
		// CONVERSION renders `(Action)(default)`, where a bare trailing accessor would land on the
		// operand instead of the cast's result.
		if callContext != nil && callContext.anyBoxedFuncArgs[i] && !callContext.anyBoxedStatedArgs[i] && !spreadArg && !totalReplacement {
			argType, neverNull := v.getType(expr, false), v.funcExprNeverRendersNull(expr)

			// A VARIADIC method group or literal has no delegate type of its own, so the slot would box the one C#
			// synthesizes for it, and a type switch in the callee would name no Go type (`kind(sum)`). A variable
			// holds its Go func type already, and an element the literal casts itself takes that cast.
			if neverNull && callContext.castArgToType[i] != v.variadicFuncBoxCastType(argType) {
				resultExpr = v.applyVariadicFuncBoxCast(argType, resultExpr)
			}

			resultExpr = v.applyTypedNilFuncBox(argType, neverNull, resultExpr)
		}

		// The unsafe.Pointer sibling, at the same slots: a nil unsafe.Pointer is a null CLASS
		// reference, so it crosses through the Pointer class's canonical typed nil. Found by CNR's
		// ParenTypeConversionCall: `[]struct{ v any }{{(unsafe.Pointer)(nil)}}` kept a bare null here
		// while the `any(unsafe.Pointer(nil))` it is compared against took the other boundary, and
		// the row's `==` flipped to Go's opposite. reflect's TestIsZero table is the same shape.
		if callContext != nil && callContext.anyBoxedUnsafePointerArgs[i] && !spreadArg && !totalReplacement {
			resultExpr = v.applyTypedNilUnsafePointerBox(v.getType(expr, false), v.unsafePointerExprNeverRendersNull(expr), resultExpr)
		}

		// The CONTAINER sibling: a nil slice or map whose element, key or value reaches an array.
		if callContext != nil && callContext.anyBoxedContainerArgs[i] && !spreadArg && !totalReplacement {
			resultExpr = v.applyTypedNilContainerBox(expr, resultExpr)
		}

		// A []<-chan int, whose C# type is that of a []chan int, goes in with its Go type.
		if callContext != nil && callContext.anyBoxedStatedArgs[i] && !spreadArg && !totalReplacement {
			resultExpr = v.statedForInterface(expr, resultExpr)
		}

		// The TYPE-PARAMETER sibling: `fmt.Sprintf("%T", e)` and `[]any{e}` inside a generic body, where E may be a nil
		// pointer or func at run time (errors_test's testAsType named its subtests by `%T` of a nil *fs.PathError).
		if callContext != nil && callContext.anyBoxedTypeParamArgs[i] && !spreadArg && !totalReplacement {
			if typeParam, isTypeParam := v.getType(expr, false).(*types.TypeParam); isTypeParam {
				resultExpr = applyTypedNilTypeParamBox(typeParam, resultExpr)
			}
		}

		if !totalReplacement && replacementArgs != nil && i < len(replacementArgs) && len(replacementArgs[i]) > 0 {
			resultExpr = strings.ReplaceAll(replacementArgs[i], DynamicCastArgMarker, resultExpr)
		}

		// Apply an explicit per-argument cast when requested (e.g. an untyped-constant element
		// of an `append` call cast to the slice's element type to avoid C# overload ambiguity).
		// A constant Go types as a type parameter is already ConvertToType<T>(…) (see convExpr); a cast to T over
		// it is redundant.
		if callContext != nil && callContext.castArgToType != nil && v.typeParamConstType(expr) == nil {
			if castType, ok := callContext.castArgToType[i]; ok && len(castType) > 0 {
				// A KEYED struct-literal element renders as a C# named argument
				// (`Y: value`) — cast the VALUE only, mirroring the wrapArgWithNew handling
				// below (casting the label too is a syntax error).
				label, value, keyed := strings.Cut(resultExpr, ": ")

				if !keyed || !isSimpleIdentifierName(label) {
					label, value, keyed = "", resultExpr, false
				}

				// An untyped constant cast to the empty interface boxes at Go's DEFAULT type first:
				// `append(path, 0)` with `path []any` stores an int, and a bare `(any)0` boxed a C# int
				// (gojq's --stream encoder: "invalid type: int32 (0)") — a named constant boxed its
				// UntypedInt wrapper. See untypedConstBoxCast.
				if castType == "any" || callContext.castArgToNamedAny[i] {
					value = v.applyUntypedConstBoxCast(expr, value)
				}

				if callContext.castArgViaGoString[i] {
					value = castOf("@string", value)
				}

				// Skip when the WHOLE value is already `(castType)(…)` (convBinaryExpr casts a
				// same-type named/narrow binary result on its own — a redundant
				// `(uint16)((uint16)…)` would only add noise); apply where the render actually
				// promoted (image/png's `(b >> 7) * 0xff` has no leading cast). A leading
				// `(castType)(` that closes BEFORE the end is only the FIRST OPERAND's cast —
				// `(uint16)(x << 8) + (uint16)y`, whose sum still promotes to `int` — so it must
				// still take the cast (the same whole-expression test the narrow-arithmetic
				// assignment path applies; see wholeExprIsCastOfType).
				if !wholeExprIsCastOfType(value, castType) {
					if keyed {
						resultExpr = fmt.Sprintf("%s: (%s)(%s)", label, castType, value)
					} else {
						resultExpr = castOf(castType, value)
					}
				}
			}
		}

		// A constrained slice type parameter passed where a CONCRETE slice<E> is expected (Go
		// assignability: S ~[]E is assignable to []E — slices' rotateRight/pdqsort helper calls)
		// materializes through the SHARING slice<T>(ISlice<T>) constructor — a cast cannot apply
		// (the source is interface-constrained; C# forbids user conversions from interfaces).
		if callContext != nil && callContext.wrapArgWithNew != nil {
			if newType, ok := callContext.wrapArgWithNew[i]; ok && len(newType) > 0 {
				// A KEYED struct-literal element renders as a C# named argument
				// (`keyHash: value`) — the constructor wrap applies to the VALUE only
				// (wrapping the label was CS0149, internal/concurrent's hashFunc fields).
				if label, value, found := strings.Cut(resultExpr, ": "); found && isSimpleIdentifierName(label) {
					resultExpr = fmt.Sprintf("%s: new %s(%s)", label, newType, value)
				} else {
					resultExpr = fmt.Sprintf("new %s(%s)", newType, resultExpr)
				}
			}
		}

		// A func value of a different delegate type, which may be nil at run time, converts through the nil-safe
		// delegate copy rather than the bare delegate-copy constructor (delegateArgWrap.go). A KEYED struct-literal
		// element converts the VALUE only, as the constructor wrap above does.
		if callContext != nil && callContext.nilSafeDelegateArgs != nil {
			if targetName, ok := callContext.nilSafeDelegateArgs[i]; ok && len(targetName) > 0 {
				if label, value, found := strings.Cut(resultExpr, ": "); found && isSimpleIdentifierName(label) {
					resultExpr = fmt.Sprintf("%s: %s", label, v.nilSafeDelegateCopy(targetName, value))
				} else {
					resultExpr = v.nilSafeDelegateCopy(targetName, resultExpr)
				}
			}
		}

		// Append a per-argument member call — the suffix twin of castArgToType's prefix cast, for a
		// wrap that reads left-to-right off the value rather than around it (the channel-direction
		// narrowing at an argument position: `ch.WithDirection(GoChanDir.Recv)`). A KEYED
		// struct-literal element suffixes the VALUE only, exactly as the two wraps above do.
		if callContext != nil && callContext.suffixArgWith != nil {
			if suffix, ok := callContext.suffixArgWith[i]; ok && len(suffix) > 0 {
				if label, value, found := strings.Cut(resultExpr, ": "); found && isSimpleIdentifierName(label) {
					resultExpr = fmt.Sprintf("%s: %s%s", label, value, suffix)
				} else {
					resultExpr = fmt.Sprintf("%s%s", resultExpr, suffix)
				}
			}
		}

		// Re-wrap a func-typed argument as a lambda so a constraint-proxy delegate position can
		// apply the ж<element>↔proxy user-defined conversion that a bare method-group conversion
		// cannot (`newPoint: nistec.NewP224Point` → `newPoint: () => nistec.NewP224Point()`). The
		// param list is supplied by the caller; C# infers each parameter's type from the target
		// delegate, so only names are needed. Applies to the VALUE of a keyed element only.
		if callContext != nil && callContext.wrapArgWithLambda != nil {
			if params, ok := callContext.wrapArgWithLambda[i]; ok {
				if label, value, found := strings.Cut(resultExpr, ": "); found && isSimpleIdentifierName(label) {
					resultExpr = fmt.Sprintf("%s: (%s) => %s(%s)", label, params, value, params)
				} else {
					resultExpr = fmt.Sprintf("(%s) => %s(%s)", params, resultExpr, params)
				}
			}
		}

		v.renderingInlinedGoDeferArg = savedInlined

		arg := &strings.Builder{}

		// A spread argument's `.ꓸꓸꓸ` goes on whatever this argument renders as: the operand itself, or the
		// thunk parameter that receives the operand under defer and go (below).
		spreadSuffix := ""

		// A whole argument needs no parentheses of its own (parityOperatorEmission.go); a spread argument takes a
		// member access below, which binds to its first token.
		if !hasSpreadOperator || i != len(exprs)-1 {
			resultExpr = v.unparenthesizedWholeExpression(expr, resultExpr)
		}

		if collectionElements {
			resultExpr = escapeCollectionWithElement(resultExpr)
		}

		arg.WriteString(resultExpr)

		// The slice-shaped spread route (the Span int32-ceiling arc): the operand goes across AS
		// THE SLICE IT IS — golib's ISlice<T>-taking append overloads receive the window whole —
		// so neither the string wraps nor the `.ꓸꓸꓸ` span projection below apply.
		spreadAsSlice := callContext != nil && callContext.spreadArgAsSlice

		// A spread of untyped nil, `f(nil...)`, passes the parameter's nil slice (spreadNilSlice).
		if hasSpreadOperator && i == len(exprs)-1 && callContext != nil && callContext.spreadNilSlice != "" {
			arg.Reset()
			arg.WriteString(callContext.spreadNilSlice)
		}

		// If the last expression has a spread operator, use elipsis property as source
		// this way elements are passed as arguments instead of a slice or array
		if hasSpreadOperator && i == len(exprs)-1 && !spreadAsSlice {
			// A STRING-LITERAL spread — `append(b, "runtime error: "...)` (runtime error.go) — renders
			// the literal as a `"…"u8` ReadOnlySpan<byte>, which has no spread property (CS1061). Wrap
			// it as the member-accessible @string, whose `ꓸꓸꓸ` returns the Span<byte> the variadic
			// overload binds — the same wrap the `string(r)...` conversion spread already uses. A
			// non-literal spread source (slice, @string variable) is unchanged.
			spreadExpr := expr

			for {
				if paren, ok := spreadExpr.(*ast.ParenExpr); ok {
					spreadExpr = paren.X
					continue
				}

				break
			}

			if lit, ok := spreadExpr.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				truncated := arg.String()
				arg.Reset()

				// A plain-mode literal already renders the cached cast, `(@string)"…"` (seat #51), which
				// makes the @string once per literal where `(@string)"…"u8` copied it per evaluation.
				if isCastStringLiteral(lit) {
					arg.WriteString(fmt.Sprintf("(%s)", truncated))
				} else {
					arg.WriteString(fmt.Sprintf("((@string)%s)", truncated))
				}
			}

			// A string CONCAT spread — `append(buf, "signal.NotifyContext("+name...)`
			// (os/signal) — renders operand-wise as mixed u8/@string span forms whose
			// '+' has no overload (CS0019); wrap the whole expression as @string so the
			// spread yields one Span<byte>.
			if bin, ok := spreadExpr.(*ast.BinaryExpr); ok && bin.Op == token.ADD {
				if exprType := v.getExprType(spreadExpr); exprType != nil {
					if basic, ok := exprType.Underlying().(*types.Basic); ok && basic.Info()&types.IsString != 0 {
						truncated := arg.String()
						arg.Reset()
						arg.WriteString(fmt.Sprintf("((@string)(%s))", truncated))
					}
				}
			}

			// A SLICED string literal — `append(dst, ".000000"[:decimals+1]...)` (go-sql-driver/mysql's
			// appendMicrosecs) — renders as the `"…"u8` ReadOnlySpan<byte> sliced in place, which has no spread
			// member (CS1061). golib's `append<T>(slice<T>, params ReadOnlySpan<T>)` binds that span as it is,
			// so it goes across with no `.ꓸꓸꓸ` and no @string copy. A literal that renders otherwise (the
			// byte-array @string of a raw-escape literal, a cast or plain literal) keeps the suffix.
			// One held in an evaluation temp ahead of the statement (hoistOperand) is that same span by the temp's name.
			if isSlicedU8StringLiteral(spreadExpr, arg.String()) || v.spanOperandTemps[arg.String()] {
				spreadSuffix = ""
			} else {
				spreadSuffix = "." + EllipsisOperator
			}
		}

		if callArgs == nil {
			result.WriteString(arg.String() + spreadSuffix)
		} else if inlined {
			// An inlined constant stays in the thunk's call and takes no eager slot.
			result.WriteString(arg.String() + spreadSuffix)
		} else {
			// A deferred-call argument that is an UNTYPED-constant REFERENCE (`io.SeekStart`,
			// a `static readonly UntypedInt`) poisons defer's delegate inference — the type
			// parameter resolves to the wrapper where the deferred method group takes the
			// default type (CS0123 ×2, poll fd_windows' deferred Seek). Cast it to the
			// constant's DEFAULT Go type; a literal is already a typed C# constant. An arg
			// the defer machinery ALREADY cast to its parameter type (castArgToType) must
			// stay — stacking the default-type cast on top re-poisons inference with the
			// default where the parameter differs (syscall exec_windows'
			// DUPLICATE_CLOSE_SOURCE, uint32 param — CS1503 regression on the first cut).
			alreadyCast := false

			if callContext != nil && callContext.castArgToType != nil {
				if castType, ok := callContext.castArgToType[i]; ok && len(castType) > 0 {
					alreadyCast = true
				}
			}

			var constExpr ast.Expr

			switch e := expr.(type) {
			case *ast.Ident:
				constExpr = e
			case *ast.SelectorExpr:
				constExpr = e.Sel
			}

			if !alreadyCast && constExpr != nil {
				if constIdent, ok := constExpr.(*ast.Ident); ok {
					if constObj, ok := v.info.ObjectOf(constIdent).(*types.Const); ok {
						// A TIGHTENED local const is declared at its concrete type, which
						// defer's inference unifies directly — and the DEFAULT-type cast
						// could even mistype it where the tightened type differs from the
						// default (see performUntypedConstAnalysis).
						if _, tightened := v.tightenedConsts[constObj]; !tightened {
							if basic, ok := constObj.Type().(*types.Basic); ok && basic.Info()&types.IsUntyped != 0 {
								wrapped := fmt.Sprintf("(%s)%s", v.getCSharpTypeName(types.Default(basic).(*types.Basic)), arg.String())
								arg.Reset()
								arg.WriteString(wrapped)
							}
						}
					}
				}
			}

			// A ж-box ref-LOWERED position under defer/go (the §3.3 boxed carve-out): the eager
			// argument (callArgs[i], written below) carries the box; the lambda BODY derives the
			// ref at invoke time — `ᴛN` becomes `ref ᴛN.DerefOrNull()`.
			if callContext != nil && callContext.multiValueSpreadArity > 1 {
				// A MULTI-VALUE call as the deferred/spawned call's SOLE argument
				// (`defer show(two())`, two returning (int, string)). Go evaluates `two()` at the
				// DEFER STATEMENT and spreads its results across `show`'s parameters when the call
				// runs. C# has no splat, so the eager argument stays the whole tuple — captured by
				// the arity-1 rung at exactly Go's moment, and evaluated exactly once — and the
				// thunk spreads its components at invoke time. Without this the single `ᴛ1` marker
				// went to a multi-parameter callee whole (`ᴛ1 => show(ᴛ1)`, CS7036/CS1501).
				components := make([]string, callContext.multiValueSpreadArity)
				spreadTuple, _ := v.getExprType(expr).(*types.Tuple)

				for ci := range components {
					components[ci] = v.spreadThunkComponent(ci, callContext.tupleSpreadParams, spreadTuple)
				}

				result.WriteString(strings.Join(components, ", "))
			} else if callContext != nil && callContext.refLoweredTempArgs != nil && callContext.refLoweredTempArgs[i] {
				result.WriteString(fmt.Sprintf("ref %s.DerefOrNull()", goDeferEagerTemp(callContext.inlineConstArgs, i)))
			} else {
				// A spread argument's eager slot holds the slice itself, and the thunk spreads it
				// (`ᴛ2.ꓸꓸꓸ`): golib's variadic span is a ref struct, which no defer or goǃ type
				// argument may be (CS9244), and Go evaluates the slice at the statement.
				result.WriteString(goDeferEagerTemp(callContext.inlineConstArgs, i) + spreadSuffix)
			}

			// The eager argument is the value Go copies at the defer or go statement; the callee's own entry copy
			// comes when the thunk runs, too late (`defer show(a); a[0] = 9` printed the write). An array, or a
			// struct holding one, read out of existing storage takes the clone here, once.
			if !cloneArrayElement && v.exprReadsValueNeedingClone(expr) {
				callArgs[i] = appendValueClone(arg.String(), v.getExprType(expr))
			} else {
				callArgs[i] = arg.String()
			}
		}

		if exprOnNewLine {
			v.indentLevel--
		}

		if forceMultiLine && i != len(exprs)-1 {
			result.WriteRune(';')
		}
	}

	// A call's comments after its last argument, before its `)`: on that argument's line they trail it
	// (`cipher(k, false /* not for reading */)`); a line comment puts the `)` on a line of its own. Only
	// for the whole argument list of the innermost call being converted, the one that opens at its `(`
	// with its first argument: a composite literal's elements come through here too, inside some
	// enclosing call, and make's size arguments (Args[1:]) are rendered here and then rebuilt. A deferred
	// call's capture render (callArgs) is not the one written either.
	if callContext != nil && callContext.callArgs == nil && !forceMultiLine && len(v.callParens) > 0 &&
		v.callParens[len(v.callParens)-1][0] == prevEndPos && v.callParens[len(v.callParens)-1][2] == exprs[0].Pos() {
		if rparen := v.callParens[len(v.callParens)-1][1]; rparen > exprs[len(exprs)-1].End() {
			if endsInLineComment, _ := v.writeListComments(result, prevEndPos, exprs[len(exprs)-1].End(), rparen, v.indentLevel+1); endsInLineComment {
				result.WriteString(v.newline)
				result.WriteString(v.indent(v.indentLevel))
			}
		}
	}

	return result.String()
}

// spreadNilSlice renders the operand of a spread of untyped nil, `f(nil...)`. Go hands the variadic parameter a
// nil slice of its own type, the value `f()` passes, so the operand is that slice's nil written as `[]T(nil)`
// converts, `slice<T>(default)`; a bare `default` gives the spread operator no type to bind to. The parameter's
// type comes from the callee's signature as the call sees it: instantiated for a generic call, and the call's
// own signature for the append builtin. False for any other call, and for a callee with no signature
// (a func value typed by a type parameter), which keeps today's rendering.
func (v *Visitor) spreadNilSlice(callExpr *ast.CallExpr) (string, bool) {
	if !callExpr.Ellipsis.IsValid() || len(callExpr.Args) == 0 {
		return "", false
	}

	if tv, ok := v.info.Types[callExpr.Args[len(callExpr.Args)-1]]; !ok || !tv.IsNil() {
		return "", false
	}

	calleeType := v.info.TypeOf(callExpr.Fun)

	if calleeType == nil {
		return "", false
	}

	signature, ok := calleeType.Underlying().(*types.Signature)

	if !ok || signature.Params().Len() == 0 {
		return "", false
	}

	paramType := signature.Params().At(signature.Params().Len() - 1).Type()

	if _, ok := paramType.Underlying().(*types.Slice); !ok {
		return "", false
	}

	return v.getCSharpTypeName(paramType) + "(default)", true
}

// isSlicedU8StringLiteral reports whether a spread operand is a string LITERAL sliced in place that rendered as a `"…"u8`
// ReadOnlySpan<byte>: `"lit"u8[1..]`, `("lit"u8).slice(0, n)`, the joined `("ab"u8 + "cd"u8).slice(0, n)`. The rendering
// decides it, not the AST alone: the literal's form is context-dependent (a raw-escape literal renders a byte-array
// @string, a cast or hoisted literal an @string), and every @string form keeps its `.ꓸꓸꓸ`. Go admits a string spread only
// into append with a []byte core type, so the operand is always a byte span there.
func isSlicedU8StringLiteral(spreadExpr ast.Expr, rendered string) bool {
	if _, isSlice := ast.Unparen(spreadExpr).(*ast.SliceExpr); !isSlice {
		return false
	}

	rest := rendered

	for {
		rest = strings.TrimLeft(rest, "(")
		after, isU8 := cutU8Literal(rest)

		if !isU8 {
			return false
		}

		rest = strings.TrimLeft(after, ")")

		if joined, ok := strings.CutPrefix(rest, " + "); ok {
			rest = joined
			continue
		}

		return strings.HasPrefix(rest, "[") || strings.HasPrefix(rest, ".slice(")
	}
}

// cutU8Literal returns what follows the `"…"u8`, `@"…"u8` or raw `"""…"""u8` literal text begins with, and whether it
// begins with one.
func cutU8Literal(text string) (string, bool) {
	if fence := text[:len(text)-len(strings.TrimLeft(text, `"`))]; len(fence) >= 3 {
		_, after, closed := strings.Cut(text[len(fence):], fence)

		if !closed {
			return "", false
		}

		return strings.CutPrefix(after, "u8")
	}

	verbatim := strings.HasPrefix(text, `@"`)
	text = strings.TrimPrefix(text, "@")

	if !strings.HasPrefix(text, `"`) {
		return "", false
	}

	for i := 1; i < len(text); i++ {
		switch {
		case text[i] == '\\' && !verbatim:
			i++
		case text[i] == '"' && verbatim && strings.HasPrefix(text[i+1:], `"`):
			i++
		case text[i] == '"':
			return strings.CutPrefix(text[i+1:], "u8")
		}
	}

	return "", false
}
