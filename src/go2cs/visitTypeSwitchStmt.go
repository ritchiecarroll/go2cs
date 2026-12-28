// visitTypeSwitchStmt.go - Gbtc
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
	"strings"
)

// visitTypeSwitchStmt wraps the core emission with the labeled-statement break target
// (see visitSwitchStmt - same CS0159 rule).
func (v *Visitor) visitTypeSwitchStmt(typeSwitchStmt *ast.TypeSwitchStmt, target LabeledStmtContext) {
	v.visitTypeSwitchStmtCore(typeSwitchStmt)

	if len(target.label) > 0 {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("%s:;", getBreakLabelName(target.label))
	}
}

func (v *Visitor) visitTypeSwitchStmtCore(typeSwitchStmt *ast.TypeSwitchStmt) {
	v.noteClauseSpans(typeSwitchStmt.Body)
	defer v.trimTrailingLineBreak()

	var caseClauses []*ast.CaseClause

	for _, stmt := range typeSwitchStmt.Body.List {
		if caseClause, ok := stmt.(*ast.CaseClause); ok {
			caseClauses = append(caseClauses, caseClause)
		} else {
			v.showWarning("@visitTypeSwitchStmt - unexpected Stmt type (non CaseClause) encountered in TypeSwitchStmt: %T", stmt)
		}
	}

	// Any declared variable is scoped to the switch statement, so it gets a sub-block, unless
	// analyzeInitScopes cleared the init to be a statement of the enclosing block, as Go writes it.
	initBraced := typeSwitchStmt.Init != nil && v.initScopeShapes[typeSwitchStmt] != initScopeDropped

	if initBraced {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("{")
		v.indentLevel++
	}

	if typeSwitchStmt.Init != nil {
		v.visitStmt(typeSwitchStmt.Init, []StmtContext{})
	}

	var targetIdent, typeVar, guardExpr, operandExpr string
	var guardIdent *ast.Ident
	assign := typeSwitchStmt.Assign

	// A multi-value spread in the guard's operand (`switch v := wrap(g()).(type)`) spills its results and evaluates the
	// operand once into a temp ahead of the switch, as a switch tag does (hoistSpreadTag): every later rendering of the
	// operand, the re-binding arms' included, reads the temp.
	var guardOperand ast.Expr

	if exprStmt, ok := assign.(*ast.ExprStmt); ok {
		if typeAssert, ok := exprStmt.X.(*ast.TypeAssertExpr); ok {
			guardOperand = typeAssert.X
		}
	} else if assignStmt, ok := assign.(*ast.AssignStmt); ok && len(assignStmt.Rhs) == 1 {
		if typeAssert, ok := assignStmt.Rhs[0].(*ast.TypeAssertExpr); ok {
			guardOperand = typeAssert.X
		}
	}

	spreadGuard := false

	if guardOperand != nil {
		// Go evaluates the guard once, before the cases, reading its operands after the calls in it (operandOrder.go),
		// so its prelude goes before the switch, as a switch tag's does: `var evalᴛ1 = k.Inc(); var kʗ1 = k;`.
		endOperandOrder := v.beginOperandOrderPrelude(guardOperand)
		defer endOperandOrder()

		if endSpreadGuard := v.hoistSpreadTag(guardOperand); endSpreadGuard != nil {
			defer endSpreadGuard()
			// A guard that holds only a copied method value (`switch v := any(store(c.Get)).(type)`) has its copy
			// written ahead and its rendering saved, not a temp, so the side-effect hoist below still evaluates it
			// once for an arm that re-binds it.
			spreadGuard = len(v.spreadSources([]ast.Expr{guardOperand})) > 0
		}
	}

	// Check if the assignment statement is a ExprStmt
	if exprStmt, ok := assign.(*ast.ExprStmt); ok {
		operandExpr = v.convExpr(exprStmt.X, nil)
	} else {
		assignStmt := assign.(*ast.AssignStmt)
		guardIdent, _ = assignStmt.Lhs[0].(*ast.Ident)
		targetIdent = v.convExpr(assignStmt.Lhs[0], nil)
		typeVar = v.convExpr(assignStmt.Rhs[0], nil)

		// The DEFAULT arm re-binds the guard to the ORIGINAL interface value: the switch
		// operand form (`x.type()`) is object, which cannot flow back out as the interface
		// (go/build/constraint pushNot's `default: return x`, CS0266).
		if typeAssert, ok := assignStmt.Rhs[0].(*ast.TypeAssertExpr); ok {
			guardExpr = v.convExpr(typeAssert.X, nil)

			// Go evaluates the type-switch tag exactly ONCE, but the multi-type and default
			// arms re-emit the tag expression to re-bind the case variable at the guard's
			// interface type — a tag containing a call or channel receive would then evaluate
			// once per matched arm entry (`switch p := recover().(type)` re-probing recover).
			// Hoist such a tag into a one-time temporary and dispatch/re-bind from it; pure
			// tags keep the direct form (byte-identical output, no temp).
			if !spreadGuard && tagHasSideEffects(typeAssert.X) && v.typeSwitchHasRebindArm(caseClauses, targetIdent) {
				hoistVar := getGlobalTempVarName("switch")

				v.outputBuilder.WriteString(v.newline)
				v.writeOutput("var %s = %s;", hoistVar, guardExpr)

				typeVar = fmt.Sprintf("%s.type()", hoistVar)
				guardExpr = hoistVar
			}
		}

		operandExpr = typeVar
	}

	v.outputBuilder.WriteString(v.newline)

	v.writeOutput("switch (")
	v.outputBuilder.WriteString(operandExpr)
	v.outputBuilder.WriteString(") {")
	v.outputBuilder.WriteString(v.newline)

	identContext := DefaultIdentContext()
	identContext.isType = true

	// Go type distinctions can VANISH in the C# type map: two Go types that are distinct case
	// labels may resolve to ONE C# type, which makes the later case unreachable (CS8120). A
	// duplicate-mapped case is therefore merged — skipped, with a marker comment — but ONLY when
	// its Go body is byte-identical to the first occurrence's, since the earlier label then routes
	// it exactly. DIFFERING bodies keep both labels, preferring the compile error over silently
	// routing one Go case into another's body. Keyed by the RESOLVED C# type; values are the
	// printed Go bodies.
	//
	// This covers the Go type ALIAS pairs that genuinely share one C# type. `uint`/`uintptr` is
	// the pair that motivated it — runtime error.go's printpanicval, where both resolved to
	// System.UIntPtr — but is not one of them today: uintptr is a distinct golib struct
	// (golib/uintptr.cs), so it does not collide with uint and both labels emit.
	emittedCaseTypes := map[string]string{}

	resolveCaseType := func(caseExpr string) string {
		typeToken := caseLabelType(caseExpr)

		switch typeToken {
		case "rune":
			return "int32"
		case "byte":
			return "uint8"
		}

		return typeToken
	}

	// Func-typed labels take the guard form, except those sharing one C# delegate type over
	// differing bodies (see collidingFuncCaseTypes). Found here, before any label is emitted:
	// the FIRST label of such a pair must keep its type pattern too.
	collidingFuncCases := v.collidingFuncCaseTypes(caseClauses)

	for i, caseClause := range caseClauses {
		if i > 0 {
			v.outputBuilder.WriteString(v.newline)
		}

		v.writeAboveLabelComments(caseClause.Colon)

		if caseClause.List == nil {
			// Emit `default: {` WITHOUT a trailing newline (mirroring the `case …: {` path below):
			// each visited body statement supplies its own LEADING newline, so a trailing newline here
			// would double up into a spurious blank line after the `{`.
			v.writeOutput("default: {")
			v.indentLevel++

			if len(targetIdent) > 0 {
				v.outputBuilder.WriteString(v.newline)

				v.writeRebindBinding(caseClause, guardIdent, targetIdent, typeVar, guardExpr)
			}

			// Reset, as the case arms below do: an EMPTY default (no statements, or only a comment)
			// runs no visitStmt, so lastStatementWasReturn would stay STALE from an earlier case's
			// `return` and drop the `break;` below; the default then falls out of the switch
			// (CS8070, two of spf13/viper's type switches on a map value).
			v.lastStatementWasReturn = false

			v.visitTypeSwitchClauseBody(caseClause)

			v.outputBuilder.WriteString(v.newline)

			if !v.lastStatementWasReturn || v.lastReturnIndentLevel != v.indentLevel {
				v.writeOutputLn("break;")
			}

			v.indentLevel--
			v.writeOutput("}")
		} else {
			// caseMergeKeys and caseMergeTexts run parallel to caseExprs: the C# type the
			// duplicate-mapped-case merge keys that label on (empty for a label that is never a
			// duplicate) and the label's type pattern text, which the merge marker spells.
			var caseExprs, caseMergeKeys, caseMergeTexts []string

			// A MULTI-TYPE case clause (`case *Alias, *Named:`) binds its case variable at the
			// TAG's static (interface) type — Go binds the listed concrete type only when the
			// clause lists exactly ONE type. Emit stacked labels binding only a DISCARD over a
			// single shared body and re-bind the variable to the guard expression (like the
			// default arm), so every body use compiles at the interface type (`isGeneric(t)`
			// with `t` a Type, not a ж<Alias> — go/types nonGeneric, CS1503/CS0266/CS1929 ×18).
			// The `_` designation is load-bearing, not stylistic: it forces the label into
			// PATTERN context. A bare `case int8:` label resolves the identifier as an
			// EXPRESSION first, where `using static go.builtin` finds the same-named conversion
			// FUNCTION (`int8(…)`) — a method group, not a constant or type — failing CS8917
			// (encoding/binary's Size/intDataSize stacks). A single-type clause keeps the
			// concrete declaration-pattern binding.
			multiTypeCase := len(caseClause.List) > 1
			bindIdent := targetIdent

			if multiTypeCase {
				bindIdent = "_"
			}

			// A single-type binding whose PER-CASE object escapes to the heap (its address is
			// taken into a position that cannot ref-lower — `d.translate(&t1.Name, …)` handed to
			// a ж<Name> method parameter, the encoding/xml Token() lost write) cannot be declared
			// by the C# pattern variable directly: a pattern variable is not a ref local, so the
			// body's `&t1.…` emission would reference a box that was never declared. Bind the
			// pattern to a uniquely-numbered temp and open the clause body with the entry-time
			// box pattern proven by visitFuncDecl's escaping-parameter preamble and
			// selectCommBinding: `ref var t1 = ref heap(t1ᴛN, out var Ꮡt1);`. The gate is
			// identHasHeapBox — the exact predicate the body's `&name` emission uses — so the
			// box is declared iff it is referenced. The alias/box names mirror selectCommBinding:
			// the value alias takes the SANITIZED analyzed name, the box the raw analyzed name
			// behind the Ꮡ prefix. Multi-type and default arms re-bind at the guard's INTERFACE
			// type, which the escape-analysis narrowing never marks, so only this arm changes.
			boxBindingDecl := ""

			// A lone `case nil:` binds nothing (`case null:`); its binding, when read, is the re-bind arm's
			// (writeRebindBinding), which declares the box itself.
			if !multiTypeCase && !isNilCaseLabel(caseClause) && guardIdent != nil && len(bindIdent) > 0 && bindIdent != "_" {
				if implicitVar, ok := v.info.Implicits[caseClause].(*types.Var); ok && v.identHasHeapBox(implicitVar, implicitVar.Type()) {
					rawName := v.getIdentName(guardIdent)
					tempName := v.getBindingTempVarName(rawName)
					bindIdent = tempName
					boxBindingDecl = fmt.Sprintf("ref var %s = ref %s(%s, out var %s%s);", getSanitizedIdentifier(rawName), v.heapIntrinsicName(), v.typeSwitchBindingCopy(caseClause, tempName), AddressPrefix, rawName)
				}
			}

			// A single-type binding is Go's COPY of the dynamic value. The C# pattern variable is a struct copy of the
			// boxed value, which shares an array the value holds, so a write through the binding reached the
			// interface (`case [2]int: v[0] = 9` changed x). The clause re-binds it to the clone first.
			valueCopyDecl := ""

			if boxBindingDecl == "" && !multiTypeCase && guardIdent != nil && len(bindIdent) > 0 && bindIdent != "_" {
				if copied := v.typeSwitchBindingCopy(caseClause, bindIdent); copied != bindIdent {
					valueCopyDecl = fmt.Sprintf("%s = %s;", bindIdent, copied)
				}
			}

			for i, expr := range caseClause.List {
				// Go accepts parentheses around a case type, `case (*ast.Node):` (typescript-go's internal/printer).
				// They are syntax only, and every reading below takes the bare type: rendered with them, the label
				// is `case (ж<Node>) v:`, which C# reads as a cast of v (CS0103), `(nil)` misses the nil arm, and
				// `(int)` misses the identifier path that spells it nint. convTypeAssertExpr unparens the asserted
				// type the same way.
				expr = ast.Unparen(expr)

				// A `case nil` in a type switch matches a nil interface — emit the C# `case null:`
				// pattern (which binds nothing), not `case default x:` (convExpr(nil) → "default",
				// which is not a valid pattern). The bound variable is the nil value and is rarely
				// used in such a case.
				if ident, ok := expr.(*ast.Ident); ok && ident.Name == "nil" {
					caseExprs = append(caseExprs, "null")
					caseMergeKeys = append(caseMergeKeys, "")
					caseMergeTexts = append(caseMergeTexts, "")
					continue
				}

				v.liftComposedAnonTypes(expr)
				caseExpr := v.convExpr(expr, []ExprContext{identContext})

				// An INTERFACE-typed case label (named or anonymous) dispatches by Go METHOD-SET
				// semantics, not C# nominal implementation: the operand (`x.type()`) surfaces the
				// Go dynamic value — for a pointer-sourced implementation that is the raw receiver
				// box ж<T>, which no plain C# type pattern `case Iface t:` can match even though
				// *T implements the interface in Go. The `when` guard routes through golib's
				// type-assert machinery (`_<Iface>`), which matches nominal implementers directly
				// and re-wraps a raw box in its registered pointer adapter (see AdapterRegistry).
				//
				// A FUNC-typed case label takes the same guard form. A typed nil func in an interface is not
				// a null: it is its func type's carrier (golib's NilFuncValue), which no C# type pattern
				// matches, so `case Func<nint, nint> f:` sent it to the default arm where Go takes the case
				// and binds the nil func. The type-assert machinery answers a live value by the same `is`
				// test the pattern made, and the carrier by its func type. The exception is a pair of func
				// labels on ONE C# delegate type whose bodies differ (collidingFuncCases): those stay type
				// patterns, so the build still stops at CS8120.
				//
				// An ANONYMOUS STRUCT label takes it as well: a value made in another function has that function's
				// C# struct for the one Go type, which `_<T>` admits and a type pattern does not. A label that holds
				// an unnamed type, `case *struct{ N int }:`, takes it so that a value of another package's C# type for
				// the same Go type stops with golib's message (PanicOnOtherLift) and does not fall to the next arm.
				patternExpr := fmt.Sprintf("%s %s", caseExpr, bindIdent)
				funcKey, isFuncCase := v.funcCaseLabelKey(expr)
				mergeKey := ""

				if isFuncCase {
					mergeKey = funcKey
				}

				// The label type's array lengths. A plain one-dimension array keeps its type pattern, below; any
				// other label that states lengths (`case [][3]int:`, `case *[2]int:`, a type parameter with a
				// companion) asserts with them, as an assertion to it does: `slice<array<nint>>` is one C# type for
				// every length, so [][2]int took the arm of [][3]int, and both in one switch were CS8120.
				labelArgs := ""

				holdsUnnamed := !isFuncCase && holdsWritableUnnamedType(v.info.TypeOf(expr))

				if isFuncCase {
					labelArgs = assertedSigArg(v.info.TypeOf(expr))
				} else if (holdsUnnamed || !isPlainArrayLabel(v.info.TypeOf(expr))) && chanAssertArgs(v.info.TypeOf(expr)) == "" {
					if labelArgs = v.assertedDimsArgs(v.info.TypeOf(expr)); labelArgs != "" {
						mergeKey = resolveCaseType(caseExpr+" ") + "[" + labelArgs + "]"
					}
				}

				// A label that names a defined interface type inside, `case []Any:` over `type Any interface{}`: its C# type
				// is that of `case []any:`, and a value that reflect built says which of the two it is. The guard states
				// it, as the assertion does (assertedGoType); a type pattern passes such a value by, which is right for
				// `case []any:`. In generic code it is known where the function has the type parameter's name, and golib refuses
				// such a value otherwise.
				statement, undecided := v.assertedGoType(v.info.TypeOf(expr), v.info.TypeOf(guardOperand))

				if labelArgs == "" && !undecided && !v.needsStatedType(v.info.TypeOf(expr)) {
					statement = "" // `case [2]any:` is a type pattern
				}

				namesCarrier := !isFuncCase && (statement != "" || undecided)
				chanArgs := chanAssertArgs(v.info.TypeOf(expr))

				if statement != "" {
					statement = "." + statement
				}

				if namesCarrier && labelArgs == "" && chanArgs == "" {
					if labelArgs = v.assertedDimsArgs(v.info.TypeOf(expr)); labelArgs != "" {
						mergeKey = resolveCaseType(caseExpr+" ") + "[" + labelArgs + "]"
					} else {
						mergeKey = resolveCaseType(caseExpr + " ")
					}
				}

				if undecided && labelArgs == "" && chanArgs == "" {
					labelArgs = "[]"

					if isFuncCase {
						labelArgs = `""`
					}
				}

				assertsLengths := labelArgs != "" && !isFuncCase

				// The direction of a channel label that asserts, tested on what it binds.
				assertedChanGuard := func(binding string) string {
					if guard := chanCaseGuard(binding, v.info.TypeOf(expr)); holdsUnnamed && guard != "" {
						return " && " + guard
					}

					return ""
				}

				if labelArgs != "" {
					labelArgs = ", " + labelArgs
				}

				if v.isInterfaceCaseLabel(expr) || v.isTypeParamCaseLabel(expr) || assertsLengths || (namesCarrier && chanArgs == "") || v.isAnonymousStructCaseLabel(expr) || holdsUnnamed || (isFuncCase && !collidingFuncCases[funcKey]) {
					// A func label asserts through golib's `_ᶠ`, whose delegate type argument carries no trim
					// annotation (see funcAssertExpr).
					assertName := "_"

					if isFuncCase {
						assertName += FuncValueMarker
					}

					if len(bindIdent) > 0 && bindIdent != "_" {
						// case {} Δx when Δx._<caseType>(out var x):
						tempTarget := ShadowVarMarker + removeLeadingSanitizationMarker(bindIdent)
						caseExpr = fmt.Sprintf("{} %s when %s%s.%s<%s>(out var %s%s)%s", tempTarget, tempTarget, statement, assertName, caseExpr, bindIdent, labelArgs, assertedChanGuard(bindIdent))
					} else {
						// case {} t1 when t1._<caseType>(out _):
						tempTarget := fmt.Sprintf("%s%d", TempVarMarker, v.typeSwitchTempBase+i)
						binding := "_"

						if assertedChanGuard(tempTarget) != "" {
							binding = tempTarget + TempVarMarker
						}

						caseExpr = fmt.Sprintf("{} %s when %s%s.%s<%s>(out var %s%s)%s", tempTarget, tempTarget, statement, assertName, caseExpr, binding, labelArgs, assertedChanGuard(binding))
					}
				} else if chanArgs != "" {
					// An UNNAMED CHANNEL label: chan T, <-chan T and chan<- T are three Go types and one channel<T>, so
					// two of them in one switch were one pattern twice (CS8120) and any of them took every direction.
					// The direction the value carries is tested in a guard, as an array's length is below, and it
					// joins the merge key: `case channel<nint> ᴛ1 when ᴛ1.HasDirection(GoChanDir.Recv):`. The lengths
					// of an array element are tested with it.
					caseBinding := bindIdent

					if len(caseBinding) == 0 || caseBinding == "_" {
						caseBinding = fmt.Sprintf("%s%d", TempVarMarker, v.typeSwitchTempBase+i)
					}

					mergeKey = fmt.Sprintf("%s[%s]", resolveCaseType(caseExpr+" "), chanArgs)

					if namesCarrier {
						tempTarget := fmt.Sprintf("%s%s%d", ShadowVarMarker, TempVarMarker, v.typeSwitchTempBase+i)
						caseExpr = fmt.Sprintf("{} %s when %s%s._<%s>(out var %s) && %s", tempTarget, tempTarget, statement, caseExpr, caseBinding, chanCaseGuard(caseBinding, v.info.TypeOf(expr)))
					} else {
						caseExpr = fmt.Sprintf("%s %s when %s", caseExpr, caseBinding, chanCaseGuard(caseBinding, v.info.TypeOf(expr)))
					}
				} else if arrayType, isArray := types.Unalias(v.info.TypeOf(expr)).(*types.Array); isArray && !isFuncCase {
					// An ARRAY-typed label: Go's array length is part of its type, so [2]T and [3]T are
					// distinct labels, while C#'s array<T> carries no length and the two patterns are one
					// (CS8120, opentelemetry's attribute.AsSlice over [0]T..[3]T). The length is tested in
					// a guard, and it joins the merge key, so labels of differing lengths never merge.
					caseBinding := bindIdent

					if len(caseBinding) == 0 || caseBinding == "_" {
						caseBinding = fmt.Sprintf("%s%d", TempVarMarker, v.typeSwitchTempBase+i)
					}

					mergeKey = fmt.Sprintf("%s[%d]", resolveCaseType(caseExpr+" "), arrayType.Len())
					caseExpr = fmt.Sprintf("%s %s when %s.Length == %d", caseExpr, caseBinding, caseBinding, arrayType.Len())
				} else {
					caseBinding := bindIdent

					// `case any:` takes every value there is, and binds the guard's own value: the switch's operand is that value
					// with the Go type that is stated beside it (golib's type(object, StatedType)).
					if v.bindsGuardAsAny(caseClause, targetIdent) && guardExpr != "" {
						if caseBinding = "_"; boxBindingDecl == "" {
							valueCopyDecl = fmt.Sprintf("any %s = %s;", bindIdent, guardExpr)
						} else {
							boxBindingDecl = strings.Replace(boxBindingDecl, v.typeSwitchBindingCopy(caseClause, bindIdent), "((any)"+guardExpr+")", 1)
						}
					}

					caseExpr = fmt.Sprintf("%s %s", caseExpr, caseBinding)

					if !isFuncCase {
						mergeKey = resolveCaseType(caseExpr)
					}
				}

				// One label per Go type: `case int:` is `nint` alone. Go matches the dynamic type
				// exactly, so an int32 (or rune) must NOT take the int arm; a Go int reaches an
				// interface boxed as nint, untyped constants included (`(nint)1`).
				caseExprs = append(caseExprs, caseExpr)
				caseMergeKeys = append(caseMergeKeys, mergeKey)
				caseMergeTexts = append(caseMergeTexts, strings.TrimRight(patternExpr, " "))
			}

			// The clause's printed Go body - the identity key for the duplicate-mapped-case merge.
			bodyKey := v.printedCaseBody(caseClause)
			outputs := 0

			if multiTypeCase {
				// Stacked labels: apply the duplicate-mapped-case merge per label first (writing
				// its marker), then emit every surviving label over ONE shared body.
				var labels []string

				for ci, caseExpr := range caseExprs {
					// Duplicate-mapped concrete case: skip only on an identical Go body (see the
					// merge note above). A label that is never a duplicate (interface, `null`) carries no key.
					if resolved := caseMergeKeys[ci]; resolved != "" {
						if priorBody, seen := emittedCaseTypes[resolved]; seen && priorBody == bodyKey {
							if outputs > 0 {
								v.outputBuilder.WriteString(v.newline)
							}

							outputs++

							v.writeOutput("/* case %s: merged with an earlier case mapping to the same C# type (identical body) */", caseMergeTexts[ci])
							continue
						}

						if _, seen := emittedCaseTypes[resolved]; !seen {
							emittedCaseTypes[resolved] = bodyKey
						}
					}

					labels = append(labels, strings.TrimRight(caseExpr, " "))
				}

				if len(labels) > 0 {
					for li, label := range labels {
						if outputs > 0 {
							v.outputBuilder.WriteString(v.newline)
						}

						outputs++

						if li == len(labels)-1 {
							v.writeOutput("case %s: {", label)
						} else {
							v.writeOutput("case %s:", label)
						}
					}

					v.indentLevel++

					// Re-bind the case variable at the guard's static (interface) type — the
					// same re-bind the default arm uses. Bound at body entry, before any body
					// statement can mutate the guard, so the value matches the dispatched one.
					if len(targetIdent) > 0 && targetIdent != "_" {
						v.outputBuilder.WriteString(v.newline)

						v.writeRebindBinding(caseClause, guardIdent, targetIdent, typeVar, guardExpr)
					}

					// Reset (see the single-type arm below): an EMPTY Go case body must not
					// inherit a STALE lastStatementWasReturn from the prior case (CS0163).
					v.lastStatementWasReturn = false

					v.visitTypeSwitchClauseBody(caseClause)

					v.outputBuilder.WriteString(v.newline)

					if !v.lastStatementWasReturn || v.lastReturnIndentLevel != v.indentLevel {
						v.writeOutputLn("break;")
					}

					v.indentLevel--
					v.writeOutput("}")
				}
			} else {
				for ci, caseExpr := range caseExprs {
					// Duplicate-mapped concrete case: skip only on an identical Go body (see the
					// merge note above). A label that is never a duplicate (interface, `null`) carries no key.
					if resolved := caseMergeKeys[ci]; resolved != "" {
						if priorBody, seen := emittedCaseTypes[resolved]; seen && priorBody == bodyKey {
							if outputs > 0 {
								v.outputBuilder.WriteString(v.newline)
							}

							outputs++

							v.writeOutput("/* case %s: merged with an earlier case mapping to the same C# type (identical body) */", caseMergeTexts[ci])
							continue
						}

						if _, seen := emittedCaseTypes[resolved]; !seen {
							emittedCaseTypes[resolved] = bodyKey
						}
					}

					if outputs > 0 {
						v.outputBuilder.WriteString(v.newline)
					}

					outputs++

					v.writeOutput("case ")
					// Trim the trailing space left when a concrete-type case carries no binding variable
					// (`fmt.Sprintf("%s %s", typeName, "")` → `"uint32 "`), so the label reads `case uint32:`
					// not `case uint32 :`. Trimmed only at emission — the stored caseExpr keeps the space the
					// nint/nuint synthetic-case prefix detection above relies on.
					v.outputBuilder.WriteString(strings.TrimRight(caseExpr, " "))
					v.outputBuilder.WriteString(": {")
					v.indentLevel++

					// `case null:` binds nothing, so a nil arm whose body reads the case variable re-binds it at the
					// guard's static (interface) type, as the default and multi-type arms do: Go's v there is that
					// interface's nil (`switch v := x.(type) { case nil: use(v) }` was CS0103). An arm that never
					// reads v writes nothing, so it emits as before.
					if caseExpr == "null" && v.nilArmReadsBinding(caseClause) {
						v.outputBuilder.WriteString(v.newline)

						v.writeRebindBinding(caseClause, guardIdent, targetIdent, typeVar, guardExpr)
					}

					// The escaping binding's identity box (see boxBindingDecl above): the pattern
					// bound a temp; alias it into the heap box the body's `&name` sites reference.
					if boxBindingDecl != "" {
						v.outputBuilder.WriteString(v.newline)
						v.writeOutput("%s", boxBindingDecl)
					}

					if valueCopyDecl != "" {
						v.outputBuilder.WriteString(v.newline)
						v.writeOutput("%s", valueCopyDecl)
					}

					// Reset per case: an EMPTY Go case body (`case *ActionNode:` with no statements,
					// text/template/parse's IsEmptyTree) runs no visitStmt, so lastStatementWasReturn
					// would stay STALE from the prior case's `return` and wrongly suppress the `break;`
					// below — the empty C# case then falls through (CS0163).
					v.lastStatementWasReturn = false

					v.visitTypeSwitchClauseBody(caseClause)

					v.outputBuilder.WriteString(v.newline)

					if !v.lastStatementWasReturn || v.lastReturnIndentLevel != v.indentLevel {
						v.writeOutputLn("break;")
					}

					v.indentLevel--
					v.writeOutput("}")
				}
			}
		}
	}

	v.outputBuilder.WriteRune('}')

	if len(targetIdent) == 0 {
		v.outputBuilder.WriteString(v.newline)
	}

	// Close any locally scoped declared variable sub-block
	if initBraced {
		v.indentLevel--
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("}")
	}
}

