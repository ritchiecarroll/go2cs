// visitForStmt.go - Gbtc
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

const ForVarInitMarker = ">>MARKER:FOR_VAR_INIT<<"

// LoopContinueLabelMarker (formatted with the loop's minted label name, so nested loops never
// collide) holds the end-of-body slot where a loop declares its wrapped-continue target label —
// see prepareLoopContinueTarget / finalizeLoopContinueTarget.
const LoopContinueLabelMarker = ">>MARKER:LOOP_CONTINUE_LABEL_%s<<"

// prepareLoopContinueTarget opens a loop's wrapped-continue bookkeeping: a `do { … } while
// (false)` switch-break wrapper in the body (visitSwitchStmtCore) is itself a C# iteration
// statement, so a Go `continue` inside one cannot be emitted bare — it targets a label at the
// very END of the loop body instead, where control reaches the post clause and condition exactly
// as `continue` would (flowing through the per-iteration copy-backs, which follow the label).
// Whether any case needs it is only known after the body has been emitted, so the label's slot in
// the body's innerSuffix is a marker: the caller appends it AFTER any `continue_<label>:` target
// and BEFORE the copy-backs, pushes the entry around the body visitation, and hands both to
// finalizeLoopContinueTarget, which resolves the marker to the labeled empty statement — or to
// nothing, keeping every label-free loop byte-identical. The label name is minted eagerly (the
// `continue` temp-name counter feeds no other emission, so an unused mint disturbs nothing).
func (v *Visitor) prepareLoopContinueTarget() (*continueTargetEntry, string) {
	entry := &continueTargetEntry{labelName: v.getTempVarName("continue")}
	return entry, fmt.Sprintf(LoopContinueLabelMarker, entry.labelName)
}

// finalizeLoopContinueTarget resolves a loop's end-of-body label marker after the body has been
// emitted: to `<labelName>:;` (column 0, the same rendering as `continue_<label>:;`) when some
// wrapped continue targeted the loop, to nothing otherwise. See prepareLoopContinueTarget.
func (v *Visitor) finalizeLoopContinueTarget(entry *continueTargetEntry, marker string) {
	if entry.labelUsed {
		v.replaceMarker(marker, fmt.Sprintf("%s%s:;", v.newline, entry.labelName))
	} else {
		v.replaceMarker(marker, "")
	}
}

// loopBodyLines re-indents a clause's spilled pre-statements (each carrying its own leading newline and
// the clause's indentation) to the loop body's level, one statement per line.
func (v *Visitor) loopBodyLines(hoisted string) string {
	var lines strings.Builder
	bodyIndent := v.indent(v.indentLevel + 1)

	for _, line := range splitLines(hoisted) {
		if line = strings.TrimSpace(line); len(line) > 0 {
			lines.WriteString(v.newline + bodyIndent + line)
		}
	}

	return lines.String()
}

// loopCondPrefix opens a loop body with a spilling condition: its pre-statements, the test, then what it keeps alive.
func (v *Visitor) loopCondPrefix(hoisted string, cond string) string {
	return fmt.Sprintf("%s%s%sif (!(%s)) break;%s", v.loopBodyLines(hoisted), v.newline, v.indent(v.indentLevel+1), cond, v.takeLoopKeepAlives())
}

// takeLoopKeepAlives renders the queued keep-alives as lines of the loop's body and empties the queue: a clause that
// left the header keeps its boxes alive where it now stands.
func (v *Visitor) takeLoopKeepAlives() string {
	var lines strings.Builder

	for _, name := range dedupeKeepAliveNames(v.pendingSyscallKeepAlive) {
		lines.WriteString(v.newline + v.indent(v.indentLevel+1) + keepAliveStatement(name))
	}

	v.pendingSyscallKeepAlive = nil
	return lines.String()
}

