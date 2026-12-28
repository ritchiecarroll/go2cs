// visitSelectStmt.go - Gbtc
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
	"strconv"
	"strings"
)

// visitSelectStmt wraps the core emission with the labeled-statement break target, as
// visitSwitchStmt does: a LABELED select's `break Label` statements emit `goto break_Label`, so the
// label must be declared after the select (CS0159 without it).
func (v *Visitor) visitSelectStmt(selectStmt *ast.SelectStmt, target LabeledStmtContext) {
	v.visitSelectStmtCore(selectStmt, target.label)

	if len(target.label) > 0 {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("%s:;", getBreakLabelName(target.label))
	}
}

// label names the select's own label, if any, for the terminating-clause test.
func (v *Visitor) visitSelectStmtCore(selectStmt *ast.SelectStmt, label string) {
	v.noteClauseSpans(selectStmt.Body)

	var comClauses []*ast.CommClause
	var defaultClause *ast.CommClause
	hasDefault := false

	for _, stmt := range selectStmt.Body.List {
		if comClause, ok := stmt.(*ast.CommClause); ok {

			if comClause.Comm == nil {
				defaultClause = comClause
				hasDefault = true
			} else {
				comClauses = append(comClauses, comClause)
			}
		} else {
			v.showWarning("@visitSelectStmt - unexpected Stmt type (non CommClause) encountered in SelectStmt")
		}
	}

	// `select {}` blocks forever. Emit the call as a statement: an empty `switch (select()) {}`
	// block is CS1522 (net/http/httptest's serve flag).
	if len(comClauses) == 0 && !hasDefault {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("select();")

		// It is a terminating statement C# cannot see past, so a value-returning function ending in
		// it takes the same unreachable trailing return the switch form gets below (CS0161 without
		// it: net/rpc's `func (WriteFailCodec) ReadResponseHeader(*Response) error { select {} }`).
		if !v.namedReturnDeferMode && v.currentReturnSignature != nil && v.currentReturnSignature.Results().Len() > 0 {
			v.outputBuilder.WriteString(v.newline)
			v.writeOutput("return default;")
		}

		return
	}

	// Ensure default clause is the last clause
	if hasDefault {
		comClauses = append(comClauses, defaultClause)
		v.holdClauseComments(defaultClause.Colon)
		defer v.releaseClauseComments(defaultClause.Colon)
	}

	// Go evaluates EVERY case's operands — a receive case's channel operand, and a send case's
	// channel operand AND right-hand-side value expression — exactly ONCE, IN SOURCE ORDER, on
	// entering the select. Two defects follow from leaving an operand inline in the registration
	// argument list:
	//
	//   EVALUATED TWICE — a RECEIVE case's operand appears both in the registration call and
	//   again as the winning guard's receiver, so a non-referentially-stable operand
	//   (`case <-time.After(d):`, a fresh-channel factory, or even a bare identifier that the
	//   guard's out-target expression reassigns before the struct receiver is read) re-evaluates
	//   to a DIFFERENT channel, and the select runtime's pending-frame core match (correctly)
	//   refuses to deliver the committed value.
	//
	//   EVALUATED OUT OF ORDER — C# evaluates the registration arguments in argument order,
	//   i.e. AFTER every hoisted temp, so a select whose first case is a SEND observed its
	//   operands after a later receive case's: [recv-chan, send-chan, send-val] where Go's
	//   order is [send-chan, send-val, recv-chan].
	//
	// So hoist every case's operands into a select-scoped temp, emitted in strict source order,
	// leaving the registration list naming only temps. Uniform — bare identifiers too: the
	// out-target expression runs before a struct method call reads its receiver, so ANY operand
	// can change under the guard (stability analysis of the out-target is a losing game), and
	// channel<T> struct copies share one core, so the temp preserves identity.
	//
	// A SEND case hoists its WHOLE REGISTRATION CALL (`var selᴛN = <chan>.ᐸꟷ(<value>, ꟷ);`)
	// rather than two separate operand temps. That is both legal and stronger: `Sending`/
	// `ᐸꟷ(v, ꟷ)` only BUILDS a SelectOp descriptor — the communication is performed later by the
	// runtime commit inside `select`/`trySelect` — so moving the call ahead of the switch moves no
	// send; the call evaluates its receiver then its argument, i.e. channel operand then value
	// expression, contiguously and in source order, exactly Go's rule; and the value expression
	// keeps its ORIGINAL argument position, so every implicit conversion the `in T` parameter
	// applies (untyped-constant narrowing to the element type, interface-adapter wrap,
	// @string/nint boxing, array clone — see convSendValueExpr) is preserved by construction. A
	// separate value temp would have to re-render the element type to declare itself, and `var`
	// inference is provably wrong there: `case bch <- 200:` on a `chan byte` becomes
	// `var t = 200;` (an int) which no longer converts to byte at the call — CS1503.
	//
	// An operand can itself need a pre-statement — a value forwarding a multi-value call
	// (`case ch <- must(pair()):` spreads as `var (ᴛ1, ᴛ2) = pair();`, then `must(ᴛ1, ᴛ2)`), a
	// captured func literal's snapshot. The select is a statement, so each case's operands convert
	// against a statement sink exactly as the plain send statement's do (visitSendStmt), and the
	// sink is flushed immediately before that case's temp, keeping cross-case source order. When the
	// VALUE spills, its pre-statement would run ahead of the channel operand still sitting in the
	// registration call, so the channel operand is pinned to its own temp first.
	caseTemps := make(map[int]string)

	savedHoist := v.hoistedDecls

	flushHoist := func(hoist *strings.Builder) {
		// The decls carry their own leading newline + indentation; the temp below adds its own.
		if hoist.Len() > 0 {
			v.outputBuilder.WriteString(strings.TrimRight(hoist.String(), " \t\r\n"))
			hoist.Reset()
		}
	}

	for i, comClause := range comClauses {
		if comClause.Comm == nil {
			continue
		}

		var hoisted string

		hoistBuf := &strings.Builder{}
		v.hoistedDecls = hoistBuf

		if sendStmt, ok := comClause.Comm.(*ast.SendStmt); ok {
			// Go reads the case's channel and value after the calls in them (operandOrder.go).
			v.operandOrderTargets = v.operandSendTargets(sendStmt)
			endOperandOrder := v.beginOperandOrder(nil, false, sendStmt.Chan, sendStmt.Value)

			chanOperand := v.selectChanOperand(sendStmt.Chan, v.convExpr(sendStmt.Chan, nil))
			_, chanPlanned := v.operandTemps[ast.Unparen(sendStmt.Chan)]
			flushHoist(hoistBuf)

			sendValue := v.convSendValueExpr(sendStmt)
			endOperandOrder()

			if hoistBuf.Len() > 0 {
				// A channel operand the operand order moved ahead of the value's spill reads its temp already.
				if !chanPlanned {
					chanTemp := getGlobalTempVarName("sel")
					v.outputBuilder.WriteString(v.newline)
					v.writeOutput("var %s = %s;", chanTemp, chanOperand)
					chanOperand = chanTemp
				}

				flushHoist(hoistBuf)
			}

			hoisted = v.sendRegistration(chanOperand, sendValue, v.chanOperatorSpelling(sendStmt.Chan))
		} else {
			var chanExpr ast.Expr

			// Go's RecvExpr is a "(possibly parenthesized) receive operation", so every reader of a case's receive
			// looks through parentheses: `case r, ok := (<-ch):` is the receive `case r, ok := <-ch:`.
			if assignStmt, ok := comClause.Comm.(*ast.AssignStmt); ok {
				if (len(assignStmt.Lhs) == 1 || len(assignStmt.Lhs) == 2) && len(assignStmt.Rhs) == 1 {
					if unaryExpr, ok := ast.Unparen(assignStmt.Rhs[0]).(*ast.UnaryExpr); ok && unaryExpr.Op == token.ARROW {
						chanExpr = unaryExpr.X
					}
				}
			} else if exprStmt, ok := comClause.Comm.(*ast.ExprStmt); ok {
				if unaryExpr, ok := ast.Unparen(exprStmt.X).(*ast.UnaryExpr); ok && unaryExpr.Op == token.ARROW {
					chanExpr = unaryExpr.X
				}
			}

			if chanExpr == nil {
				continue
			}

			// Go reads the case's channel after the calls in it (operandOrder.go), a copied method value's receiver
			// included.
			endOperandOrder := v.beginOperandOrder(nil, false, chanExpr)
			hoisted = v.selectChanOperand(chanExpr, v.convExpr(chanExpr, nil))
			endOperandOrder()
			flushHoist(hoistBuf)
		}

		// A case whose channel is one plain identifier names its temp after that channel (`var quitᴛ1 = quit;`,
		// `var cᴛ1 = c.ᐸꟷ(x, ꓸꓸꓸ);`), as a switch tag's temp does (switchTagTempPrefix). The "sel" name stays taken,
		// so later temps keep their numbers.
		tempName := getGlobalTempVarName("sel")

		if prefix := switchTagTempPrefix(selectCaseChannel(comClause), v.info); prefix != "" {
			tempName = v.getTempVarName(prefix)
		}

		caseTemps[i] = tempName

		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("var %s = %s;", tempName, hoisted)
	}

	v.hoistedDecls = savedHoist

	v.outputBuilder.WriteString(v.newline)

	v.writeOutput("switch (")

	// Both select forms register every comm case as a golib SelectOp and dispatch on the ordinal
	// of the single case the runtime commits: the blocking form calls `select(…)` (selectgo —
	// commits one ready case uniformly at random or parks), the default form calls `trySelect(…)`
	// (the same poll pass, returning -1 when nothing is ready so the C# `default:` label runs).
	// Send cases are performed BY the runtime commit, so their case labels carry no guard;
	// receive cases keep their `when ch.ꟷᐳ(out v):` guard, which consumes the committed value
	// from the runtime's per-thread pending slot.
	if hasDefault {
		v.outputBuilder.WriteString("builtin.trySelect(")
	} else {
		v.outputBuilder.WriteString("select(")
	}

	{
		regIndex := 0

		for i, comClause := range comClauses {
			// The default clause (appended last) registers nothing.
			if comClause.Comm == nil {
				continue
			}

			if regIndex > 0 {
				v.outputBuilder.WriteString(", ")
			}

			regIndex++
			handled := false

			// Check if CommClause.Comm is an AssignStmt
			if assignStmt, ok := comClause.Comm.(*ast.AssignStmt); ok {
				lhsCount := len(assignStmt.Lhs)

				if (lhsCount == 1 || lhsCount == 2) && len(assignStmt.Rhs) == 1 {
					rhs := assignStmt.Rhs[0]

					if unaryExpr, ok := ast.Unparen(rhs).(*ast.UnaryExpr); ok {
						if unaryExpr.Op == token.ARROW {

							if v.chanOperatorSpelling(unaryExpr.X) {
								v.outputBuilder.WriteString(ChannelLeftOp)
								// A NAMED channel operand names the element type explicitly —
								// generic inference cannot see through the wrapper
								// (see namedChanElemTypeArg).
								v.outputBuilder.WriteString(v.namedChanElemTypeArg(unaryExpr.X))
								v.outputBuilder.WriteRune('(')
								v.outputBuilder.WriteString(caseTemps[i])
								v.outputBuilder.WriteString(", ")
								v.outputBuilder.WriteString(EllipsisOperator)
								v.outputBuilder.WriteRune(')')
							} else {
								v.outputBuilder.WriteString(caseTemps[i])
								v.outputBuilder.WriteString(".Receiving")
							}
							handled = true
						}
					}
				} else {
					assignment := v.getPrintedNode(assignStmt)
					v.showWarning("@visitSelectStmt - Failed to resolve expected 'AssignStmt' arguments: %s", assignment)
					v.outputBuilder.WriteString(fmt.Sprintf("/* %s */", assignment))
				}
			} else if _, ok := comClause.Comm.(*ast.SendStmt); ok {
				// The whole registration call was hoisted above (source-order operand
				// evaluation); the list names only the temp holding its SelectOp.
				v.outputBuilder.WriteString(caseTemps[i])
				handled = true
			} else if exprStmt, ok := comClause.Comm.(*ast.ExprStmt); ok {
				if unaryExpr, ok := ast.Unparen(exprStmt.X).(*ast.UnaryExpr); ok {
					if unaryExpr.Op == token.ARROW {
						if v.chanOperatorSpelling(unaryExpr.X) {
							v.outputBuilder.WriteString(ChannelLeftOp)
							// A NAMED channel operand names the element type explicitly —
							// generic inference cannot see through the wrapper
							// (see namedChanElemTypeArg).
							v.outputBuilder.WriteString(v.namedChanElemTypeArg(unaryExpr.X))
							v.outputBuilder.WriteRune('(')
							v.outputBuilder.WriteString(caseTemps[i])
							v.outputBuilder.WriteString(", ")
							v.outputBuilder.WriteString(EllipsisOperator)
							v.outputBuilder.WriteRune(')')
						} else {
							v.outputBuilder.WriteString(caseTemps[i])
							v.outputBuilder.WriteString(".Receiving")
						}
						handled = true
					}
				}
			}

			if !handled {
				v.showWarning("%s", "@visitSelectStmt - unexpected Stmt type \""+v.getPrintedNode(comClause.Comm)+"\" encountered in SelectStmt")
			}
		}
	}

	v.outputBuilder.WriteRune(')')

	v.outputBuilder.WriteString(") {")
	v.outputBuilder.WriteString(v.newline)

	for i, comClause := range comClauses {
		if i > 0 {
			v.outputBuilder.WriteString(v.newline)
		}

		v.writeAboveLabelComments(comClause.Colon)

		// visitStmt resets this per statement, but an EMPTY clause body (a bare `default:` — io
		// pipe.go read's poll select) never calls visitStmt, so the flag would carry the PREVIOUS
		// clause's terminal `return` and suppress the mandatory `break;` (C# requires every switch
		// section to end in a jump: CS8070 on a final `default:`, CS0163 otherwise).
		v.lastStatementWasReturn = false

		// Escaping comm-clause bindings receive into a temp and box it at the top of the
		// clause body (see selectCommBinding); the label emission below collects the decls.
		var commBoxDecls []string

		if comClause.Comm == nil {
			v.writeOutput("default: {")
		} else {
			v.writeOutput("case ")
			v.outputBuilder.WriteString(strconv.Itoa(i))

			if comClause.Comm != nil {
				// Check if CommClause.Comm is an AssignStmt
				if assignStmt, ok := comClause.Comm.(*ast.AssignStmt); ok {
					lhsCount := len(assignStmt.Lhs)

					if (lhsCount == 1 || lhsCount == 2) && len(assignStmt.Rhs) == 1 {
						lhs := assignStmt.Lhs[0]
						rhs := assignStmt.Rhs[0]

						if unaryExpr, ok := ast.Unparen(rhs).(*ast.UnaryExpr); ok {
							if unaryExpr.Op == token.ARROW {
								v.outputBuilder.WriteString(" when ")
								v.outputBuilder.WriteString(caseTemps[i])
								v.outputBuilder.WriteRune('.')

								if v.chanOperatorSpelling(unaryExpr.X) {
									v.outputBuilder.WriteString(ChannelRightOp)
								} else {
									v.outputBuilder.WriteString("Received")
								}

								v.outputBuilder.WriteString("(out ")

								if assignStmt.Tok == token.DEFINE {
									if v.options.preferVarDecl {
										v.outputBuilder.WriteString("var ")
									} else {
										exprType := convertToCSTypeName(v.getExpressionTypeName(lhs, false))
										v.outputBuilder.WriteString(exprType)
										v.outputBuilder.WriteRune(' ')
									}
								}

								var boundName, boxDecl string

								received := selectReceivedType(v.getType(unaryExpr.X, false))

								if _, isHeader := v.headerStoreBox(lhs); isHeader && assignStmt.Tok == token.ASSIGN {
									// A header, or a word, that is a view (headerStore.go): the store tells golib.
									temp := v.getTempVarName(valueAssignTempRoot(lhs))
									store, _ := v.headerStoreValue(lhs, received, temp)

									v.outputBuilder.WriteString("var " + temp)
									commBoxDecls = append(commBoxDecls, store)
								} else if target, isProperty := v.headerPropertyTarget(lhs); isProperty {
									// A field of a header that is a view (headerStore.go) is stored by its property, which is no out argument.
									temp := v.getTempVarName(valueAssignTempRoot(lhs))

									v.outputBuilder.WriteString("var " + temp)
									commBoxDecls = append(commBoxDecls, fmt.Sprintf("%s = %s;", target, temp))
								} else if v.valueAssignInPlace(assignStmt, lhs) {
									// An existing location that owns array storage (P5's C5): receive into a temporary and
									// take it in place first in the clause body, so what was taken from the location before
									// the select still names it.
									lhsType := v.info.TypeOf(lhs)
									temp := v.getTempVarName(valueAssignTempRoot(lhs))
									starContext := DefaultStarExprContext()
									starContext.inLhsAssign = true
									target := v.valueAssignTarget(lhs, lhsType, v.convExpr(lhs, append(writtenTargetContexts(lhs), starContext)))

									v.outputBuilder.WriteString("var " + temp)
									commBoxDecls = append(commBoxDecls, v.valueAssignCall(v.valueAssignMethodAt(lhs), target, temp)+";")
								} else {
									boundName, boxDecl = v.selectCommBinding(lhs, assignStmt.Tok == token.DEFINE, received)
									v.outputBuilder.WriteString(boundName)

									if boxDecl != "" {
										commBoxDecls = append(commBoxDecls, boxDecl)
									}

									if commit := v.headerFieldCommitAfter(lhs); commit != "" {
										commBoxDecls = append(commBoxDecls, strings.TrimSpace(commit))
									}
								}

								if lhsCount == 2 {
									v.outputBuilder.WriteString(", out ")

									if assignStmt.Tok == token.DEFINE {
										if v.options.preferVarDecl {
											v.outputBuilder.WriteString("var ")
										} else {
											v.outputBuilder.WriteString("bool ")
										}
									}

									boundName, boxDecl = v.selectCommBinding(assignStmt.Lhs[1], assignStmt.Tok == token.DEFINE, types.Typ[types.Bool])
									v.outputBuilder.WriteString(boundName)

									if boxDecl != "" {
										commBoxDecls = append(commBoxDecls, boxDecl)
									}
								}

								v.outputBuilder.WriteRune(')')
							}
						}
					}
				} else if exprStmt, ok := comClause.Comm.(*ast.ExprStmt); ok {
					// (No SendStmt arm: a SEND comm case deliberately gets a bare `case N:` label
					// in BOTH forms — the runtime call in the switch expression (`select`/
					// `trySelect`) performed the winning send itself, so a guard here would either
					// send the value a second time or fail and silently skip the chosen clause
					// body. Go's remaining rules live in the runtime: a nil channel is never
					// ready, and a send on a CLOSED channel panics — even when a default exists —
					// rather than falling to the default.)
					if unaryExpr, ok := ast.Unparen(exprStmt.X).(*ast.UnaryExpr); ok {
						if unaryExpr.Op == token.ARROW {
							v.outputBuilder.WriteString(" when ")
							v.outputBuilder.WriteString(caseTemps[i])
							v.outputBuilder.WriteRune('.')

							if v.chanOperatorSpelling(unaryExpr.X) {
								v.outputBuilder.WriteString(ChannelRightOp)
							} else {
								v.outputBuilder.WriteString("Received")
							}

							v.outputBuilder.WriteString("(out _)")
						}
					}
				}
			}

			v.outputBuilder.WriteString(": {")
		}

		v.indentLevel++

		for _, boxDecl := range commBoxDecls {
			v.outputBuilder.WriteString(v.newline)
			v.writeOutput("%s", boxDecl)
		}

		v.visitStatementList(comClause.Body, comClause.Colon)

		v.outputBuilder.WriteString(v.newline)

		if !v.lastStatementWasReturn || v.lastReturnIndentLevel != v.indentLevel {
			v.writeOutputLn("break;")
		}

		v.indentLevel--
		v.writeOutput("}")
	}

	v.outputBuilder.WriteRune('}')

	// A blocking select (no `default:`) lowers to `switch (select(…))` whose sections are guarded
	// `case N when <recv>:` labels — C# cannot prove the switch exhaustive, so a value-returning
	// function ending in it fails CS0161 even though Go's spec makes such a select (every comm
	// clause terminating, no select-level break) a terminating statement. Mirror visitSwitchStmt's
	// guarded-terminal-default emission: an unreachable trailing `return default;`. A clause that
	// can fall OUT (a select-targeting `break`, bare or labeled, or a non-terminating body) disqualifies — the
	// trailing return would be reachable and silently return the zero value. Skip in
	// namedReturnDefer mode (void wrapper — a value return is CS8030, and none is needed).
	if !hasDefault && !v.namedReturnDeferMode && v.currentReturnSignature != nil && v.currentReturnSignature.Results().Len() > 0 {
		allClausesTerminal := true

		for _, comClause := range comClauses {
			if caseBodyHasSwitchBreak(comClause.Body) || hasBreakList(comClause.Body, strings.TrimPrefix(label, "@"), false) ||
				!isTerminatingStmtList(comClause.Body, v.info) {
				allClausesTerminal = false
				break
			}
		}

		if allClausesTerminal {
			v.outputBuilder.WriteString(v.newline)
			v.writeOutput("return default;")
		}
	}
}