// isInterfaceCaseLabel reports whether a type-switch case label denotes an interface type —
// anonymous (dynamic), named, or an alias of an unnamed one with methods — the labels that must dispatch
// by Go method-set semantics through the `when` guard form rather than a plain C# type pattern. An alias
// of the empty interface, `any` among them, keeps the pattern: every value that is not nil matches it.
func (v *Visitor) isInterfaceCaseLabel(expr ast.Expr) bool {
	if v.isDynamicInterface(expr) {
		return true
	}

	labelType := v.getType(expr, false)

	if labelType == nil {
		return false
	}

	labelType = types.Unalias(labelType)

	// A type-parameter label matches its concrete type ARGUMENT, not a method set — its
	// underlying constraint interface must not route it to dynamic interface dispatch.
	if _, isTypeParam := labelType.(*types.TypeParam); isTypeParam {
		return false
	}

	if aliased, isUnnamed := labelType.(*types.Interface); isUnnamed {
		return !aliased.Empty()
	}

	if _, isNamed := labelType.(*types.Named); !isNamed {
		return false
	}

	_, isIface := labelType.Underlying().(*types.Interface)

	return isIface
}

// isTypeParamCaseLabel reports whether a type-switch case label is a type parameter. Its type
// ARGUMENT decides the match, and that argument may be an interface (`Is[error]`), where Go matches by
// method set and a C# type pattern `case T:` matches only a nominal implementer: a Go struct with an
// Error method is not a C# `error`, so the case answered false. The label takes the guard form, whose
// `_<T>` is the comma-ok assertion `x.(T)` already emits, right for a concrete argument and an interface
// one alike. isInterfaceCaseLabel still answers false here: the label is not a named interface, and its
// constraint must not route it to dynamic interface dispatch.
func (v *Visitor) isTypeParamCaseLabel(expr ast.Expr) bool {
	labelType := v.getType(expr, false)

	if labelType == nil {
		return false
	}

	_, isTypeParam := types.Unalias(labelType).(*types.TypeParam)

	return isTypeParam
}