// rejectForInitStatement panics when a `for` INIT clause queues a statement that must run once, after the call: the
// clause has no statement after it that runs once. A KeepAlive may stand in the body, which only has to use the box.
func (v *Visitor) rejectForInitStatement(init ast.Stmt) {
	for _, name := range v.pendingSyscallKeepAlive {
		if strings.HasPrefix(name, overlappedDoorStatementPrefix) {
			panic(fmt.Sprintf("@rejectForInitStatement - for-clause statement %s queues %s, which has no statement to follow it", v.getPrintedNode(init), keepAliveStatement(name)))
		}
	}
}

func (v *Visitor) visitForStmt(forStmt *ast.ForStmt, target LabeledStmtContext) {
	if !v.sharedVarFors[forStmt] && v.forStmtSharesClauseVars(forStmt) {
		v.visitSharedVarForStmt(forStmt, target)
		return
	}

	// A func literal passed as a call argument in the condition (`for (…; underIs(t, func(u){…}); …)`)
	// emits its captured-variable snapshot declarations (`var tʗ1 = t;`) — statements, invalid inside
	// the condition expression. Convert the condition into a hoist buffer so those decls can be
	// written on their own lines before the loop (mirrors visitExprStmt). Save/restore guards nesting.
	savedHoist := v.hoistedDecls

	// A `for i := …; cond; post` clause variable captured by a func literal in the body (or
	// heap-boxed) takes Go 1.22+ per-iteration semantics: each iteration owns a fresh copy of the
	// variable, initialized from the previous iteration's final value. A C# for-clause variable is
	// ONE variable shared by every iteration, so a captured `() => i` would observe the post-mutated
	// final value (Go prints `0 1 2`, the shared form `3 3 3`) and a stored `&i` would alias one
	// shared box. The clause is therefore rewritten to drive a renamed CARRIER (`iᴛ1`), the real
	// variable is re-declared fresh from it at the top of the body (`var i = iᴛ1;`, or a fresh heap
	// box), and — when the body can write the variable — its value is copied back to the carrier at
	// every transfer to the post clause (end of body, unlabeled `continue`, `continue_<label>:`).
	perIterVars, clausesInBody := v.forClausePerIterVars(forStmt)

	// A boxed clause variable that a func literal of the condition or the post captures (`for t := (T{}); ok(func() int
	// { return t.n }); t.n++`) must be declared where that literal stands, so both clauses move into the body, below the
	// declaration. Go gives each iteration its copy before the post runs and runs the post and the condition on it, so
	// the body opens with the copy, then the post on every pass but the first, then the test. The header sets the
	// flag that tells the passes apart, which every continue goes through.
	againFlag := ""

	if clausesInBody && forStmt.Post != nil {
		againFlag = v.getTempVarName("again")
	}

	// A clause statement that SPILLS an evaluating pre-statement -- a multi-value spread
	// (`keep(next())` becomes `var (ᴛ1, ᴛ2) = next();` then `keep(ᴛ1, ᴛ2)`) or a ref-lowered
	// temp, both of which advance spilledTupleTemps, or an operand-order hoist (operandOrder.go), which advances
	// operandHoistCount, or a method value's receiver copy, which advances receiverCopyCount -- cannot stay in a C#
	// for-clause, which has no
	// statement slot. The INIT runs once, first, so its spill goes before the loop. The COND runs
	// before EVERY pass, so a spilling condition leaves the header and opens the body as
	// `<spill> if (!(<cond>)) break;` (a spill hoisted before the loop would be evaluated once --
	// an infinite loop that compiles); `continue` then re-enters at the top and re-evaluates it.
	// The POST runs after every pass, so a spilling post leaves the header and closes the body,
	// after the end-of-body continue label and the per-iteration copy-backs, and every continue to
	// the loop is routed through that label (continueTargetEntry.forcesLabel). A loop whose clauses
	// spill nothing emits exactly as before. A post that keeps a call's pointer alive leaves the header for the
	// KeepAlive after it; what an init keeps alive is kept by the condition or by the body, which follow it.
	var condPrefix, postLowered string
	postSpilled := false

	if forStmt.Init == nil && forStmt.Post == nil {
		// Handle while-style for loops
		hoistBuf := &strings.Builder{}
		var cond string
		condSpilled := false

		if forStmt.Cond != nil {
			v.hoistedDecls = hoistBuf
			tempsBefore, hoistsBefore, copiesBefore := v.spilledTupleTemps(), v.operandHoistCount, v.receiverCopyCount
			aheadBefore := v.syscallKeepAliveAheadDecls
			cond = v.convIfCond(forStmt.Cond)
			v.hoistedDecls = savedHoist
			condSpilled = v.spilledTupleTemps() != tempsBefore || v.operandHoistCount != hoistsBefore || v.receiverCopyCount != copiesBefore
			v.assertLoopCondKeepAlive(condSpilled, aheadBefore)
		}

		if condSpilled {
			condPrefix = v.loopCondPrefix(hoistBuf.String(), cond)
			v.outputBuilder.WriteString(v.newline)
		} else if hoistBuf.Len() > 0 {
			// The buffer carries its own leading newline+indent per decl and a trailing newline (the
			// per-decl trailing indent is trimmed by convFuncLit); writeOutput supplies `while`'s indent.
			v.outputBuilder.WriteString(hoistBuf.String())
		} else {
			v.outputBuilder.WriteString(v.newline)
		}

		// Go's `for {` reads `for (;;)` (visual-parity train #27); a spilled condition is tested in the
		// body's prefix, so its loop header is the same unconditional one.
		if forStmt.Cond == nil || condSpilled {
			v.writeOutput("for (;;")
		} else {
			v.writeOutput("while (")
			v.outputBuilder.WriteString(cond)
		}
	} else {
		// Register the per-iteration clause vars BEFORE emitting the clause: every ident in the
		// init/cond/post refers to the CARRIER, and the carrier stays a plain value even for a
		// heap-boxed variable (its fresh box is declared per-iteration in the body, so
		// convertToHeapTypeDecl must yield nothing for the clause's own declaration).
		if len(perIterVars) > 0 {
			if v.forPerIterVars == nil {
				v.forPerIterVars = make(map[types.Object]bool)
			}

			if v.identNames == nil {
				v.identNames = make(map[*ast.Ident]string)
			}

			if v.forClauseIdents == nil {
				v.forClauseIdents = make(map[*ast.Ident]bool)
			}

			for _, perIterVar := range perIterVars {
				v.forPerIterVars[perIterVar.obj] = true
			}

			for _, clause := range []ast.Node{forStmt.Init, forStmt.Cond, forStmt.Post} {
				if clause == nil || clausesInBody && clause != forStmt.Init {
					continue
				}

				ast.Inspect(clause, func(n ast.Node) bool {
					ident, ok := n.(*ast.Ident)

					if !ok {
						return true
					}

					obj := v.info.ObjectOf(ident)

					for _, perIterVar := range perIterVars {
						if perIterVar.obj == obj {
							v.identNames[ident] = perIterVar.carrier
							v.forClauseIdents[ident] = true
							break
						}
					}

					return true
				})
			}
		}

		v.outputBuilder.WriteString(v.newline)

		// Handle traditional for loops
		v.outputBuilder.WriteString(ForVarInitMarker)
		v.writeOutput("for (")

		// Escape analysis should be performed on the for loop body for
		// any initializations that may be using shadowed variables
		heapTypeDeclTarget := &strings.Builder{}

		format := FormattingContext{
			useNewLine:         false,
			includeSemiColon:   false,
			useIndent:          false,
			heapTypeDeclTarget: heapTypeDeclTarget,
		}

		contexts := []StmtContext{format}
		initHoistBuf := &strings.Builder{}

		if forStmt.Init != nil {
			// Allowed statements in the init part of a for loop:
			//   - short variable declaration (can have heap allocations)
			//   - assignment
			//   - increment / decrement statement
			//   - send statement (source code):
			// Flag the init clause so a multi-variable mixed-type `:=` is emitted as a single
			// tuple-deconstruction declaration (a for-init clause cannot hold `;`-separated decls).
			initFormat := format
			initFormat.forInit = true
			v.hoistedDecls = initHoistBuf
			v.visitStmt(forStmt.Init, []StmtContext{initFormat})
			v.hoistedDecls = savedHoist
			v.rejectForInitStatement(forStmt.Init)
		}

		// Convert the condition AFTER the init (preserving capture-counter ordering). Any func-literal
		// capture-snapshot decls are collected here and hoisted before the `for`, at the same marker
		// position as the for-init heap allocations -- unless the condition SPILLS (see condPrefix).
		condHoistBuf := &strings.Builder{}
		var cond string
		condSpilled := false

		if forStmt.Cond != nil {
			v.hoistedDecls = condHoistBuf
			tempsBefore, hoistsBefore, copiesBefore := v.spilledTupleTemps(), v.operandHoistCount, v.receiverCopyCount
			aheadBefore := v.syscallKeepAliveAheadDecls
			cond = v.convIfCond(forStmt.Cond)
			v.hoistedDecls = savedHoist
			condSpilled = v.spilledTupleTemps() != tempsBefore || v.operandHoistCount != hoistsBefore || v.receiverCopyCount != copiesBefore
			v.assertLoopCondKeepAlive(condSpilled, aheadBefore)
			condSpilled = condSpilled || clausesInBody
		}

		// Replace the marker with the init clause's spill, the hoisted condition snapshot decls, and
		// any heap allocations for the for loop. The marker sits after a leading newline and before
		// the `<indent>for (`, so each group is emitted as `<indent>content` lines ending in a newline.
		var markerReplacement strings.Builder

		if initHoistBuf.Len() > 0 {
			markerReplacement.WriteString(strings.TrimRight(strings.TrimPrefix(initHoistBuf.String(), v.newline), " "))
		}

		if condSpilled {
			condPrefix = v.loopCondPrefix(condHoistBuf.String(), cond)
		} else if condHoistBuf.Len() > 0 {
			// Reformat the buffer's `\r\n<indent>decl;…\r\n<indent>` into `<indent>decl;…\r\n` lines:
			// drop the leading newline (the marker already follows one) and the trailing indent.
			markerReplacement.WriteString(strings.TrimRight(strings.TrimPrefix(condHoistBuf.String(), v.newline), " "))
		}

		if againFlag != "" {
			markerReplacement.WriteString(fmt.Sprintf("%sbool %s = false;%s", v.indent(v.indentLevel), againFlag, v.newline))
		}

		if heapTypeDeclTarget.Len() > 0 {
			markerReplacement.WriteString(v.indent(v.indentLevel))
			markerReplacement.WriteString(heapTypeDeclTarget.String())
			markerReplacement.WriteString(v.newline)
		}

		v.replaceMarker(ForVarInitMarker, markerReplacement.String())

		v.outputBuilder.WriteString("; ")

		// An absent (or spilled) condition is an empty clause, `for (init; ; post)`, as Go leaves it out.
		if forStmt.Cond != nil && !condSpilled {
			v.outputBuilder.WriteString(cond)
		}

		v.outputBuilder.WriteString("; ")

		if forStmt.Post != nil {
			// Allowed statements in the post part of a for loop:
			//   - assignment
			//   - increment / decrement statement
			//   - send statement (source code):
			postHoistBuf := &strings.Builder{}
			postStart := v.outputBuilder.Len()
			v.hoistedDecls = postHoistBuf
			savedInForPost, savedForPostReAlias := v.inForPost, v.forPostReAlias
			v.inForPost = true
			v.forPostReAlias = nil
			savedKeepAlive := v.pendingSyscallKeepAlive
			v.pendingSyscallKeepAlive = nil
			v.visitStmt(forStmt.Post, contexts)
			postReAlias := v.forPostReAlias
			v.inForPost, v.forPostReAlias = savedInForPost, savedForPostReAlias
			v.hoistedDecls = savedHoist

			// A post that spilled leaves the header: its rendering is cut back out of the output and
			// closes the body instead (see condPrefix above).
			if postHoistBuf.Len() > 0 || len(v.pendingSyscallKeepAlive) > 0 || clausesInBody {
				emitted := v.outputBuilder.String()
				postSpilled = true
				postLowered = v.loopBodyLines(postHoistBuf.String()) + v.newline + v.indent(v.indentLevel+1) + emitted[postStart:] + ";"

				// Out of the header the pair is two statements again, as at any other repoint.
				for _, reAlias := range postReAlias {
					postLowered += " " + reAlias + ";"
				}

				postLowered += v.takeLoopKeepAlives()

				v.outputBuilder.Reset()
				v.outputBuilder.WriteString(emitted[:postStart])

				if againFlag != "" {
					v.outputBuilder.WriteString(againFlag + " = true")
				}
			} else {
				// A deref-aliased pointer param/box repointed in the POST (`for ; scope != nil;
				// scope = scope.Outer`) re-aliases its value var in the same clause, after the
				// box-repoint: `Ꮡscope = scope.Outer, scope = ref Ꮡscope.DerefOrNull()`.
				for _, reAlias := range postReAlias {
					v.outputBuilder.WriteString(", " + reAlias)
				}
			}

			v.pendingSyscallKeepAlive = savedKeepAlive
		}
	}

	v.outputBuilder.WriteRune(')')

	blockContext := DefaultBlockStmtContext()
	blockContext.format.useNewLine = false

	bodyIndent := v.indent(v.indentLevel + 1)

	// Open the body with each per-iteration variable's fresh declaration — a plain copy of the
	// carrier, or a fresh heap box assigned from it — and collect the copy-back statements the
	// post-clause transfer points need (end of body, unlabeled `continue` via loopCopyBackStack,
	// and after the `continue_<label>:` target).
	var copyBacks []string

	for _, perIterVar := range perIterVars {
		name := getSanitizedIdentifier(perIterVar.name)

		// An array, or a struct holding one, is copied each way: Go gives every iteration its own variable, and the
		// emitted value shares its backing, so without the clone every pass and every closure would hold one storage.
		cloneSuffix := valueCloneSuffix(v.getIdentType(perIterVar.ident))
		carrier := perIterVar.carrier + cloneSuffix

		if perIterVar.boxDecl != "" {
			blockContext.innerPrefix += fmt.Sprintf("%s%s%s%s%s = %s;", v.newline, bodyIndent, perIterVar.boxDecl, v.newline+bodyIndent, name, carrier)
		} else if v.options.preferVarDecl {
			blockContext.innerPrefix += fmt.Sprintf("%s%svar %s = %s;", v.newline, bodyIndent, name, carrier)
		} else {
			blockContext.innerPrefix += fmt.Sprintf("%s%s%s %s = %s;", v.newline, bodyIndent, v.getCSharpTypeName(v.getIdentType(perIterVar.ident)), name, carrier)
		}

		if perIterVar.copyBack {
			copyBacks = append(copyBacks, fmt.Sprintf("%s = %s%s;", perIterVar.carrier, name, cloneSuffix))
		}
	}

	if len(target.label) > 0 {
		blockContext.innerSuffix = fmt.Sprintf("%s%s:;", v.newline, getContinueLabelName(target.label))
		blockContext.outerSuffix = fmt.Sprintf("%s%s:;", v.newline, getBreakLabelName(target.label))
	}

	// The wrapped-continue label slot (resolved to a label or dropped after the body emits — see
	// prepareLoopContinueTarget) sits with the `continue_<label>:` target, ahead of the copy-backs.
	continueTarget, continueLabelMarker := v.prepareLoopContinueTarget()
	blockContext.innerSuffix += continueLabelMarker

	// The copy-backs follow the continue label so a `goto continue_<label>` path flows through
	// them on its way to the post clause (an unlabeled `continue` is handled at its own site).
	for _, copyBack := range copyBacks {
		blockContext.innerSuffix += v.newline + bodyIndent + copyBack
	}

	// A lowered post closes the body after the label and the copy-backs -- the position a header
	// post occupies -- and every continue is routed there. A lowered condition opens the body, ahead
	// of the per-iteration declarations (it reads the carriers, like the header condition did).
	if postSpilled && !clausesInBody {
		blockContext.innerSuffix += postLowered
		continueTarget.forcesLabel = true
	}

	if clausesInBody {
		if postSpilled {
			blockContext.innerPrefix += fmt.Sprintf("%s%sif (%s) {%s%s%s}", v.newline, bodyIndent, againFlag,
				strings.ReplaceAll(postLowered, v.newline, v.newline+v.indent(1)), v.newline, bodyIndent)
		}

		blockContext.innerPrefix += condPrefix
	} else {
		blockContext.innerPrefix = condPrefix + blockContext.innerPrefix
	}

	v.loopCopyBackStack = append(v.loopCopyBackStack, copyBacks)
	v.continueTargetStack = append(v.continueTargetStack, continueTarget)
	v.visitBlockStmt(forStmt.Body, blockContext)
	v.continueTargetStack = v.continueTargetStack[:len(v.continueTargetStack)-1]
	v.loopCopyBackStack = v.loopCopyBackStack[:len(v.loopCopyBackStack)-1]
	v.finalizeLoopContinueTarget(continueTarget, continueLabelMarker)

	for _, perIterVar := range perIterVars {
		delete(v.forPerIterVars, perIterVar.obj)
	}
}