// sendRegistration renders a SEND comm case's golib registration expression — `<chan>.ᐸꟷ(<value>,
// ꟷ)`, or `<chan>.Sending(<value>)` in named-method mode. Rendered as a unit so visitSelectStmt can
// hoist it whole into a select-scoped temp: the call BUILDS a SelectOp descriptor and performs no
// communication, its receiver-then-argument evaluation is exactly Go's channel-then-value source
// order, and the value expression keeps its original argument position so every implicit conversion
// convSendValueExpr relies on the `in T` parameter to apply survives untouched. The caller converts
// both operands (channel first) so any pre-statement they spill is placed before the registration.
func (v *Visitor) sendRegistration(chanOperand string, sendValue string, operators bool) string {
	var reg strings.Builder

	reg.WriteString(chanOperand)
	reg.WriteRune('.')

	if operators {
		reg.WriteString(ChannelLeftOp)
	} else {
		reg.WriteString("Sending")
	}

	reg.WriteRune('(')
	reg.WriteString(sendValue)

	if operators {
		reg.WriteString(", ")
		reg.WriteString(EllipsisOperator)
	}

	reg.WriteRune(')')

	return reg.String()
}

// selectCommBinding returns the identifier bound in a comm-clause's `out` slot and, when a
// DEFINE-mode binding escapes to the heap, the box declaration that must open the clause body.
// A `case result := <-ch:` whose bound variable has its address taken in the clause body
// (`c.crashMinimizing = &result`, internal/fuzz coordinatorLoop) needs the same `Ꮡresult` heap
// companion an escaping `:=` local gets — the body's address-of emission references it (CS0103
// without) — but the `when` guard's `out var` slot cannot declare a ref local. Receive into a
// uniquely-numbered temp instead, and open the clause body with the entry-time box pattern
// proven by visitFuncDecl's escaping-parameter preamble: `ref var result = ref heap(resultᴛ1,
// out var Ꮡresult);`. The gate is identHasHeapBox — the exact predicate the body's `&name`
// emission uses — so the box is declared iff it is referenced. The alias/box names mirror
// convertToHeapTypeDecl: the value alias takes the SANITIZED analyzed name, the box the raw
// analyzed name behind the Ꮡ prefix (matching boxBaseName's resolution at every `&name` site).
// A non-escaping binding keeps the direct `out var <name>` form (preserving the shadow-rename
// path — convExpr renders the analyzed name, e.g. `errΔ5`), and an ASSIGN-mode rebind of an
// existing boxed local already writes through its ref alias — both unchanged, no churn.
//
// received is the type the slot receives: the channel's element type for the value, bool for the
// second (ok) value. An ASSIGN-mode target of another type the value is only assignable to (see
// selectReceiveConverts) receives into a temp, stored as the clause body's first statement.
func (v *Visitor) selectCommBinding(lhs ast.Expr, isDefine bool, received types.Type) (boundName string, boxDecl string) {
	if isDefine {
		if ident, ok := lhs.(*ast.Ident); ok && ident.Name != "_" {
			if obj := v.info.Defs[ident]; obj != nil && v.identHasHeapBox(obj, v.getIdentType(ident)) {
				csIDName := v.getIdentName(ident)
				tempName := v.getBindingTempVarName(csIDName)

				return tempName, fmt.Sprintf("ref var %s = ref %s(%s, out var %s%s);", getSanitizedIdentifier(csIDName), v.heapIntrinsicName(), tempName, AddressPrefix, csIDName)
			}
		}
	}

	// A MAP ELEMENT target (`case m[k] = <-ch:`) is a C# indexer, which cannot take an `out` slot (CS0206), and a
	// target whose type differs from the received one takes no conversion in an `out` slot (CS1503): receive into a
	// temp and store it as the clause body's first statement, converted as an assignment converts. Go evaluates the
	// target's operands only for the chosen case, after the receive, which is where the store runs.
	if !isDefine {
		if isMap, converts := v.selectMapElementTarget(lhs), v.selectReceiveConverts(lhs, received); isMap || converts {
			tempName := v.getTempVarName(valueAssignTempRoot(lhs))
			value := tempName

			if converts {
				value = v.selectReceivedValue(lhs, received, tempName)
			}

			return "var " + tempName, v.selectReceiveStore(lhs, value)
		}
	}

	// A deref-aliased pointer (`case p = <-ch:` on a `*T` parameter, or on the direct-ж receiver) binds the
	// value alias `ref var p = ref Ꮡp.DerefOrNull()`, which cannot take a pointer: receive into the box `Ꮡp`
	// and re-alias first in the clause body, as an assignment repoints it (`Ꮡp = …; p = ref Ꮡp.DerefOrNull();`).
	// Rendering the alias wrote the received pointer into the pointee slot (CS1503, and the caller's object).
	if !isDefine {
		if boxName, reAlias := v.selectRepointedPointerBinding(lhs); boxName != "" {
			return boxName, reAlias
		}
	}

	return v.convExpr(lhs, writtenTargetContexts(lhs)), ""
}