// isAnonymousStructCaseLabel reports whether a type-switch case label is an unnamed struct type with fields. The empty
// struct is golib's one EmptyStruct in every function, so its label stays a type pattern.
func (v *Visitor) isAnonymousStructCaseLabel(expr ast.Expr) bool {
	labelType := v.getType(expr, false)

	if labelType == nil {
		return false
	}

	structType, isStruct := types.Unalias(labelType).(*types.Struct)

	return isStruct && structType.NumFields() > 0
}

// holdsWritableUnnamedType reports whether t is a type over an unnamed struct or interface that another package can write
// too (unnamedTypeKey): a pointer to one, a slice, map, channel or array of them, a generic type over one.
func holdsWritableUnnamedType(t types.Type) bool {
	if t == nil {
		return false
	}

	t = types.Unalias(t)
	holds := false

	visitTypesIn(t, func(held types.Type) {
		switch heldType := held.(type) {
		case *types.Struct:
			holds = holds || held != t && heldType.NumFields() > 0 && hasUnnamedTypeKey(held)
		case *types.Interface:
			holds = holds || held != t && !heldType.Empty() && hasUnnamedTypeKey(held)
		}
	})

	return holds
}

// funcCaseLabelKey reports whether a type-switch case label denotes a FUNC type - unnamed, or named
// with or without methods - and names the C# delegate type such a label resolves to. A func label
// takes the interface labels' guard form: a typed nil func held in an interface is its func type's
// carrier, not a null and not a delegate, so no plain C# type pattern matches it. Array lengths in the
// signature join the key: `func([2]int)` and `func([3]int)` are one delegate type and two labels.
func (v *Visitor) funcCaseLabelKey(expr ast.Expr) (string, bool) {
	labelType := v.getType(expr, false)

	if labelType == nil {
		return "", false
	}

	labelType = types.Unalias(labelType)

	if _, isFunc := labelType.Underlying().(*types.Signature); !isFunc {
		return "", false
	}

	return v.getCSharpTypeName(labelType) + paramSigDims(labelType), true
}