// forPerIterVar describes one `for i := …` clause variable emitted with Go 1.22+ per-iteration
// semantics (see forClausePerIterVars).
type forPerIterVar struct {
	ident    *ast.Ident   // the `:=` LHS ident (clause references are renamed to carrier)
	obj      types.Object // the loop variable's object (keys the box-suppression set)
	name     string       // adjusted body-scope name (shadow renames applied)
	carrier  string       // clause-scope carrier name (name + ᴛN)
	boxDecl  string       // non-empty: heap-boxed — this fresh box decl opens each iteration
	copyBack bool         // body writes must flow back to the carrier before the post clause
}

// forClausePerIterVars decides which `for init; cond; post` clause-declared variables need
// Go 1.22+ per-iteration emission: any that a func literal of the loop captures (the shared C# clause
// variable would leak the post-mutated final value into every closure), or that is heap-boxed
// (a stored `&i` must point to a DISTINCT box each pass — mirrors visitRangeStmt's deferred
// range-var box). Untouched loops emit exactly as before. clausesInBody reports that a func literal
// of the condition or the post references a variable, or that either takes a boxed one's address, whose own copy is in scope only in the body:
// both clauses then move there (visitForStmt), and every variable is copied back to its carrier,
// since the post writes it in the body.
func (v *Visitor) forClausePerIterVars(forStmt *ast.ForStmt) (perIterVars []*forPerIterVar, clausesInBody bool) {
	assignStmt, ok := forStmt.Init.(*ast.AssignStmt)

	if !ok || assignStmt.Tok != token.DEFINE {
		return nil, false
	}

	// A file before go1.22 has one variable per loop, which the C# clause variable already is
	// (loopVarVersion.go).
	if v.loopVarsPerLoop(forStmt.For) {
		return nil, false
	}

	for _, lhs := range assignStmt.Lhs {
		ident, ok := lhs.(*ast.Ident)

		if !ok || ident.Name == "_" {
			continue
		}

		obj := v.info.Defs[ident]

		if obj == nil {
			continue
		}

		// Probe the box decl BEFORE the object joins forPerIterVars (which suppresses it).
		boxDecl := v.convertToHeapTypeDecl(ident, false)

		clauseCaptured := v.funcLitReferences(forStmt.Cond, obj) || v.funcLitReferences(forStmt.Post, obj)

		// A clause that takes the address of a boxed variable (`for it := walk(); it.next(); `, next on *iter) must
		// reach the box, and the carrier has none: `Ꮡitᴛ1.next()` named nothing (CS0103).
		if boxDecl != "" && (v.loopVarAddressedIn(forStmt.Cond, obj) || v.loopVarAddressedIn(forStmt.Post, obj)) {
			clauseCaptured = true
		}

		if boxDecl == "" && !clauseCaptured && !v.funcLitReferences(forStmt.Body, obj) && !v.deferOrGoCalleeReferences(forStmt.Body, obj) {
			continue
		}

		clausesInBody = clausesInBody || clauseCaptured

		name := v.getIdentName(ident)

		perIterVars = append(perIterVars, &forPerIterVar{
			ident:    ident,
			obj:      obj,
			name:     name,
			carrier:  v.getTempVarName(name),
			boxDecl:  boxDecl,
			copyBack: boxDecl != "" || v.loopVarWrittenIn(forStmt.Body, obj),
		})
	}

	if clausesInBody {
		for _, perIterVar := range perIterVars {
			perIterVar.copyBack = true
		}
	}

	return perIterVars, clausesInBody
}