// selectReceivedType returns the type a receive from a value of channel type t yields: its element type, read through
// a type parameter's channel core; nil when t has no channel core.
func selectReceivedType(t types.Type) types.Type {
	if channel := typeChanCore(t); channel != nil {
		return channel.Elem()
	}

	return nil
}

// selectMapElementTarget reports whether a comm clause's target is a map element (`case m[k] = <-ch:`), which a C#
// indexer stores and no `out` slot can name (CS0206). A type parameter constrained `~map[K]V` indexes the same way.
func (v *Visitor) selectMapElementTarget(lhs ast.Expr) bool {
	index, ok := ast.Unparen(lhs).(*ast.IndexExpr)

	if !ok {
		return false
	}

	xType := v.info.TypeOf(index.X)

	if xType == nil {
		return false
	}

	if tp, isTypeParam := types.Unalias(xType).(*types.TypeParam); isTypeParam {
		return typeParamMapCore(tp) != nil
	}

	_, isMap := xType.Underlying().(*types.Map)

	return isMap
}

// selectReceiveConverts reports whether an ASSIGN-mode comm clause target has a type other than the one received,
// which Go assigns (the value is assignable to it) and a C# `out` slot cannot: `out` takes no conversion at all, not
// even an implicit one (CS1503). The shapes are a defined pointer or slice type and its underlying literal
// (`type np *node`: a `chan np` into a `*node`, or a `chan *node` into an `np`), a concrete value into an interface
// (`case err = <-errc:` on a `chan *MyErr`), and a defined bool for the ok value.
func (v *Visitor) selectReceiveConverts(lhs ast.Expr, received types.Type) bool {
	if received == nil {
		return false
	}

	if ident, ok := ast.Unparen(lhs).(*ast.Ident); ok && ident.Name == "_" {
		return false
	}

	lhsType := v.getType(lhs, false)

	return lhsType != nil && !types.Identical(lhsType, received)
}