// visitTypeSwitchClauseBody visits a type-switch clause's body with typeSwitchTempBase advanced past the clause's
// labels. A binding-less interface, type-parameter, func or array label declares its pattern temp `ᴛ<base+i>`, and a
// C# pattern variable is in scope for its whole switch section, so a type switch nested in the body must number its
// temps past every label of the clauses enclosing it: restarting at ᴛ0 re-declared the outer temp (CS0136,
// google.golang.org/protobuf's internal/filedesc desc_list.go). Counting every label, temp or not, keeps the rule
// local; an un-nested switch has base 0 and emits ᴛ0.. as before. The base is not reset at a closure: a lambda body
// is still inside the section.
func (v *Visitor) visitTypeSwitchClauseBody(caseClause *ast.CaseClause) {
	savedBase := v.typeSwitchTempBase
	v.typeSwitchTempBase += len(caseClause.List)

	defer func() { v.typeSwitchTempBase = savedBase }()

	v.visitStatementList(caseClause.Body, caseClause.Colon)
}

// collidingFuncCaseTypes returns the C# delegate types that two or more func-typed case labels of one
// type switch resolve to with DIFFERING Go bodies, compared as the duplicate-mapped-case merge compares
// them: each later label against the FIRST label of its type. Those labels keep the plain type pattern,
// so C# rejects the later one (CS8120); as guard labels both would compile, and the later Go case would
// run the earlier body.
func (v *Visitor) collidingFuncCaseTypes(caseClauses []*ast.CaseClause) map[string]bool {
	firstBodies := map[string]string{}
	colliding := map[string]bool{}

	for _, caseClause := range caseClauses {
		bodyKey := ""
		printed := false

		for _, expr := range caseClause.List {
			funcKey, isFuncCase := v.funcCaseLabelKey(ast.Unparen(expr))

			if !isFuncCase {
				continue
			}

			if !printed {
				bodyKey = v.printedCaseBody(caseClause)
				printed = true
			}

			if firstBody, seen := firstBodies[funcKey]; !seen {
				firstBodies[funcKey] = bodyKey
			} else if firstBody != bodyKey {
				colliding[funcKey] = true
			}
		}
	}

	return colliding
}