// funcLitReferences reports whether any func literal within node references obj.
func (v *Visitor) funcLitReferences(node ast.Node, obj types.Object) bool {
	if node == nil || obj == nil {
		return false
	}

	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		funcLit, ok := n.(*ast.FuncLit)

		if !ok {
			return true
		}

		ast.Inspect(funcLit.Body, func(inner ast.Node) bool {
			if found {
				return false
			}

			if ident, ok := inner.(*ast.Ident); ok && v.info.Uses[ident] == obj {
				found = true
				return false
			}

			return true
		})

		return false
	})

	return found
}

// deferOrGoCalleeReferences reports whether a `defer` or `go` statement under node names obj in
// its CALLEE expression. Such a statement is a capture site even though the Go source contains no
// func literal: visitDeferStmt/visitGoStmt SYNTHESIZE one (`() => recv.M()`) for every callee the
// method-group form cannot express -- a result-returning method (`defer c[i].Close()`, net.Conn),
// a named func type (context.CancelFunc), a variadic callee. That synthesis happens long after
// this analysis runs, so without this arm the clause variable stays SHARED and the synthesized
// lambda reads its post-loop value. net's TestConcurrentSetDeadline is the witness: its
// `defer c[i].Close()` over a `[10]Conn` indexed c[10] when the defers fired and panicked with
// index out of range -- a hard failure, not a wrong answer.
//
// Only the CALLEE is consulted. A deferred call's ARGUMENTS are already evaluated at the defer
// statement, exactly as Go requires (`defer((t1, t2) => f(t1, t2), a, i, ref frame)`), so a clause
// variable appearing only in an argument needs no per-iteration copy -- and minting one would move
// emission at every such site for no behavioral gain.
func (v *Visitor) deferOrGoCalleeReferences(node ast.Node, obj types.Object) bool {
	if node == nil || obj == nil {
		return false
	}

	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		var call *ast.CallExpr

		switch stmt := n.(type) {
		case *ast.DeferStmt:
			call = stmt.Call
		case *ast.GoStmt:
			call = stmt.Call
		default:
			return true
		}

		if call == nil {
			return true
		}

		ast.Inspect(call.Fun, func(inner ast.Node) bool {
			if found {
				return false
			}

			if ident, ok := inner.(*ast.Ident); ok && v.info.Uses[ident] == obj {
				found = true
				return false
			}

			return true
		})

		return true
	})

	return found
}