// selectReceivedValue returns the temp a converting comm clause received into, converted to the target's type as an
// assignment converts its value. The temp has no AST of its own, so it takes the by-type conversion every
// converter-minted temp bound for a typed slot takes (spreadResultForParam, as a spread argument and a forwarded
// result do): a non-empty interface takes the interface conversion (the adapter a pointer needs, and its implement
// record); the empty interface takes the typed-nil boundary, so a nil *T stays Go's non-nil interface over a nil
// pointer (`b = bᴛ1.OrTypedNil();`, as the plain assignment's `b = p.OrTypedNil()`); a func type of another delegate
// takes the nil-safe delegate copy; every other assignable pair is an implicit C# conversion.
func (v *Visitor) selectReceivedValue(lhs ast.Expr, received types.Type, tempName string) string {
	return v.spreadResultForParam(v.getType(lhs, false), received, tempName)
}

// selectReceiveStore renders the clause body's first statement for a comm clause that received into a temp: the
// store of value into the target, written as an assignment writes it. A map element renders as an assignment's
// target (a READ of a map of arrays takes the zero-factory indexer, which has no setter), and a deref-aliased pointer
// repoints its box and re-aliases (see selectRepointedPointerBinding).
func (v *Visitor) selectReceiveStore(lhs ast.Expr, value string) string {
	if boxName, reAlias := v.selectRepointedPointerBinding(lhs); boxName != "" {
		if reAlias == "" {
			return fmt.Sprintf("%s = %s;", boxName, value)
		}

		return fmt.Sprintf("%s = %s; %s", boxName, value, reAlias)
	}

	return fmt.Sprintf("%s = %s;", v.convExpr(lhs, writtenTargetContexts(lhs)), value)
}