// printedCaseBody returns a case clause's printed Go body - the identity key for the
// duplicate-mapped-case merge.
func (v *Visitor) printedCaseBody(caseClause *ast.CaseClause) string {
	printedBody := &strings.Builder{}

	for _, stmt := range caseClause.Body {
		printedBody.WriteString(v.getPrintedNode(stmt))
	}

	return printedBody.String()
}

// tagHasSideEffects reports whether a type-switch tag expression contains a call or a channel
// receive — the forms whose re-evaluation is observable, requiring the tag be hoisted into a
// one-time temporary before the switch. Conversions (also *ast.CallExpr) hoist conservatively:
// the temp is still correct, just not strictly required.
func tagHasSideEffects(expr ast.Expr) bool {
	hasSideEffects := false

	ast.Inspect(expr, func(node ast.Node) bool {
		switch unaryExpr := node.(type) {
		case *ast.CallExpr:
			hasSideEffects = true
		case *ast.UnaryExpr:
			if unaryExpr.Op == token.ARROW {
				hasSideEffects = true
			}
		}

		return !hasSideEffects
	})

	return hasSideEffects
}

// typeSwitchHasRebindArm reports whether any arm re-emits the guard expression to re-bind the
// case variable: the default arm (any bound ident, including the blank one), a multi-type
// clause (non-blank ident) or a lone `case nil:` whose body reads it (nilArmReadsBinding) — the
// arms whose re-bind makes an impure tag evaluate twice.
func (v *Visitor) typeSwitchHasRebindArm(caseClauses []*ast.CaseClause, targetIdent string) bool {
	if len(targetIdent) == 0 {
		return false
	}

	for _, caseClause := range caseClauses {
		if caseClause.List == nil {
			return true
		}

		if len(caseClause.List) > 1 && targetIdent != "_" {
			return true
		}

		if v.nilArmReadsBinding(caseClause) || v.bindsGuardAsAny(caseClause, targetIdent) {
			return true
		}
	}

	return false
}