// loopVarAddressedIn reports whether node takes the address of obj's own storage: a pointer-receiver method called on
// it, `&obj`, `&obj.f`, or an array in it sliced.
func (v *Visitor) loopVarAddressedIn(node ast.Node, obj types.Object) bool {
	if node == nil || obj == nil {
		return false
	}

	addressed := false

	rootsAtObj := func(expr ast.Expr) bool {
		ident := v.writeTargetRootIdent(expr)
		return ident != nil && v.info.Uses[ident] == obj
	}

	ast.Inspect(node, func(n ast.Node) bool {
		switch expr := n.(type) {
		case *ast.CallExpr:
			addressed = addressed || v.callImpliesReceiverAddr(expr, obj)
		case *ast.UnaryExpr:
			addressed = addressed || expr.Op == token.AND && rootsAtObj(expr.X)
		case *ast.SliceExpr:
			if t := v.getExprType(expr.X); typeIsArrayValue(t) || t != nil && typeIsTypeParam(t) {
				addressed = addressed || rootsAtObj(expr.X)
			}
		}

		return !addressed
	})

	return addressed
}

// loopVarWrittenIn reports whether node contains a statement that writes obj: an assignment with
// obj, a field of it or an element of an array in it on the left (including a `:=` that REUSES it,
// and a `for obj = range …`), an increment/decrement, or a pointer-receiver method called on it
// (`t.Inc()`, Go's implicit `&t`). Nested func literals are included — a closure invoked during the iteration writes
// the per-iteration variable. Writes through a taken address are not syntactically detectable;
// callers treat every heap-boxed variable as written. A variable also counts as written where an
// operand rooted at its own storage has its address taken (`&a[1]`, `&c.n`) or an array of it is
// sliced (`a[1:]`), since the alias can write it without the variable being boxed.
func (v *Visitor) loopVarWrittenIn(node ast.Node, obj types.Object) bool {
	if node == nil || obj == nil {
		return false
	}

	written := false

	// rootsAtObj reports whether expr is the variable's own storage: the variable, its value fields and its array
	// elements (writeTargetRootIdent), not a pointee.
	rootsAtObj := func(expr ast.Expr) bool {
		ident := v.writeTargetRootIdent(expr)
		return ident != nil && v.info.Uses[ident] == obj
	}

	// A write roots at the variable's own storage: the variable, a field of it, or an element of an array in it
	// (writeTargetRootIdent). An element or field write through a type-parameter variable (`a[1] += 10`, `a[1].n++`,
	// with a of type T ~[2]int or T ~[2]cell) writes the variable itself: its value is a struct over shared storage,
	// not a box. A pointer-receiver method called on it writes it too (callImpliesReceiverAddr, below).
	markIfObj := func(expr ast.Expr) {
		if rootsAtObj(expr) {
			written = true
		}
	}

	// markIfAliased marks an operand whose address is taken, or that is sliced, when it roots at the variable's own
	// storage.
	markIfAliased := func(expr ast.Expr) {
		if rootsAtObj(expr) {
			written = true
		}
	}

	ast.Inspect(node, func(n ast.Node) bool {
		if written {
			return false
		}

		switch stmt := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range stmt.Lhs {
				markIfObj(lhs)
			}
		case *ast.IncDecStmt:
			markIfObj(stmt.X)
		case *ast.CallExpr:
			if v.callImpliesReceiverAddr(stmt, obj) {
				written = true
			}
		case *ast.UnaryExpr:
			// `&a[1]` or `&c.n` handed to a call, or `a[1:]` below, writes the variable's own storage through the alias.
			if stmt.Op == token.AND {
				markIfAliased(stmt.X)
			}
		case *ast.SliceExpr:
			if t := v.getExprType(stmt.X); typeIsArrayValue(t) || t != nil && typeIsTypeParam(t) {
				markIfAliased(stmt.X)
			}
		case *ast.RangeStmt:
			if stmt.Tok == token.ASSIGN {
				if stmt.Key != nil {
					markIfObj(stmt.Key)
				}

				if stmt.Value != nil {
					markIfObj(stmt.Value)
				}
			}
		}

		return true
	})

	return written
}

// assertLoopCondKeepAlive stops a loop condition that did not spill but declared a system call's keep-alive temp that
// reads its box ahead of the statement: that declaration stands ahead of the loop and would read the pointer once. A
// condition's first-evaluated funnel call spreads its results, which spills the condition into the loop body, where the
// declaration runs every iteration (collectSyscallFunnelRoots); any other takes its box at the argument. A funnel with
// ONE result does not spread, so as a condition's first call it declares its temp ahead and does not spill: darwin's
// crypto/x509/internal/macos syscall is one (TestLoopCondKeepAliveStopsASingleResultFunnel reaches it).
func (v *Visitor) assertLoopCondKeepAlive(condSpilled bool, aheadBefore int) {
	if !condSpilled && v.syscallKeepAliveAheadDecls != aheadBefore {
		panic("@assertLoopCondKeepAlive - a loop condition that did not spill declared a system call's keep-alive temp ahead of the loop, where it would read the pointer once")
	}
}