// selectRepointedPointerBinding returns the box a comm clause receives into when its ASSIGN-mode target is a
// deref-aliased pointer, and the re-alias that opens the clause body (empty inside a func literal, where the
// alias is an enclosing ref local that cannot be rebound, and for a parameter that reads through its box). It mirrors
// the assignment emitter's box-reassignment triggers: a real `*T` (or erased pointer-core) parameter, or the
// current method's direct-ж receiver. Anything else returns "".
func (v *Visitor) selectRepointedPointerBinding(lhs ast.Expr) (boxName string, reAlias string) {
	ident, ok := ast.Unparen(lhs).(*ast.Ident)

	if !ok || ident.Name == "_" {
		return "", ""
	}

	_, isRealPointer := v.paramPointerType(v.getIdentType(ident))

	if !(v.identIsParameter(ident) && isRealPointer) && !v.exprIsCurrentDirectBoxReceiver(ident) {
		return "", ""
	}

	context := DefaultIdentContext()
	context.isPointer = true
	boxName = v.convExpr(ident, []ExprContext{context})

	if !strings.HasPrefix(boxName, AddressPrefix) || strings.Contains(boxName, ".") {
		return "", ""
	}

	// A parameter a func literal repoints has no alias at all: it reads through its box everywhere.
	if v.boxNameReadsThroughBox(boxName) || v.lambdaCapture != nil && v.lambdaCapture.conversionInLambda {
		return boxName, ""
	}

	return boxName, fmt.Sprintf("%s = ref %s.%s;", v.pointerAliasName(ident, boxName[len(AddressPrefix):]), boxName, NilDeferringDerefAccessor)
}

// selectCaseChannel returns the channel expression of a select case: the send statement's channel, or the operand of
// the receive in `<-ch`, `v := <-ch` or `v, ok = <-ch`, parenthesized or not; nil for the default case.
func selectCaseChannel(comClause *ast.CommClause) ast.Expr {
	switch comm := comClause.Comm.(type) {
	case *ast.SendStmt:
		return comm.Chan
	case *ast.AssignStmt:
		if len(comm.Rhs) == 1 {
			if unaryExpr, ok := ast.Unparen(comm.Rhs[0]).(*ast.UnaryExpr); ok && unaryExpr.Op == token.ARROW {
				return unaryExpr.X
			}
		}
	case *ast.ExprStmt:
		if unaryExpr, ok := ast.Unparen(comm.X).(*ast.UnaryExpr); ok && unaryExpr.Op == token.ARROW {
			return unaryExpr.X
		}
	}

	return nil
}