// bindsGuardAsAny reports whether a clause is a lone `case any:` that binds its variable.
func (v *Visitor) bindsGuardAsAny(caseClause *ast.CaseClause, targetIdent string) bool {
	return len(caseClause.List) == 1 && targetIdent != "" && targetIdent != "_" && !isNilCaseLabel(caseClause) && isEmptyInterfaceTarget(v.getType(ast.Unparen(caseClause.List[0]), false))
}

// nilArmReadsBinding reports whether a type-switch clause is a lone `case nil:` whose body refers to
// the clause's implicit case variable (go/types records one object per clause in Info.Implicits).
func (v *Visitor) nilArmReadsBinding(caseClause *ast.CaseClause) bool {
	if len(caseClause.List) != 1 {
		return false
	}

	if ident, ok := ast.Unparen(caseClause.List[0]).(*ast.Ident); !ok || ident.Name != "nil" {
		return false
	}

	implicit, ok := v.info.Implicits[caseClause]

	if !ok || implicit == nil {
		return false
	}

	reads := false

	for _, stmt := range caseClause.Body {
		ast.Inspect(stmt, func(node ast.Node) bool {
			if ident, ok := node.(*ast.Ident); ok && v.info.Uses[ident] == implicit {
				reads = true
			}

			return !reads
		})
	}

	return reads
}

// caseLabelType returns the C# type of an emitted case label, `<type>` or `<type> <binding>`. The
// label is cut at its first space OUTSIDE brackets: a generic type spells a space between its type
// arguments, and a cut at the first space keyed `Func<nint, nint> f` and `Func<nint, @string> f` both
// as `Func<nint,`, so two DIFFERENT delegates with identical bodies were merged as duplicates.
func caseLabelType(caseExpr string) string {
	depth := 0

	for i, r := range caseExpr {
		if opensChannelArrow(caseExpr, i) {
			continue
		}

		switch r {
		case '<', '(', '[':
			depth++
		case '>', ')', ']':
			depth--
		case ' ':
			if depth == 0 {
				return caseExpr[:i]
			}
		}
	}

	return caseExpr
}

// writeRebindBinding writes the binding a RE-BIND arm declares (default, multi-type, and a nil arm that reads it):
// the case variable bound to the guard at the guard's static (interface) type, `var v = x;`. When the binding's
// address is needed (identHasHeapBox: `&v`, a pointer-method value), it is declared as its heap box instead,
// `ref var v = ref heap(x, out var Ꮡv);`, the box the body's `&v` sites reference; `var p = Ꮡ(v)` boxed a COPY
// and the write was lost (P3's re-bind FOUND).
func (v *Visitor) writeRebindBinding(caseClause *ast.CaseClause, guardIdent *ast.Ident, targetIdent, typeVar, guardExpr string) {
	boundExpr := typeVar

	if guardExpr != "" {
		boundExpr = guardExpr
	}

	if implicitVar, ok := v.info.Implicits[caseClause].(*types.Var); ok && guardIdent != nil && v.identHasHeapBox(implicitVar, implicitVar.Type()) {
		rawName := v.getIdentName(guardIdent)
		v.writeOutput("ref var %s = ref %s(%s, out var %s%s);", getSanitizedIdentifier(rawName), v.heapIntrinsicName(), boundExpr, AddressPrefix, rawName)
		return
	}

	if v.options.preferVarDecl || guardExpr != "" {
		v.writeOutput("var")
	} else {
		v.writeOutput("object")
	}

	v.outputBuilder.WriteString(fmt.Sprintf(" %s = %s;", targetIdent, boundExpr))
}

// isNilCaseLabel reports whether a single-label clause is `case nil:` (parenthesized or not).
func isNilCaseLabel(caseClause *ast.CaseClause) bool {
	if len(caseClause.List) != 1 {
		return false
	}

	ident, ok := ast.Unparen(caseClause.List[0]).(*ast.Ident)

	return ok && ident.Name == "nil"
}
