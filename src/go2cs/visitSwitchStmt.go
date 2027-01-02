// visitSwitchStmt.go - Gbtc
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
	"slices"
	"strings"
)

// caseBodyHasSwitchBreak reports whether a switch case body contains a bare `break` that targets the
// SWITCH itself — i.e. a `break` not enclosed by a nested loop/switch/select (which would catch it)
// or a function literal. A Go `break` inside a switch case exits the switch; when the switch is
// lowered to an `if / else if` chain (no enclosing C# switch), that `break` has no target (CS0139),
// so such a case body is wrapped in a `do { … } while (false)` whose `break` exits the case.
func caseBodyHasSwitchBreak(body []ast.Stmt) bool {
	found := false

	for _, stmt := range body {
		ast.Inspect(stmt, func(n ast.Node) bool {
			if found {
				return false
			}

			switch node := n.(type) {
			case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.FuncLit:
				return false // a nested loop/switch/select/closure catches its own breaks
			case *ast.BranchStmt:
				if node.Tok == token.BREAK && node.Label == nil {
					found = true
					return false
				}
			}

			return true
		})
	}

	return found
}

// isTerminatingStmt reports whether a statement is a Go "terminating statement" (spec §Terminating
// statements) — one after which control cannot fall through. Used to decide whether a switch case can
// fall OUT of the switch: a non-terminating (and non-`fallthrough`) case means the switch is NOT terminal,
// so no unreachable trailing `return default;` may follow it (see visitSwitchStmt). CONSERVATIVE by
// design — it returns false for any form it does not fully analyze (`for`/`switch`), which only
// forgoes the trailing return (leaving the rarer CS0161), NEVER a false "terminal" that would make the
// trailing return reachable and silently return the zero value. `fallthrough` is NOT terminating here
// (tracked separately as a case that continues into the next clause); a lone `break`/`continue` is not.
func isTerminatingStmt(stmt ast.Stmt, info *types.Info) bool {
	switch s := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return s.Tok == token.GOTO
	case *ast.LabeledStmt:
		return isTerminatingStmt(s.Stmt, info)
	case *ast.BlockStmt:
		return isTerminatingStmtList(s.List, info)
	case *ast.IfStmt:
		// Terminating only with an `else` where BOTH branches terminate.
		return s.Else != nil && isTerminatingStmt(s.Body, info) && isTerminatingStmt(s.Else, info)
	case *ast.SelectStmt:
		// Go's spec: a select is terminating when no `break` refers to it and every clause's list, the default's
		// included, terminates. go-sqlite3's SQLiteStmt.exec returns through a blocking select one of whose clauses
		// ends in a nested select with a default, every branch returning; without this arm the outer select's
		// trailing `return default;` was withheld and the function failed CS0161 (COORD's ruling of
		// 2026-11-29T05:01:51Z, the compile seat). Conservative as the rest: a LABELED break anywhere in a clause
		// (which could name this select from inside a nested loop) disqualifies it.
		for _, clause := range s.Body.List {
			commClause, ok := clause.(*ast.CommClause)

			if !ok || caseBodyHasSwitchBreak(commClause.Body) || bodyHasLabeledBreak(commClause.Body) || !isTerminatingStmtList(commClause.Body, info) {
				return false
			}
		}

		return true
	case *ast.ExprStmt:
		// A call to the built-in `panic` is terminating. A declaration SHADOWING `panic` makes the
		// call an ordinary one that returns normally (see identIsUniverseBuiltin), so it is not.
		if call, ok := s.X.(*ast.CallExpr); ok {
			if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "panic" {
				if _, isBuiltin := info.ObjectOf(ident).(*types.Builtin); isBuiltin {
					return true
				}
			}
		}
	}

	return false
}

// bodyHasLabeledBreak reports whether a statement list holds a labeled `break` anywhere outside a function literal.
func bodyHasLabeledBreak(body []ast.Stmt) bool {
	found := false

	for _, stmt := range body {
		ast.Inspect(stmt, func(n ast.Node) bool {
			if found {
				return false
			}

			switch node := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.BranchStmt:
				if node.Tok == token.BREAK && node.Label != nil {
					found = true
					return false
				}
			}

			return true
		})
	}

	return found
}

// isTerminatingStmtList reports whether a statement list terminates — its final non-empty statement is a
// terminating statement (Go spec: an empty trailing statement does not affect termination).
func isTerminatingStmtList(list []ast.Stmt, info *types.Info) bool {
	for i := len(list) - 1; i >= 0; i-- {
		if _, empty := list[i].(*ast.EmptyStmt); empty {
			continue
		}

		return isTerminatingStmt(list[i], info)
	}

	return false
}

// splitLabeledFallthroughs writes a clause's last statement `next: fallthrough` as the two statements Go takes it for,
// `next:` and `fallthrough`. Every reader of a clause looks for the fallthrough itself at the end of its body; under a label it
// was missed, and the clause ended there without a word: github.com/jackc/pgx/v5's `sslmode=require` with a root certificate
// goes to the next clause that way.
func splitLabeledFallthroughs(file *ast.File) {
	if file == nil {
		return
	}

	ast.Inspect(file, func(n ast.Node) bool {
		clause, ok := n.(*ast.CaseClause)

		if !ok || len(clause.Body) == 0 {
			return true
		}

		labeled, ok := clause.Body[len(clause.Body)-1].(*ast.LabeledStmt)

		for ok {
			if branch, isBranch := labeled.Stmt.(*ast.BranchStmt); isBranch && branch.Tok == token.FALLTHROUGH {
				labeled.Stmt = &ast.EmptyStmt{Semicolon: labeled.Colon + 1, Implicit: true}
				clause.Body = append(clause.Body, branch)
				break
			}

			labeled, ok = labeled.Stmt.(*ast.LabeledStmt)
		}

		return true
	})
}

// visitSwitchStmt wraps the core emission with the labeled-statement break target: a
// LABELED switch's `break Label` statements emit `goto break_Label` (a bare C# break
// exits only the innermost construct), so the label must be DECLARED after the switch
// (regexp/syntax parse.go's BigSwitch, CS0159 x11). Switches take no continue label.
func (v *Visitor) visitSwitchStmt(switchStmt *ast.SwitchStmt, target LabeledStmtContext) {
	v.visitSwitchStmtCore(switchStmt, target.label)

	if len(target.label) > 0 {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("%s:;", getBreakLabelName(target.label))
	}
}

// label names the switch's own label, if any, for the terminating-statement test.
func (v *Visitor) visitSwitchStmtCore(switchStmt *ast.SwitchStmt, label string) {
	v.noteClauseSpans(switchStmt.Body)
	defer v.trimTrailingLineBreak()

	// A tagged switch whose tag is the CONSTANT `true` (`switch c := s[i]; true { case cond: … }`
	// — strconv readFloat) is Go's idiom for an expressionless switch with an init statement:
	// each boolean case CONDITION matches when it holds. Normalize to the expressionless form
	// (nil tag) — the tagged routes would otherwise emit the conditions as C# case labels /
	// constant patterns, which must be compile-time constants (CS9135).
	tag := switchStmt.Tag

	if tag != nil {
		if tv, ok := v.info.Types[tag]; ok && tv.Value != nil && tv.Value.Kind() == constant.Bool && constant.BoolVal(tv.Value) {
			tag = nil
		}
	}

	var caseClauses []*ast.CaseClause
	var caseHasFallthroughStmt []bool

	for _, stmt := range switchStmt.Body.List {
		if caseClause, ok := stmt.(*ast.CaseClause); ok {
			caseClauses = append(caseClauses, caseClause)
			caseHasFallthroughStmt = append(caseHasFallthroughStmt, false)
		} else {
			v.showWarning("@visitSwitchStmt - unexpected Stmt type (non CaseClause) encountered in SwitchStmt: %T", stmt)
		}
	}

	if tag != nil {
		v.markInlineArrayCaseLiterals(tag, caseClauses)
	}

	allConst := true
	namedTypes := false
	hasFallthroughs := false
	defaultCaseFallsThrough := false

	// A TAG that is itself a CONSTANT emitted as `static readonly` — an untyped const's
	// UntypedInt wrapper (`switch goarch.PtrSize`, reflect abi.go) or a uintptr-struct const —
	// cannot govern a C# switch: the int case labels are not constants OF the wrapper struct
	// type (CS9135 ×2). Force the if-else (==) form, whose wrapper == operators compare
	// cleanly. The recorded tag TYPE is no help here (go/types records the untyped constant's
	// DEFAULT type in tag position), so gate on the object resolution: a constant-valued tag
	// that is not a true C# const. A variable tag (Value == nil) stays switchable. The same
	// tag also disables the `is` constant-pattern form below (`exprᴛ1 is 4` needs 4 to be a
	// constant OF the wrapper type — same CS9135); only the `==` operator compares cleanly.
	tagIsStaticReadonlyConst := false

	if tag != nil {
		if tv, ok := v.info.Types[tag]; ok && tv.Value != nil && !v.isCSharpConstantExpr(tag) {
			allConst = false
			tagIsStaticReadonlyConst = true
		}
	}

	// A tag whose type is a NAMED (non-interface) type renders as a [GoType] wrapper struct. An
	// untyped-LITERAL case label adopts the tag's named type in context (go/types records it on
	// the label), but its C# render is a bare literal of the UNDERLYING type: it can neither be a
	// constant pattern (`exprᴛ1 is 0x01` — CS9135, constant pattern against the wrapper; net/http
	// socksReply.String) nor compare bare (`exprᴛ1 == 0x01` is ambiguous between the wrapper's ==
	// and the underlying's built-in ==, both reachable through the wrapper's two-way implicit
	// operators). Force the if-else (==) form and cast such literal labels to the tag type.
	// (Ident/selector labels render at the wrapper type already and need no cast; the label
	// screening below cannot flag this case via namedTypes — it short-circuits per label once
	// allConst is false, so a mixed const-ident + literal switch never reaches its named check.)
	tagIsNamedWrapper := false
	var tagNamedType *types.Named

	// An INTERFACE tag compares each untyped constant label as Go's default type for it (an int 1, not a
	// C# Int32; an @string, not a u8 span), the cast the interface `==` takes (applyUntypedConstBoxCast).
	tagIsInterface := false

	if tag != nil {
		tagIsInterface, _ = isInterface(v.getType(tag, false))
	}

	if tag != nil {
		if named, ok := types.Unalias(v.getType(tag, false)).(*types.Named); ok {
			if tagIface, _ := isInterface(named); !tagIface {
				tagIsNamedWrapper = true
				tagNamedType = named
			}
		}
	}

	for i, caseClause := range caseClauses {
		if caseClause.List == nil {
			if i > 0 && caseHasFallthroughStmt[i-1] {
				defaultCaseFallsThrough = true
			}

			// A LEADING/MIDDLE default can itself fall through (ascii85's
			// `default: … fallthrough; case 3:`) — without recording it the next case
			// emitted `else if` after the bare default block (CS8641 cascade ×5).
			if caseClause.Body != nil {
				for _, stmt := range caseClause.Body {
					if branchStmt, ok := stmt.(*ast.BranchStmt); ok && branchStmt.Tok == token.FALLTHROUGH {
						hasFallthroughs = true
						caseHasFallthroughStmt[i] = true
					}
				}
			}

			continue
		}

		// Check if all case clauses are constant values
		for _, expr := range caseClause.List {
			// Check if the expression is a function call, a non-value type or is an untyped expression
			if !v.isNonCallValue(expr) || v.containsUntypedExpr(expr) {
				allConst = false
				break
			}

			// A C# `switch` case label must be a compile-time constant. An identifier/selector label
			// that resolves to anything other than a C# `const` — a plain variable, a struct field
			// (`frame.fp`), a const emitted as `static readonly` (untyped/named/cross-package, e.g.
			// `goarch.PtrSize`), or an address-of expression — is not, so a C# switch is invalid
			// (CS9135). containsUntypedExpr/the *types.Named check above miss these because the label
			// is typed to the switch tag's type in context. Force the if-else (==) form for them.
			switch labelExpr := expr.(type) {
			case *ast.Ident, *ast.SelectorExpr:
				if !v.isCSharpConstantExpr(expr) {
					allConst = false
				}
			case *ast.UnaryExpr:
				// An address-of (`&frame.fp` → `Ꮡframe.Value.fp`) is a runtime value, never a constant.
				if labelExpr.Op == token.AND {
					allConst = false
				}
			}

			if !allConst {
				break
			}

			tv, ok := v.info.Types[expr]

			if !ok {
				break
			}

			// A case label that is not even a GO compile-time constant (`case 1<<flt.expbits - 1:`
			// — flt is a variable; Go tagged-switch labels may be runtime expressions) can never
			// be a C# case label (CS9135). Ident/Selector/&-labels are screened above; this
			// catches the compound forms (binary/index/paren…). Force the if-else (==) form.
			if tv.Value == nil {
				allConst = false
				break
			}

			// A label typed as a TYPE PARAMETER is not a C# constant even when Go calls it one: the constant meets T
			// through a golib call (ConvertToType<T>, StringToType<T>), so `case builtin.ConvertToType<T>(5):` is
			// CS0150. Force the if-else form, whose clauses take the `when` guard canUsePatternMatch gives such a label.
			if _, ok := types.Unalias(tv.Type).(*types.TypeParam); ok {
				allConst = false
				break
			}

			// Named typed are not constant values in C# conversion
			if _, ok := tv.Type.(*types.Named); ok {
				allConst = false
				namedTypes = true
				break
			}

			// A uintptr-typed label (even a plain literal — it adopts the switch tag's type in
			// context, so `case 4:` under `switch t.Size_` types as uintptr) can never be a C#
			// constant: uintptr is a golib STRUCT (golib/uintptr.cs), so a constant-label switch
			// over it is invalid (CS9135). A complex label is the same case (switchLabelHasNoCSharpConstant).
			// Force the if-else (==) form.
			if switchLabelHasNoCSharpConstant(tv.Type) {
				allConst = false
				break
			}

			// An int or uint label beyond the 32-bit range is no C# constant (labelBeyondCSharpConstant). Force the
			// if-else form.
			if labelBeyondCSharpConstant(tv) {
				allConst = false
				break
			}

			// A compound label C# does not fold (compoundLabelHasNoCSharpConstant) is no case label either.
			if v.compoundLabelHasNoCSharpConstant(expr) {
				allConst = false
				break
			}
		}

		// Check if any case clause has a fallthrough statement
		if caseClause.Body != nil {
			for _, stmt := range caseClause.Body {
				if branchStmt, ok := stmt.(*ast.BranchStmt); ok && branchStmt.Tok == token.FALLTHROUGH {
					hasFallthroughs = true
					caseHasFallthroughStmt[i] = true
				}
			}
		}
	}

	// When the switch lowers to an if/else-if chain (non-constant cases on a tagged switch), the
	// `default` clause becomes the trailing `else`. Go allows `default` in any position, but in the
	// chain a leading/middle default emits a bare `{ /* default: */ … }` followed by `else if`
	// (CS8641 "else cannot start a statement"). Move the single default clause to the end. This is
	// safe even when the switch has fallthroughs, AS LONG AS the default itself does not participate
	// in fallthrough — the preceding clause must not fall through into it and it must not fall
	// through out (those are source-order-sensitive); removing a fallthrough-independent default
	// preserves every other clause's fallthrough link. The C# `switch` branches accept `default`
	// anywhere, so this is only for the if/else-chain path.
	//
	// A default this does NOT move — because it participates in fallthrough, or because the switch
	// took the chain via hasFallthroughs with constant labels — is guarded IN PLACE on the
	// precomputed any-case-match below instead. Widening this gate to cover those was tried and
	// rejected: reordering moves the clause's STATEMENTS but comments attach by source position, so
	// regexp/syntax parseEscape's default-clause commentary migrated into the octal arm above it.
	// Guarding in place fixes the same defect with no code motion, and keeps the emitted C# in Go's
	// clause order.
	//
	// Only a switch WITH fallthroughs still takes the chain: one without becomes a C# pattern switch
	// (below), where `default` sits in Go's position and is tried last, as in Go, so nothing moves.
	if !allConst && tag != nil && hasFallthroughs {
		for i, caseClause := range caseClauses {
			if caseClause.List != nil || i == len(caseClauses)-1 {
				continue
			}

			fallsIntoDefault := i > 0 && caseHasFallthroughStmt[i-1]

			if fallsIntoDefault || caseHasFallthroughStmt[i] {
				break // default participates in fallthrough — keep source order
			}

			reorderedClauses := make([]*ast.CaseClause, 0, len(caseClauses))
			reorderedFlags := make([]bool, 0, len(caseClauses))

			for j := range caseClauses {
				if j == i {
					continue
				}

				reorderedClauses = append(reorderedClauses, caseClauses[j])
				reorderedFlags = append(reorderedFlags, caseHasFallthroughStmt[j])
			}

			reorderedClauses = append(reorderedClauses, caseClause)
			reorderedFlags = append(reorderedFlags, caseHasFallthroughStmt[i])
			caseClauses = reorderedClauses
			v.holdClauseComments(caseClause.Colon)
			defer v.releaseClauseComments(caseClause.Colon)
			caseHasFallthroughStmt = reorderedFlags
			break
		}
	}

	// Any declared variable is scoped to the switch statement, so it gets a sub-block, unless
	// analyzeInitScopes cleared the init to be a statement of the enclosing block, as Go writes it.
	initBraced := switchStmt.Init != nil && v.initScopeShapes[switchStmt] != initScopeDropped

	if initBraced {
		v.outputBuilder.WriteString(v.newline)
		v.writeOutput("{")
		v.indentLevel++
	}

	if switchStmt.Init != nil {
		v.visitStmt(switchStmt.Init, []StmtContext{})
	}

	// Go evaluates the tag once, before the cases, reading its operands after the calls in it
	// (operandOrder.go), so its prelude goes before the switch.
	if tag != nil {
		endOperandOrder := v.beginOperandOrderPrelude(tag)
		defer endOperandOrder()

		// A multi-value spread in the tag (`switch f(g())`) needs a place ahead of the switch for its results, and
		// the tag renders later, in more than one place: the whole tag is evaluated once into a temp there. A method
		// value in the tag copies its receiver in the same place (hoistSpreadTag).
		if endSpreadTag := v.hoistSpreadTag(tag); endSpreadTag != nil {
			defer endSpreadTag()
		}
	}

	// A func literal in a case label declares the variables it captures ahead of the switch (caseLabelExpr).
	switchStart, labelDecls := v.outputBuilder.Len(), &strings.Builder{}
	defer func() { v.spliceOutput(switchStart, labelDecls.String()) }()

	v.outputBuilder.WriteString(v.newline)

	if hasFallthroughs || (!allConst && tag != nil) {
		// Most complex scenario with standalone if's, and fallthrough
		exprVarName := v.getTempVarName("expr")

		// A tagged switch WITHOUT fallthrough becomes a C# pattern switch over the tag: `switch (tag) {
		// case var ᴛ when ᴛ == L: { … break; } … default: { … } }`. Its labels are not C# constants (the
		// reason it is here and not in the constant switch below), so each clause binds the tag to `ᴛ`
		// and tests it in a `when` guard, and C# tries the guards in label order, stops at the first
		// that holds, and tries `default` last wherever it is written — Go's order, label for label. A
		// Go `break` then exits the switch and a `continue` the loop, as written, with no wrapper. The
		// clause conditions are the chain's own, rendered with `ᴛ` as the tag, so each label keeps its
		// operator: a clause the chain tests with `is` keeps its constant pattern (`case A or B:`).
		// The tag temp's name is still taken, so the names that follow do not shift; a pattern switch
		// nested in another's clause names its variable `ᴛ2`, `ᴛ3`, since the outer one is in scope.
		//
		// A tag whose Go type is a STRING keeps the temp and switches on the expressionless governor
		// instead: `var exprᴛ1 = tag; switch (ᐧ) { case {} when exprᴛ1 == L: … }`. C# picks a switch's
		// governing type through a user-defined implicit conversion when exactly one reaches a classic
		// governing type, and golib's @string has one, to System.String: `switch (tag)` would bind `ᴛ`
		// as a decoded .NET string, where `ᴛ == "x"u8` does not compile and `ᴛ == s` compares UTF-16
		// text, under which two different invalid UTF-8 byte strings are equal. The temp keeps the
		// tag's own type and golib's byte-wise ==. (A named numeric is re-governed to its underlying
		// integer, which compares the same values, so it keeps the pattern switch.)
		patternSwitch := !hasFallthroughs
		stringTag := false

		if patternSwitch && tag != nil {
			if tagType := v.info.TypeOf(tag); tagType != nil {
				stringTag = isStringTyped(tagType)
			}
		}

		if patternSwitch && !stringTag {
			v.patternSwitchDepth++
			defer func() { v.patternSwitchDepth-- }()

			exprVarName = v.switchTagTempName(v.patternSwitchDepth)
		}

		// A tag that is ONE plain identifier is read the way Go wrote it (switchTagInPlace, switchTagTempPrefix):
		// in place when nothing can change it between the first and the last label test, otherwise through a
		// temp named after it (`var osᴛ1 = os;`). The "expr" name above stays taken, so later temps keep their
		// numbers.
		tagInPlace := false

		if tag != nil && (!patternSwitch || stringTag) {
			if v.switchTagInPlace(tag, caseClauses, hasFallthroughs) {
				exprVarName = v.convExpr(tag, v.switchTagExprContexts(tag))
				tagInPlace = true
			} else if prefix := switchTagTempPrefix(tag, v.info); prefix != "" {
				exprVarName = v.getTempVarName(prefix)
			}
		}

		var matchVarName string

		if hasFallthroughs {
			matchVarName = v.getTempVarName("match")
		}

		// The running match flag is READ only by a case reached through fallthrough (`fallthrough ||
		// !match && …`) and by a TRAILING default (`!match`). When neither exists — the only
		// fallthrough target is a non-trailing default, which reads the precomputed any-match flag
		// below — the flag is write-only (CS0219, encoding/json decodeState.array), so it is neither
		// declared nor set. Its temp name is still taken, so the names that follow do not shift.
		matchFlagRead := false

		for ci, cc := range caseClauses {
			reachedByFallthrough := ci > 0 && caseHasFallthroughStmt[ci-1]
			trailing := ci == len(caseClauses)-1

			if cc.List != nil && reachedByFallthrough || cc.List == nil && trailing && hasFallthroughs {
				matchFlagRead = true
			}
		}

		// A NON-TRAILING default participating in fallthrough (ascii85's leading
		// `default: … fallthrough`) must run only when NO case matches while executing in
		// SOURCE order — so a SECOND var PRECOMPUTES the OR of every case condition and the
		// default emits as `if (!anyMatch) { … }`. The running match flag keeps its exact
		// false-init + per-case set semantics (each case's `!match &&` prefix reads it, so
		// it cannot double as the precomputed predicate). Conditions are rendered ONCE here
		// (convExpr has side effects) and consumed by the emission loop below.
		// ANY default the reorder above left in a non-trailing position needs it — not just one that
		// falls through. The running match flag only reflects the arms emitted BEFORE the default, so
		// every guard built from it is wrong for a value one of the LATER cases matches: `!match` is
		// true, the default body runs, and those cases are dead code. Three shapes reach here, and the
		// corpus held one live instance of each of the first two:
		//
		//   FALLEN INTO — `case reflect.Interface: … fallthrough; default: …; case reflect.Array,
		//   reflect.Slice:` (encoding/json decode.go array). Emitted `if (fallthrough || !match)`, so
		//   every array and slice target took the error arm: json.Unmarshal failed EVERY JSON array
		//   whose target was not a bare interface ("cannot unmarshal array into Go value of type
		//   [1]interface {}" — net/rpc/jsonrpc passes params as [1]any — and the same for every []T).
		//
		//   BARE BLOCK — a leading/middle default in a constant-label switch with fallthroughs, which
		//   the reorder's gate does not cover. Emitted `{ /* default: */ … }` with no condition at
		//   all, so it ran unconditionally: internal/bisect parsePattern failed EVERY pattern with
		//   "invalid pattern syntax". (regexp/syntax parseEscape has the same shape and survived only
		//   because its default body re-tests !isalnum(c), excluding its own case labels by accident.)
		//
		//   FALLS OUT — `default: … fallthrough; case 3:` (ascii85), already handled here.
		nonTrailingDefault := false

		for ci, cc := range caseClauses {
			if cc.List == nil && ci < len(caseClauses)-1 && !patternSwitch {
				nonTrailingDefault = true
			}
		}

		var anyMatchVarName string

		if nonTrailingDefault {
			anyMatchVarName = v.getTempVarName("match")
		}

		// Constant labels of a tag exclude one another. The conditions of a tagless switch do not, nor do labels that are
		// variables or calls: Go takes the FIRST that holds and tests none after it. The chain breaks at a fallthrough's
		// target, whose `if` stands by itself, so an `else if` further down asks only that target. Such a clause is
		// guarded (clauseNeedsMatchGuard), and where a default takes part, the labels are evaluated once, in order, into
		// the number of the clause that matched (matchIsIndex); the any-match flag evaluated each of them twice.
		//
		//	switch { case x < 2: a(); case x < 4: b(); fallthrough; case x < 6: c(); case x < 8: d() }   // x = 1 ran a and d
		matchIsIndex := nonTrailingDefault && hasFallthroughs && !switchLabelsExclude(tag, caseClauses, v.info)
		guardClauses := hasFallthroughs && !nonTrailingDefault && !switchLabelsExclude(tag, caseClauses, v.info)

		if matchIsIndex {
			matchFlagRead = false
		}

		// A clause that holds a fallthrough may leave the switch by a `break` before it.
		leavesBeforeFalling := func(i int) bool {
			return caseHasFallthroughStmt[i] && caseBodyHasSwitchBreak(caseClauses[i].Body)
		}

		caseConds := make([]string, len(caseClauses))
		caseUsesPattern := make([]bool, len(caseClauses))

		for ci, cc := range caseClauses {
			if cc.List == nil {
				continue
			}

			caseClauseCount := len(cc.List)
			usePattenMatch := !namedTypes && !tagIsStaticReadonlyConst && !tagIsNamedWrapper && v.canUsePatternMatch(caseClauseCount, cc, tag != nil)
			caseUsesPattern[ci] = usePattenMatch

			tagNeedsAreEqual := false

			if !usePattenMatch && tag != nil {
				if tagIface, _ := isInterface(v.getType(tag, false)); tagIface {
					tagNeedsAreEqual = true
				}
			}

			cond := &strings.Builder{}

			for li, expr := range cc.List {
				needAreEqualClose := false
				ifaceLabelTag := ""

				if !usePattenMatch && tag != nil {
					ifaceLabelTag = v.switchTagForInterfaceLabel(tag, expr, exprVarName)
				}

				// Where this label's comparison starts, after the ` || ` that joins it to the one before.
				labelStart := cond.Len()

				if li > 0 && !usePattenMatch {
					labelStart += len(" || ")
				}

				// A label runs only when the labels before it did not match, so a multi-value spread in it
				// sequences inside its own comparison (convShortCircuitOperand), never ahead of the switch.
				var labelPrefix *strings.Builder
				savedShortCircuitPrefix := v.shortCircuitPrefix

				// A tagless label in pattern form (`case {} when store(() => cʗ1.Get()) is 0:`) is one bool, so a method
				// value's receiver copy sequences inside it the same way: `(c is var cʗ1 && store(...) is 0)`.
				if !usePattenMatch || tag == nil && len(cc.List) == 1 {
					labelPrefix = &strings.Builder{}
					v.shortCircuitPrefix = labelPrefix
				}

				// A named struct tag and an unnamed struct value, or the reverse, compare as `==` does
				// (namedUnnamedStructComparison): the unnamed one is cast to the named type.
				tagOperand, labelCast := exprVarName, ""

				if tag != nil && !usePattenMatch && !tagNeedsAreEqual && ifaceLabelTag == "" {
					if tagType, labelType := v.info.TypeOf(tag), v.info.TypeOf(expr); v.foreignUnnamedStructPair(tagType, labelType) {
						// Neither type is this package's: the unnamed one goes through the pair's function (foreignUnnamedStructMove.go).
						if isNamedStruct(tagType) {
							v.markForeignStructMove(tagType, ast.Unparen(expr))
						} else {
							tagOperand, _ = v.foreignStructMoveCall(labelType, tagType, exprVarName)
						}
					} else if namedName, tagIsUnnamed, ok := v.namedUnnamedStructCase(tag, expr); ok {
						if tagIsUnnamed {
							tagOperand = "(" + namedName + ")" + exprVarName
						} else {
							labelCast = namedName
						}
					} else if !v.isUntypedConstant(tag) && v.lossyUntypedFloatComparand(expr, v.info.TypeOf(tag)) {
						// The label is a named constant of another precision: compared at the tag's type, as `==` is.
						labelCast = v.constOperandCSType(v.info.TypeOf(tag))
					}
				}

				if li == 0 {
					if tag != nil {
						if usePattenMatch {
							cond.WriteString(exprVarName)
							cond.WriteString(" is ")
						} else if ifaceLabelTag != "" {
							cond.WriteString(fmt.Sprintf("AreEqual(%s, ", ifaceLabelTag))
							needAreEqualClose = true
						} else if tagNeedsAreEqual {
							cond.WriteString(fmt.Sprintf("AreEqual(%s, ", exprVarName))
							needAreEqualClose = true
						} else {
							cond.WriteString(tagOperand)
							cond.WriteString(" == ")
						}
					}
				} else {
					if usePattenMatch {
						cond.WriteString(" or ")
					} else {
						cond.WriteString(" || ")

						if tag != nil {
							if ifaceLabelTag != "" {
								cond.WriteString(fmt.Sprintf("AreEqual(%s, ", ifaceLabelTag))
								needAreEqualClose = true
							} else if tagNeedsAreEqual {
								cond.WriteString(fmt.Sprintf("AreEqual(%s, ", exprVarName))
								needAreEqualClose = true
							} else {
								cond.WriteString(tagOperand)
								cond.WriteString(" == ")
							}
						}
					}
				}

				context := DefaultPatternMatchExprContext()

				if usePattenMatch {
					context.usePattenMatch = true
					context.declareIsExpr = li == 0
				} else if caseClauseCount > 1 && tag == nil {
					cond.WriteRune('(')
				}

				endPrefixOrder := v.beginPrefixSpreadOrder(expr)
				labelContexts := []ExprContext{context}

				if tag != nil && !usePattenMatch {
					// A pointer label is the pointer, as a pointer tag is: a parameter or a receiver `a` alone renders as the
					// struct it points to.
					labelContexts = append(labelContexts, v.switchTagExprContexts(expr)...)
				}

				labelExpr := v.caseLabelExpr(labelDecls, func() string { return v.convExpr(expr, labelContexts) })
				endPrefixOrder()
				v.shortCircuitPrefix = savedShortCircuitPrefix

				if labelCast != "" {
					labelExpr = v.structCastOf(labelCast, expr, labelExpr)
				}

				// golib's AreEqual takes the bytes of a string label as they are, so nothing is made of them at each test.
				if tagIsInterface && !(needAreEqualClose && rendersAsStringSpan(expr, labelExpr)) {
					labelExpr = v.applyUntypedConstBoxCast(expr, labelExpr)
				}

				// Compared with an interface, the label takes the treatment `==` gives such an operand (convBinaryExpr).
				if tagNeedsAreEqual && comparesAsTypedNil(v.getType(expr, false)) {
					labelExpr = v.boxPointerIntoEmptyInterface(v.info.TypeOf(tag), expr, labelExpr)
				}

				// A CONSTANT label under a named-wrapper tag renders from its underlying-typed
				// parts (a bare `0x01`), so the `==` is ambiguous between the wrapper's operator
				// and the underlying's built-in (see tagIsNamedWrapper above) — cast it to the tag
				// type. Ident/selector labels already render AT the wrapper type (a `static
				// readonly socksReply` const), and a conversion-call label spells its own type.
				if tagIsNamedWrapper {
					switch expr.(type) {
					case *ast.Ident, *ast.SelectorExpr:
						// A TYPED constant label renders at the wrapper type already; an UNTYPED string one
						// (`case strconst.Bridge:` under a defined string tag) renders as an @string static,
						// and the label's `==` ties (castNamedUntypedStringConst).
						labelExpr = v.castNamedUntypedStringConst(expr, labelExpr)
					case *ast.CallExpr:
					default:
						// A string literal is a span of bytes, which the wrapper's own `==` takes: the comparison that
						// `t == "get"` gets outside a switch, and no string is made at each test.
						if rendersAsStringSpan(expr, labelExpr) {
							break
						}

						if tv, ok := v.info.Types[expr]; ok && tv.Value != nil {
							// getCSharpTypeName resolves lazily HERE — resolving it at switch entry
							// registers a file-local import alias for a cross-package tag type
							// even when no label ever needs the cast (an unused using).
							labelExpr = "(" + v.getCSharpTypeName(tagNamedType) + ")(" + labelExpr + ")"
						}
					}
				}

				// A label is compared with the tag by `==`, so a complex tag gives it its own type. An untyped constant
				// as the tag (`switch xi`) is emitted as golib's UntypedComplex, which the label already matches.
				if tag != nil && !needAreEqualClose && !v.isUntypedConstant(tag) {
					labelExpr, _ = v.complexConstOperand(expr, labelExpr, v.info.TypeOf(tag), token.EQL, false)
				}

				// The label is the right operand of the tag's `==`, so one that would let the `==` bind into it is
				// parenthesized (caseLabelAsEqualityOperand).
				if tag != nil && !usePattenMatch && !needAreEqualClose {
					labelExpr = caseLabelAsEqualityOperand(labelExpr)
				}

				cond.WriteString(labelExpr)

				if needAreEqualClose {
					cond.WriteRune(')')
				}

				if !usePattenMatch && caseClauseCount > 1 && tag == nil {
					cond.WriteRune(')')
				}

				// `case nil:` over a type parameter asks what `p == nil` asks: AreEqual takes an empty slice or map for a nil one.
				if tag != nil && !usePattenMatch && v.exprIsUniverseNil(expr) {
					if tp, ok := types.Unalias(v.info.TypeOf(tag)).(*types.TypeParam); ok {
						if nilCheck, ok := v.typeParamNilCheck(tp, func() string { return exprVarName }); ok {
							rest := cond.String()[:labelStart]
							cond.Reset()
							cond.WriteString(rest + nilCheck)
						}
					}
				}

				if labelPrefix != nil && labelPrefix.Len() > 0 {
					label := cond.String()[labelStart:]
					rest := cond.String()[:labelStart]
					cond.Reset()
					cond.WriteString(rest + "(" + labelPrefix.String() + label + ")")
				}
			}

			caseConds[ci] = cond.String()
		}

		if patternSwitch {
			if stringTag && !tagInPlace {
				v.writeSwitchTagTemp(tag, caseClauses, exprVarName)
			}

			v.writePatternSwitch(tag, caseClauses, caseConds, caseUsesPattern, exprVarName, stringTag)

			if initBraced {
				v.indentLevel--
				v.writeOutputLn("}")
			}

			return
		}

		if tag != nil && !tagInPlace {
			v.writeSwitchTagTemp(tag, caseClauses, exprVarName)
		}

		if hasFallthroughs && matchFlagRead {
			if v.options.preferVarDecl {
				v.writeOutput("var ")
			} else {
				v.writeOutput("bool ")
			}

			v.outputBuilder.WriteString(matchVarName)
			v.outputBuilder.WriteString(" = false;" + v.newline)
		}

		// Precomputed any-case-match (see above). Declared independently of the running match flag:
		// a non-trailing default needs it whether or not the switch has fallthroughs. Note this
		// evaluates every case label up front — a side-effecting label would reorder; Go
		// tagged-switch labels are near-universally constants.
		if anyMatchVarName != "" {
			parts := make([]string, 0, len(caseClauses))

			for ci, cc := range caseClauses {
				if cc.List == nil {
					continue
				}

				if matchIsIndex {
					parts = append(parts, fmt.Sprintf("(%s) ? %d", caseConds[ci], ci+1))
					caseConds[ci] = fmt.Sprintf("%s == %d", anyMatchVarName, ci+1)
					continue
				}

				condPart := caseConds[ci]

				if len(cc.List) > 1 || strings.Contains(condPart, " || ") {
					condPart = "(" + condPart + ")"
				}

				parts = append(parts, condPart)
			}

			if v.options.preferVarDecl {
				v.writeOutput("var ")
			} else if matchIsIndex {
				v.writeOutput("int ")
			} else {
				v.writeOutput("bool ")
			}

			v.outputBuilder.WriteString(anyMatchVarName)
			v.outputBuilder.WriteString(" = ")

			if matchIsIndex {
				v.outputBuilder.WriteString(strings.Join(append(parts, "0"), " : "))
			} else {
				v.outputBuilder.WriteString(strings.Join(parts, " || "))
			}

			v.outputBuilder.WriteString(";" + v.newline)
		}

		// A `default:` reached via fallthrough is emitted as a GUARDED `if (fallthrough || !match)` block
		// (below), whose condition C# cannot prove always executes — so if the switch is the last
		// statement of a value-returning function and every case is terminal, C# reports CS0161 ("not all
		// code paths return a value") even though the Go `default` makes it exhaustive. Track that form to
		// emit an (unreachable) trailing `return default;` after the if-chain — but ONLY when the switch
		// is genuinely terminal (allCasesTerminal below). A switch with a case that can fall OUT (a
		// `break`, or a body that neither returns nor falls through) is NOT terminal: reachable Go code
		// follows it, so a trailing `return default;` there would execute and wrongly return the zero value.
		guardedTerminalDefault := false
		allCasesTerminal := true

		// A LEADING/MIDDLE `default` with no fallthrough guard emits as a BARE BLOCK
		// (`{ /* default: */ … }`) rather than an `if`, so nothing follows it that an `else` could
		// attach to — `} else if (…)` after a plain block is CS8641 ("'else' cannot start a
		// statement"), which is why the chain is broken there in the first place (regexp/syntax
		// parseEscape leads with `default:`). Track it so the else-chaining below skips such a clause.
		prevClauseIsBareBlock := false

		// Write "if" statements for each case clause
		for i, caseClause := range caseClauses {
			v.writeAboveLabelComments(caseClause.Colon)
			v.writeOutput("")

			caseFallsThrough := false
			thisClauseIsBareBlock := false

			// Case falls through if the previous case clause has a fallthrough statement
			if i > 0 && caseHasFallthroughStmt[i-1] {
				caseFallsThrough = true
			}

			nextClauseIsDefault := i < len(caseClauses)-1 && (i == len(caseClauses)-2 || caseClauses[i+1].List == nil)

			// Dropping the `else` is only sound when EVERY preceding clause terminates — otherwise the
			// clause is no longer chained and runs after a preceding clause already ran. That is harmless
			// for a `case` (its condition cannot match a value an earlier case matched) but silently WRONG
			// for `default`, which has no condition and therefore always executes: os's (*Process).wait
			// emitted `if (s == WAIT_OBJECT_0) { do { break; } while (false); } else if (s == WAIT_FAILED)
			// { return … } { /* default: */ return errors.New("os: unexpected result from
			// WaitForSingleObject") }` — the success path fell straight into the error return, so EVERY
			// child-process wait failed. `lastStatementWasReturn` only reports the IMMEDIATELY preceding
			// clause (here the returning WAIT_FAILED case), missing the non-terminating `break` case before
			// it; allCasesTerminal is the accumulated check the trailing-return logic below already relies
			// on (see its note that the shallow flag is wrong for this purpose). Keeping the original
			// condition as one arm makes this strictly ADD an `else` where one was missing — never remove
			// one — so no already-correct emission changes. A preceding BARE-BLOCK default takes no
			// `else` at all (see prevClauseIsBareBlock).
			if i > 0 && !caseFallsThrough && !prevClauseIsBareBlock && (!v.lastStatementWasReturn || !allCasesTerminal) {
				v.outputBuilder.WriteString("else ")
			}

			// Handle default case
			if caseClause.List == nil {
				nonTrailing := i < len(caseClauses)-1

				if caseFallsThrough {
					// A TRAILING default may read the running flag: every case has been tested by the
					// time control reaches it. A NON-TRAILING one may not (see nonTrailingDefault
					// above) — it reads the precomputed predicate over EVERY case label instead, which
					// is what makes the arms below it reachable.
					guardVarName := matchVarName

					if nonTrailing {
						guardVarName = anyMatchVarName
					}

					noMatch := "!" + guardVarName

					if matchIsIndex {
						noMatch = anyMatchVarName + " == 0"
					}

					v.outputBuilder.WriteString(fmt.Sprintf("if (fallthrough || %s) { /* default: */", noMatch))

					// A default emitted in the guarded form leaves C# unable to prove the switch is
					// exhaustive (see guardedTerminalDefault above). A non-trailing one is followed by case
					// `if`s with no final `else`, so C# cannot prove it either.
					guardedTerminalDefault = true
				} else if nonTrailing {
					// A leading/middle default runs only when NO case matches (anyMatch is precomputed
					// above). This covers the clause that falls OUT into the next case (ascii85) and
					// equally the one that participates in no fallthrough at all — which used to emit a
					// BARE, unguarded block that ran every time (internal/bisect). Emitting an `if`
					// rather than a block also keeps the chain intact, so the next clause can take its
					// `else` (a plain block followed by `else if` is CS8641, which is why the reorder
					// above exists at all).
					if matchIsIndex {
						v.outputBuilder.WriteString(fmt.Sprintf("if (%s == 0) { /* default: */", anyMatchVarName))
					} else {
						v.outputBuilder.WriteString(fmt.Sprintf("if (!%s) { /* default: */", anyMatchVarName))
					}

					guardedTerminalDefault = true
				} else if hasFallthroughs {
					// A TRAILING default in a switch WITH fallthroughs must be guarded on !match. The
					// else-if chain is broken by the fallthrough-TARGET if-blocks (a case rendered
					// `if (fallthrough || !match && <labels>) {…}`), so a bare `else` here is the else of
					// that separate if and fires after a matched NON-fallthrough case — fmt's printValue
					// ran `unknownType` (→ reflect name resolution) right after formatting an int/slice
					// element. Guarding on !match makes the default run only when nothing matched
					// (equivalent to the bare else in a pure else-if chain, correct in the broken chain).
					// Like the fallthrough-reached default, this leaves C# unable to prove exhaustiveness.
					v.outputBuilder.WriteString(fmt.Sprintf("if (!%s) { /* default: */", matchVarName))
					guardedTerminalDefault = true
				} else {
					v.outputBuilder.WriteString("{ /* default: */")
					thisClauseIsBareBlock = true
				}
			} else {
				caseClauseCount := len(caseClause.List)

				v.outputBuilder.WriteString("if (")

				usePattenMatch := caseUsesPattern[i]
				guarded := caseFallsThrough || guardClauses && clauseNeedsMatchGuard(i, caseHasFallthroughStmt, leavesBeforeFalling)

				if caseFallsThrough {
					v.outputBuilder.WriteString("fallthrough || ")
				}

				if guarded && !matchIsIndex {
					v.outputBuilder.WriteString(fmt.Sprintf("!%s && ", matchVarName))

					if caseClauseCount > 1 || !usePattenMatch && tag == nil {
						v.outputBuilder.WriteRune('(')
					}
				}

				// Condition pre-rendered above (single convExpr per label).
				v.outputBuilder.WriteString(caseConds[i])

				if hasFallthroughs {
					// Only close the wrapping paren when it was actually opened above
					// (same guard as the matching '(' write). Otherwise a fallthrough
					// case with a single pattern-matched value emits an unbalanced ')'.
					if guarded && !matchIsIndex && (caseClauseCount > 1 || !usePattenMatch && tag == nil) {
						v.outputBuilder.WriteRune(')')
					}

					v.outputBuilder.WriteString(") {")

					if (!nextClauseIsDefault || defaultCaseFallsThrough || guardClauses && leavesBeforeFalling(i)) && matchFlagRead {
						v.outputBuilder.WriteRune(' ')
						v.outputBuilder.WriteString(matchVarName)
						v.outputBuilder.WriteString(" = true;")
					}
				} else {
					v.outputBuilder.WriteString(") {")
				}
			}

			v.indentLevel++

			// A Go `break` targeting this (now if-else) switch has no C# target — wrap the body in a
			// `do { … } while (false)` so the `break` exits the case. Only when such a break exists,
			// to avoid disturbing every other case.
			switchBreakWrap := caseBodyHasSwitchBreak(caseClause.Body)

			if switchBreakWrap {
				// Emit `do {` on its own properly-indented line. writeOutput prepends the indent then
				// the text, so the leading newline must be written raw first — otherwise `do {` glues
				// onto the preceding `) {` with the indent spaces between them (`) {        do {`).
				v.outputBuilder.WriteString(v.newline)
				v.writeOutput("do {")
				v.indentLevel++

				// The wrapper is a C# ITERATION statement, so a Go `continue` in this body meaning
				// "continue the enclosing loop" must not be emitted bare — C# would bind it to the
				// wrapper, which exits on its false condition and falls through past the switch,
				// silently discarding the continue (`break` was retargeted by the wrapper; `continue`
				// is its symmetric twin). Record the wrapper so visitBranchStmt emits `goto` to the
				// enclosing loop's end-of-body label instead (see wrappedContinueLoopLabel); a nested
				// real loop inside the case pushes its own entry, keeping ITS continues bare.
				v.continueTargetStack = append(v.continueTargetStack, &continueTargetEntry{isWrapper: true})
			}

			v.visitStatementList(caseClause.Body, caseClause.Colon)

			if switchBreakWrap {
				v.continueTargetStack = v.continueTargetStack[:len(v.continueTargetStack)-1]
			}

			// A case whose body can fall OUT of the switch — it wraps a switch-`break`, or it is neither a
			// Go terminating statement list (isTerminatingStmtList — a genuine spec check, so an
			// `if { return }` WITHOUT an `else` or a possibly-zero-trip loop is correctly NON-terminating)
			// nor a fallthrough — makes the switch non-terminal, so no trailing `return default;` may be
			// added (see guardedTerminalDefault). Using the shallow "last emitted line was a return" flag
			// here is WRONG: it false-positives on `if { return }` and lets a reachable `return default;`
			// silently return the zero value.
			if switchBreakWrap || !(isTerminatingStmtList(caseClause.Body, v.info) || caseHasFallthroughStmt[i]) {
				allCasesTerminal = false
			}

			// `fallthrough` must be the final non-empty statement in its clause (Go spec), so
			// "control reached the end of the body" IS "the fallthrough statement was reached" —
			// which is why the flag can be raised at the end rather than at the statement. But in a
			// break-wrapped case that only holds INSIDE the wrap: a Go `break` exits the SWITCH, so
			// it must skip the fallthrough entirely. Raising the flag after `} while (false);` makes
			// every break fall through instead — silently, and only in a case that has both, which is
			// how `time.Parse` lost RFC3339's `Z` arm (it consumes the Z, breaks, and then re-entered
			// the numeric-offset arm on the remaining text: `cannot parse "Z07:00"` where Go reports
			// `extra text: "07:00"`).
			if caseHasFallthroughStmt[i] && switchBreakWrap {
				// The wrap's closer below writes its own leading newline, so this one terminates the
				// last body statement's line and the assignment is left unterminated for it.
				v.outputBuilder.WriteString(v.newline)
				v.writeOutput("fallthrough = true;")
			}

			if switchBreakWrap {
				v.indentLevel--
				// Likewise close on its own indented line. A `"%s} while…"` format would emit the
				// indent BEFORE the newline (trailing whitespace on the prior line) and drop the
				// `} while (false);` to column 0; write the newline raw, then the indented text.
				v.outputBuilder.WriteString(v.newline)
				v.writeOutput("} while (false);")
			}

			v.outputBuilder.WriteString(v.newline)

			if caseHasFallthroughStmt[i] && !switchBreakWrap {
				v.writeOutputLn("fallthrough = true;")
			}

			v.indentLevel--
			v.writeOutputLn("}")

			prevClauseIsBareBlock = thisClauseIsBareBlock
		}

		// A trailing `default:` in the guarded (fallthrough) form is a runtime-conditional `if` that C#
		// cannot prove exhaustive, so a value-returning function ending in this switch fails CS0161 ("not
		// all code paths return a value") even though the Go `default` makes it exhaustive. Emit an
		// unreachable `return default;` — a guarded-terminal-default switch cannot be legally followed by
		// reachable Go code (the switch always returns/exits), so nothing else can run after it. Skip in
		// namedReturnDefer mode: there the body sits inside a `void` `func((defer, recover) => …)` wrapper,
		// so a value `return default;` is CS8030 — and the void wrapper needs no trailing return anyway.
		//
		// allCasesTerminal is conservative (a case ending in a `for` with no condition reads as falling out), so
		// the Go specification's own rule is asked too (isGoSpecTerminating, with the switch's label so a
		// `break Label` counts): a terminating switch can be followed by no reachable Go code either.
		if guardedTerminalDefault && (allCasesTerminal || isGoSpecTerminating(switchStmt, label)) && !v.namedReturnDeferMode && v.currentReturnSignature != nil && v.currentReturnSignature.Results().Len() > 0 {
			v.writeOutputLn("return default;")
		}
	} else if allConst && tag != nil {
		// Most simple scenario when all case values are constant, a common C# switch will suffice
		v.writeOutput("switch (")
		v.outputBuilder.WriteString(v.convExpr(tag, v.switchTagExprContexts(tag)))
		v.outputBuilder.WriteString(") {")
		v.outputBuilder.WriteString(v.newline)

		for i, caseClause := range caseClauses {
			if i > 0 {
				v.outputBuilder.WriteString(v.newline)
			}

			v.writeAboveLabelComments(caseClause.Colon)

			if caseClause.List == nil {
				v.writeOutput("default: {")
			} else {
				for i, expr := range caseClause.List {
					if i == 0 {
						v.writeOutput("case ")
					} else {
						v.outputBuilder.WriteString(" or ")
					}

					labelExpr := v.convExpr(expr, nil)

					if tagIsInterface {
						labelExpr = v.applyUntypedConstBoxCast(expr, labelExpr)
					}

					v.outputBuilder.WriteString(labelExpr)

					if i == len(caseClause.List)-1 {
						v.outputBuilder.WriteString(": {")
					}
				}
			}

			v.indentLevel++

			// visitStmt resets this per statement, but an EMPTY case body (a comment-only final
			// `case idle >= 0 && interval >= 0:` — net tcpsockopt_windows) never calls visitStmt,
			// so the flag would carry the PREVIOUS clause's terminal `return` at the SAME indent
			// and suppress the mandatory `break;` (CS8070 on a final case, CS0163 otherwise).
			v.lastStatementWasReturn = false

			v.visitStatementList(caseClause.Body, caseClause.Colon)

			v.outputBuilder.WriteString(v.newline)

			if !v.lastStatementWasReturn || v.lastReturnIndentLevel != v.indentLevel {
				v.writeOutputLn("break;")
			}

			v.indentLevel--
			v.writeOutput("}")
		}

		v.outputBuilder.WriteRune('}')
		v.outputBuilder.WriteString(v.newline)
	} else {
		// Most common scenario with expression switches
		v.writeOutput("switch (%s) {%s", TrueMarker, v.newline)

		for clauseIndex, caseClause := range caseClauses {
			if clauseIndex > 0 {
				v.outputBuilder.WriteString(v.newline)
			}

			v.writeAboveLabelComments(caseClause.Colon)

			if caseClause.List == nil {
				v.writeOutput("default: {")
			} else {
				// Use pattern match when all case list expressions are
				// use comparison operators and the same target
				caseClauseCount := len(caseClause.List)
				usePattenMatch := !namedTypes && !tagIsStaticReadonlyConst && v.canUsePatternMatch(caseClauseCount, caseClause, tag != nil)

				for i, expr := range caseClause.List {
					if i == 0 {
						v.writeOutput("case {} when ")
					} else {
						if usePattenMatch {
							v.outputBuilder.WriteString(" or ")
						} else {
							v.outputBuilder.WriteString(" || ")
						}
					}

					context := DefaultPatternMatchExprContext()

					if usePattenMatch {
						context.usePattenMatch = true
						context.declareIsExpr = i == 0
					} else if caseClauseCount > 1 {
						v.outputBuilder.WriteRune('(')
					}

					// A constant-TRUE case condition ahead of other clauses (`switch {
					// case true: … case cond: …}` — time parseStrictRFC3339 deliberately
					// disabling its strict checks) makes every LATER case provably
					// unreachable, which Go compiles as dead code but C# rejects (CS8120
					// ×3). Emit the golib `ᐧᐧ` marker (a static readonly bool the compiler
					// cannot fold) instead of the literal; a trailing constant-true clause
					// keeps the literal (nothing follows to be unreachable — no churn).
					caseIsFoldableTrue := false

					if clauseIndex < len(caseClauses)-1 {
						if tv, ok := v.info.Types[expr]; ok && tv.Value != nil && tv.Value.Kind() == constant.Bool && constant.BoolVal(tv.Value) {
							caseIsFoldableTrue = true
						}
					}

					if caseIsFoldableTrue {
						v.outputBuilder.WriteString(OpaqueTrueMarker)
					} else if labelType := v.info.TypeOf(expr); tag == nil && labelType != nil && types.IsInterface(labelType) {
						// A switch without a tag compares each label with true, which an interface equals when it
						// holds that bool: `switch i := any(true); { case i:`.
						v.outputBuilder.WriteString("AreEqual(" + v.caseLabelExpr(labelDecls, func() string { return v.convShortCircuitOperand(expr, nil) }) + ", true)")
					} else if usePattenMatch && caseClauseCount > 1 {
						v.outputBuilder.WriteString(v.caseLabelExpr(labelDecls, func() string { return v.convExpr(expr, []ExprContext{context}) }))
					} else {
						// A case condition runs only when the cases before it did not match, so a multi-value spread in
						// it sequences inside the condition, never ahead of the switch (convShortCircuitOperand). A lone
						// label in pattern form is one bool too, so a method value's receiver copy sequences the same way:
						// `case {} when (d is var dʗ1 && store(() => dʗ1.Get()) is 0):`.
						v.outputBuilder.WriteString(v.caseLabelExpr(labelDecls, func() string { return v.convShortCircuitOperand(expr, []ExprContext{context}) }))
					}

					if !usePattenMatch && caseClauseCount > 1 {
						v.outputBuilder.WriteRune(')')
					}

					if i == caseClauseCount-1 {
						v.outputBuilder.WriteString(": {")
					}
				}
			}

			v.indentLevel++

			// visitStmt resets this per statement, but an EMPTY case body (a comment-only final
			// `case idle >= 0 && interval >= 0:` — net tcpsockopt_windows) never calls visitStmt,
			// so the flag would carry the PREVIOUS clause's terminal `return` at the SAME indent
			// and suppress the mandatory `break;` (CS8070 on a final case, CS0163 otherwise).
			v.lastStatementWasReturn = false

			v.visitStatementList(caseClause.Body, caseClause.Colon)

			v.outputBuilder.WriteString(v.newline)

			if !v.lastStatementWasReturn || v.lastReturnIndentLevel != v.indentLevel {
				v.writeOutputLn("break;")
			}

			v.indentLevel--
			v.writeOutput("}")
		}

		v.outputBuilder.WriteRune('}')
		v.outputBuilder.WriteString(v.newline)
	}

	// Close any locally scoped declared variable sub-block
	if initBraced {
		v.indentLevel--
		v.writeOutputLn("}")
	}
}

// switchTagTempPrefix returns the temp-name prefix for a switch tag that is one plain identifier: its C# name with
// any `@` escape stripped (`os`, `string`, `ΔLock`), so the temp reads as the value it holds (`osᴛ1`). Any other
// tag returns "" and keeps the `exprᴛN` temp: a selector, call or index named after one segment would hide what was
// read.
func switchTagTempPrefix(tag ast.Expr, info *types.Info) string {
	ident, ok := ast.Unparen(tag).(*ast.Ident)

	if !ok || ident.Name == "_" {
		return ""
	}

	switch info.ObjectOf(ident).(type) {
	case *types.Var, *types.Const:
		return strings.TrimPrefix(getSanitizedIdentifier(ident.Name), "@")
	}

	return ""
}

// switchTagInPlace reports whether a switch tag can be read in every label test instead of through a temp. Go
// evaluates the tag once; reading the variable again in each test is the same value when nothing can write it
// between the first test and the last:
//   - the tag is a local variable or parameter of the function being converted (not a package variable or a field);
//   - its address is never taken, directly or by a pointer-method call, so no pointer reaches it;
//   - no func literal reads or writes it, so no closure or goroutine reaches it;
//   - no case label calls a function (a type conversion is not a call) or receives from a channel;
//   - in a switch with fallthrough, no clause body assigns it.
//
// A pattern switch tests its labels before any body runs. A fallthrough switch is a chain of standalone ifs, so a
// later label is tested after an earlier body has run, and a body that writes the tag would change a comparison Go
// made against the original value; such a switch keeps the temp.
func (v *Visitor) switchTagInPlace(tag ast.Expr, caseClauses []*ast.CaseClause, hasFallthroughs bool) bool {
	ident, ok := ast.Unparen(tag).(*ast.Ident)

	if !ok || v.currentFuncDecl == nil || v.currentFuncDecl.Body == nil {
		return false
	}

	local, ok := v.info.ObjectOf(ident).(*types.Var)

	if !ok || local.IsField() || local.Pkg() == nil || local.Parent() == nil || local.Parent() == local.Pkg().Scope() {
		return false
	}

	if v.objectAddressTaken(local, v.currentFuncDecl, false) || v.funcLiteralReaches(local, v.currentFuncDecl.Body) {
		return false
	}

	for _, clause := range caseClauses {
		for _, label := range clause.List {
			if v.exprCallsOrReceives(label) {
				return false
			}
		}

		if hasFallthroughs && v.stmtsAssign(local, clause.Body) {
			return false
		}
	}

	return true
}

// stmtsAssign reports whether any statement in stmts, at any depth, assigns local: an assignment, an increment or
// decrement, or a range clause that assigns its key or value.
func (v *Visitor) stmtsAssign(local *types.Var, stmts []ast.Stmt) bool {
	assigned := false

	isLocal := func(expr ast.Expr) bool {
		ident, ok := ast.Unparen(expr).(*ast.Ident)
		return ok && v.info.ObjectOf(ident) == local
	}

	for _, stmt := range stmts {
		ast.Inspect(stmt, func(node ast.Node) bool {
			switch x := node.(type) {
			case *ast.AssignStmt:
				assigned = assigned || slices.ContainsFunc(x.Lhs, isLocal)
			case *ast.IncDecStmt:
				assigned = assigned || isLocal(x.X)
			case *ast.RangeStmt:
				assigned = assigned || x.Tok == token.ASSIGN && (isLocal(x.Key) || x.Value != nil && isLocal(x.Value))
			}

			return !assigned
		})
	}

	return assigned
}

// funcLiteralReaches reports whether any func literal in body that does not itself declare local refers to it.
func (v *Visitor) funcLiteralReaches(local *types.Var, body ast.Node) bool {
	reached := false

	ast.Inspect(body, func(node ast.Node) bool {
		if reached {
			return false
		}

		funcLit, ok := node.(*ast.FuncLit)

		if !ok || (funcLit.Pos() <= local.Pos() && local.Pos() < funcLit.End()) {
			return true
		}

		ast.Inspect(funcLit.Body, func(inner ast.Node) bool {
			if ident, ok := inner.(*ast.Ident); ok && v.info.ObjectOf(ident) == local {
				reached = true
			}

			return !reached
		})

		return !reached
	})

	return reached
}

// exprCallsOrReceives reports whether expr contains a function call (a type conversion is not one), a receive, or a
// func literal.
func (v *Visitor) exprCallsOrReceives(expr ast.Expr) bool {
	found := false

	ast.Inspect(expr, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.CallExpr:
			if tv, ok := v.info.Types[x.Fun]; !ok || !tv.IsType() {
				found = true
			}
		case *ast.UnaryExpr:
			if x.Op == token.ARROW {
				found = true
			}
		case *ast.FuncLit:
			found = true
		}

		return !found
	})

	return found
}

// writeSwitchTagTemp declares the temp a switch evaluates its tag into once (`var exprᴛ1 = tag;`).
func (v *Visitor) writeSwitchTagTemp(tag ast.Expr, caseClauses []*ast.CaseClause, name string) {
	if v.options.preferVarDecl {
		v.writeOutput("var ")
	} else {
		exprType := convertToCSTypeName(v.getExpressionTypeName(tag, false))
		v.outputBuilder.WriteString(exprType)
		v.outputBuilder.WriteRune(' ')
	}

	v.outputBuilder.WriteString(name)
	v.outputBuilder.WriteString(" = ")
	v.outputBuilder.WriteString(v.switchTagString(tag, v.switchTagValue(tag, caseClauses)))
	v.outputBuilder.WriteString(";" + v.newline)
}

// switchTagValue renders the tag as the value the cases compare with. Go copies the tag before the first label runs, so an
// array, or a struct that holds one, is copied when a label holds a call, which can write the tag's elements.
func (v *Visitor) switchTagValue(tag ast.Expr, caseClauses []*ast.CaseClause) string {
	rendered := v.convExpr(tag, v.switchTagExprContexts(tag))

	for _, caseClause := range caseClauses {
		for _, label := range caseClause.List {
			if operandHoldsCall(v, label) {
				return v.cloneValueCopy(nil, tag, rendered)
			}
		}
	}

	return rendered
}

// switchTagString casts a tag that renders as a span (`switch "abc"[:n]`, `switch "abc"`) to @string. The cases compare
// the tag against their own labels, and `==` on two spans compares their addresses, not their bytes, so no case matched.
func (v *Visitor) switchTagString(tag ast.Expr, rendered string) string {
	if !exprRendersAsStringSpan(tag) || strings.HasPrefix(rendered, "(@string)") {
		return rendered
	}

	if _, isConcat := tag.(*ast.BinaryExpr); isConcat {
		rendered = fmt.Sprintf("(%s)", rendered)
	}

	return "(@string)" + rendered
}

// writePatternSwitch emits a tagged switch without fallthrough as a C# pattern switch (see
// visitSwitchStmtCore), clause for clause in Go's order. caseConds are the chain's conditions over
// varName: a pattern clause's `ᴛ is A or B` becomes `case A or B:`, any other `case var ᴛ when …:`.
// Over a string tag (overTemp), varName is the tag temp the caller declared, the switch governs on
// `ᐧ` and every clause is `case {} when …:`. Each body ends as the constant switch's do: a `break;`
// unless it ended in a return.
func (v *Visitor) writePatternSwitch(tag ast.Expr, caseClauses []*ast.CaseClause, caseConds []string, caseUsesPattern []bool, varName string, overTemp bool) {
	if overTemp {
		v.writeOutput("switch (%s) {", TrueMarker)
	} else {
		v.writeOutput("switch (")
		v.outputBuilder.WriteString(v.switchTagValue(tag, caseClauses))
		v.outputBuilder.WriteString(") {")
	}

	v.outputBuilder.WriteString(v.newline)

	for i, caseClause := range caseClauses {
		if i > 0 {
			v.outputBuilder.WriteString(v.newline)
		}

		v.writeAboveLabelComments(caseClause.Colon)
		v.writeOutput("")

		switch {
		case caseClause.List == nil:
			v.outputBuilder.WriteString("default: {")
		case overTemp:
			v.outputBuilder.WriteString("case {} when " + caseConds[i] + ": {")
		case caseUsesPattern[i]:
			v.outputBuilder.WriteString("case " + strings.TrimPrefix(caseConds[i], varName+" is ") + ": {")
		default:
			v.outputBuilder.WriteString("case var " + varName + " when " + caseConds[i] + ": {")
		}

		v.indentLevel++

		// As in the constant switch: an EMPTY body never calls visitStmt, so the flag would carry the
		// previous clause's `return` and suppress the mandatory `break;`.
		v.lastStatementWasReturn = false

		v.visitStatementList(caseClause.Body, caseClause.Colon)

		v.outputBuilder.WriteString(v.newline)

		if !v.lastStatementWasReturn || v.lastReturnIndentLevel != v.indentLevel {
			v.writeOutputLn("break;")
		}

		v.indentLevel--
		v.writeOutput("}")
	}

	v.outputBuilder.WriteRune('}')
	v.outputBuilder.WriteString(v.newline)
}

func (v *Visitor) containsUntypedExpr(expr ast.Expr) bool {
	// First check the type information directly
	if t := v.info.TypeOf(expr); t != nil {
		if basic, ok := t.Underlying().(*types.Basic); ok {
			isUntyped := basic.Info()&types.IsUntyped != 0
			if isUntyped {
				return true
			}
		}
	}

	// Handle identifiers specifically (including references to untyped constants)
	if ident, ok := expr.(*ast.Ident); ok {
		// Check if this identifier refers to a constant
		if obj := v.info.ObjectOf(ident); obj != nil {
			// Check if it's a constant
			if cnst, ok := obj.(*types.Const); ok {
				// Check if the constant has an untyped type
				if basic, ok := cnst.Type().(*types.Basic); ok {
					isUntyped := basic.Info()&types.IsUntyped != 0
					return isUntyped
				}
			}
		}

		// Also check type-and-value information
		if tv, ok := v.info.Types[ident]; ok {
			if tv.IsValue() && tv.Value != nil && tv.Type != nil {
				if basic, ok := tv.Type.Underlying().(*types.Basic); ok {
					isUntyped := basic.Info()&types.IsUntyped != 0
					return isUntyped
				}
			}
		}
	}

	// Recursive checking for compound expressions
	switch e := expr.(type) {
	case *ast.BinaryExpr:
		return v.containsUntypedExpr(e.X) || v.containsUntypedExpr(e.Y)
	case *ast.UnaryExpr:
		return v.containsUntypedExpr(e.X)
	case *ast.StarExpr:
		return v.containsUntypedExpr(e.X)
	case *ast.ParenExpr:
		return v.containsUntypedExpr(e.X)
	case *ast.SelectorExpr:
		return v.containsUntypedExpr(e.X)
	case *ast.IndexExpr:
		return v.containsUntypedExpr(e.X) || v.containsUntypedExpr(e.Index)
	case *ast.SliceExpr:
		untyped := v.containsUntypedExpr(e.X)

		if e.Low != nil {
			untyped = untyped || v.containsUntypedExpr(e.Low)
		}

		if e.High != nil {
			untyped = untyped || v.containsUntypedExpr(e.High)
		}

		if e.Max != nil {
			untyped = untyped || v.containsUntypedExpr(e.Max)
		}

		return untyped
	case *ast.CallExpr:
		return slices.ContainsFunc(e.Args, v.containsUntypedExpr)
	case *ast.CompositeLit:
		if e.Type != nil && v.containsUntypedExpr(e.Type) {
			return true
		}

		return slices.ContainsFunc(e.Elts, v.containsUntypedExpr)
	case *ast.KeyValueExpr:
		return v.containsUntypedExpr(e.Key) || v.containsUntypedExpr(e.Value)
	}

	return false
}

// labelBeyondCSharpConstant reports whether a constant label of Go type int or uint holds a value no C# nint or nuint
// CONSTANT holds: C# keeps one only inside the 32-bit range (nativeIntCastBeyond32Bit), so the label renders as an
// `unchecked((nint)…L)` conversion, which is neither a case label nor a constant pattern (CS0150). Such a label takes
// the `==` form, and under an interface tag AreEqual, which compares it as Go does.
func labelBeyondCSharpConstant(tv types.TypeAndValue) bool {
	if tv.Value == nil || tv.Type == nil {
		return false
	}

	basic, ok := tv.Type.Underlying().(*types.Basic)

	if !ok {
		return false
	}

	switch basic.Kind() {
	case types.Int:
		return nativeIntCastBeyond32Bit("nint", tv.Value)
	case types.Uint:
		return nativeIntCastBeyond32Bit("nuint", tv.Value)
	}

	return false
}

// compoundLabelHasNoCSharpConstant reports whether a constant case label built from operators holds a step C# does
// not evaluate at compile time, so the label is neither a `case` label nor a constant pattern (CS9135) and takes the
// `==` form. Two steps are known: a conversion of a Go constant that C# declares `static readonly` rather than
// `const` (`case uint64(math.MaxUint64) - 1:`, an untyped or defined-type constant; isCSharpConstObject), which the
// untyped screen does not reach because the conversion gives the operand a type; and a bitwise complement at Go type
// int or uint (`case ^int(0):`), which C# leaves to run time for nint and nuint. A label that is a single name or
// literal is screened by its own rules and is not a compound label.
func (v *Visitor) compoundLabelHasNoCSharpConstant(label ast.Expr) bool {
	var hasStep func(expr ast.Expr, underConversion bool) bool

	hasStep = func(expr ast.Expr, underConversion bool) bool {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			return hasStep(e.X, underConversion)
		case *ast.BinaryExpr:
			return hasStep(e.X, underConversion) || hasStep(e.Y, underConversion)
		case *ast.UnaryExpr:
			// A complement over integer literals alone (`case ^0:`) renders as int32 arithmetic, which C# folds.
			if e.Op == token.XOR && !constExprIsIntLiteralArithmetic(e.X) {
				if basic, ok := v.getType(e, true).(*types.Basic); ok && (basic.Kind() == types.Int || basic.Kind() == types.Uint) {
					return true
				}
			}

			return hasStep(e.X, underConversion)
		case *ast.CallExpr:
			if tv, ok := v.info.Types[e.Fun]; ok && tv.IsType() && len(e.Args) == 1 {
				return hasStep(e.Args[0], true)
			}
		case *ast.Ident:
			return underConversion && v.isStaticReadonlyConstObject(v.info.ObjectOf(e))
		case *ast.SelectorExpr:
			// Another package's untyped constant needs no conversion around it: containsUntypedExpr reads a name's
			// declaration, and of a selector only the type the label gave it.
			return v.isStaticReadonlyConstObject(v.info.ObjectOf(e.Sel))
		}

		return false
	}

	switch label.(type) {
	case *ast.ParenExpr, *ast.BinaryExpr, *ast.UnaryExpr:
		return hasStep(label, false)
	}

	return false
}

// isStaticReadonlyConstObject reports whether obj is a declared Go constant that C# holds as `static readonly`
// (isCSharpConstObject is false for it). The predeclared `true`, `false` and `iota` are C# literals, not declarations.
func (v *Visitor) isStaticReadonlyConstObject(obj types.Object) bool {
	constObj, ok := obj.(*types.Const)

	return ok && constObj.Parent() != types.Universe && !v.isCSharpConstObject(obj)
}

func (v *Visitor) canUsePatternMatch(caseClauseCount int, caseClause *ast.CaseClause, inferExprTarget bool) bool {
	usePattenMatch := true

	// Verify that all expressions are not untyped (do not pattern match with implicitly type conversions)
	if slices.ContainsFunc(caseClause.List, v.containsUntypedExpr) {
		return false
	}

	// A multi-value spread in a label (`case f(g()) == 4:`) is sequenced inside the condition, ahead of the call that
	// takes it (convShortCircuitOperand), which only the `==` form renders: the constant pattern (`f(g()) is 4`) would
	// pass g's results to f as one argument.
	if len(v.spreadSources(caseClause.List)) > 0 {
		return false
	}

	if inferExprTarget {
		// Verify that all expressions are non-call values
		for _, expr := range caseClause.List {
			if !v.isNonCallValue(expr) {
				usePattenMatch = false
				break
			}

			// A C# constant pattern (`tag is Y`) requires Y to be a compile-time constant. An
			// identifier/selector case label that resolves to a const emitted as `static readonly`
			// (untyped/named/cross-package, e.g. `goarch.PtrSize`) or to a plain variable is not, so
			// the `is` form is invalid (CS9135/CS0150). An INDEX-expression label (`case Typ[UntypedNil]:`
			// — an index into a package-level array var, go/types operand.go) is never a constant either,
			// and in pattern position C# parses `Typ[UntypedNil]` as an array TYPE (CS0246/CS0270). Fall
			// back to `==` equality for all of these. (Computed literal expressions like `a + b` remain
			// valid constant patterns and are left untouched.)
			switch expr.(type) {
			case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr:
				if !v.isCSharpConstantExpr(expr) {
					usePattenMatch = false
				}
			}

			// A uintptr-typed label — even a plain literal, which adopts the tag's type in context
			// (`exprᴛ1 is 4` under a uintptr tag) — can never be a constant pattern: uintptr is a
			// golib STRUCT (CS9135). Fall back to `==` (the struct's operator).
			//
			// A POINTER-typed label is the same case one type over, and it is NOT covered by the
			// syntactic screen above: that switch lists Ident/Selector/Index, so an ADDRESS-OF label
			// (`case &inProgress:` — 1.24 runtime/type.go's GC-mask sentinel) fell through it and
			// emitted `exprᴛ1 is ᏑinProgress`, a constant pattern over a runtime value: CS9135 at the
			// pattern operand, while the `case nil` arm ONE LINE DOWN already spelled `== default`.
			// The sibling screen that forces the whole switch to the if/else form (see the allConst
			// block) does list UnaryExpr, which is why the chain existed at all and only its operator
			// was wrong. Screening by TYPE rather than by expression kind keeps the two lists from
			// diverging again: no pointer value is a C# compile-time constant, whatever syntax names
			// it. `==` is also the RIGHT operator — on `ж<T>` it is pointer identity (ReferenceEquals
			// or equal order tokens), which is exactly what Go's `p == &inProgress` compares.
			// A label that is not a GO constant at all can never be a C# constant pattern. An ARRAY composite literal
			// (`case [2]byte{0xFF, 0xFE}:` under a [2]byte tag, tsc's internal/vfs/internal decodeBytes; TS readiness
			// C30) slipped every screen here: it is a non-call value, not an identifier, selector or index, and
			// neither a pointer nor a uintptr, so it emitted `case new byte[]{0xFF, 0xFE}.array():` (CS9135). The
			// `==` form is Go's comparison: array<T>'s operator compares element-wise, and the clauses keep Go's
			// order. `nil` is the one non-constant label a pattern spells (`is null`), and it is left alone.
			if tv, ok := v.info.Types[expr]; ok && tv.Value == nil && !tv.IsNil() {
				usePattenMatch = false
			}

			// A label typed as a TYPE PARAMETER is never a C# constant either, even when Go calls it one: under a
			// `~string` tag the constant `"off"` meets T through golib's StringToType<T>, a call (CS0150 as a pattern).
			if tv, ok := v.info.Types[expr]; ok && tv.Type != nil {
				if _, isTypeParam := types.Unalias(tv.Type).(*types.TypeParam); isTypeParam {
					usePattenMatch = false
				}
			}

			if tv, ok := v.info.Types[expr]; ok && tv.Type != nil {
				if _, isPointer := tv.Type.Underlying().(*types.Pointer); isPointer || switchLabelHasNoCSharpConstant(tv.Type) {
					usePattenMatch = false
				}

				// An int or uint label beyond the 32-bit range is no constant pattern (labelBeyondCSharpConstant):
				// `case 0x80000000:` under an `any` tag emitted `case unchecked((nint)0x80000000L):` (CS0150).
				if labelBeyondCSharpConstant(tv) {
					usePattenMatch = false
				}
			}

			// A compound label C# does not fold is no constant pattern (compoundLabelHasNoCSharpConstant).
			if v.compoundLabelHasNoCSharpConstant(expr) {
				usePattenMatch = false
			}

			if !usePattenMatch {
				break
			}

			// A compound (binary) case label under a TAGGED switch cannot use the `is` form:
			// convBinaryExpr's pattern arm renders comparison OPERANDS (`X is <op> Y`), yielding
			// `tag is X is <op> Y` — never valid — and a runtime label is no constant pattern
			// anyway (CS0150). Fall back to `==` equality for the clause.
			if _, ok := expr.(*ast.BinaryExpr); ok {
				usePattenMatch = false
				break
			}
		}

		return usePattenMatch
	}

	if caseClauseCount > 0 {
		var firstExpr string

		for i, expr := range caseClause.List {
			// Check if expression uses comparison operators
			binaryExpr, ok := expr.(*ast.BinaryExpr)

			if !ok {
				usePattenMatch = false
				break
			}

			if !isComparisonOperator(binaryExpr.Op) {
				usePattenMatch = false
				break
			}

			// Check for bitwise operations in the left operand
			if containsBitwiseOperation(binaryExpr.X) {
				usePattenMatch = false
				break
			}

			// Make sure no rhs expression targets are call expressions
			if !v.isNonCallValue(binaryExpr.Y) {
				usePattenMatch = false
				break
			}

			// A relational/constant pattern (`x is <op> Y`) requires Y to be a C# compile-time
			// constant. A variable (`case x == y`, y a parameter) or a const emitted as
			// `static readonly` (untyped/named/cross-package) makes the pattern invalid (CS9135);
			// fall back to a `when` guard for those.
			if !v.isCSharpConstantExpr(binaryExpr.Y) {
				usePattenMatch = false
				break
			}

			// A constant compared with a TYPE PARAMETER meets it through a golib call (`t == "a"` with T ~string reads
			// `builtin.StringToType<T>("a")`, `v == 5` reads `builtin.ConvertToType<T>(5)`), which is no C# constant
			// (CS0150 in `t is …`). Go typed the constant as T, so the type to test is the operand's.
			if tv, ok := v.info.Types[binaryExpr.Y]; ok && tv.Type != nil {
				if _, isTypeParam := types.Unalias(tv.Type).(*types.TypeParam); isTypeParam {
					usePattenMatch = false
					break
				}
			}

			// A comparison of uintptr or complex operands has no C# constant to put in a pattern either: `beta == 0`
			// over a complex128 beta (gonum's blas/gonum level3cmplx128.go) emitted `beta is 0D` (CS9135). The `when`
			// guard keeps the operator form, `beta == 0D`, as for the tagged labels above.
			if switchLabelHasNoCSharpConstant(v.info.TypeOf(binaryExpr.X)) {
				usePattenMatch = false
				break
			}

			// The pattern reads its operand once for all the labels, `next() is > 3 or < 0`, and Go evaluates the operand of
			// each label it tests: `case next() > 3, next() < 0:` calls next again where the first label does not hold.
			if caseClauseCount > 1 && operandHoldsCall(v, binaryExpr.X) {
				usePattenMatch = false
				break
			}

			// Check if all lhs expression targets are the same
			if i == 0 {
				firstExpr = v.convExpr(binaryExpr.X, nil)
			} else if firstExpr != v.convExpr(binaryExpr.X, nil) {
				usePattenMatch = false
				break
			}
		}
	} else {
		usePattenMatch = false
	}

	return usePattenMatch
}

// switchLabelHasNoCSharpConstant reports whether a switch label or comparison operand of type t can never be a C#
// compile-time constant, so it takes no constant pattern (`x is 0`) and no constant case label (`case 0:`): CS9135.
// Two kinds of Go basic type are structs in C#: uintptr (golib/uintptr.cs) and the complex types, complex128
// (System.Numerics.Complex) and complex64, untyped complex constants included. A defined type over one of them has
// the same underlying type and is refused with it.
func switchLabelHasNoCSharpConstant(t types.Type) bool {
	if t == nil {
		return false
	}

	basic, ok := t.Underlying().(*types.Basic)

	return ok && (basic.Kind() == types.Uintptr || basic.Info()&types.IsComplex != 0)
}

// containsBitwiseOperation reports whether expr performs a bitwise operation anywhere inside it,
// looking through parentheses.
//
// A C# relational pattern (`x is > 3`) accepts only a simple subject, so `case x&mask == 0` cannot
// become one — the `x&mask` subject would have to be evaluated first. The switch emitter uses this
// to fall back to a `when` guard for those arms.
func containsBitwiseOperation(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BinaryExpr:
		return isBitwiseOperator(e.Op) ||
			containsBitwiseOperation(e.X) ||
			containsBitwiseOperation(e.Y)
	case *ast.ParenExpr:
		return containsBitwiseOperation(e.X)
	default:
		return false
	}
}

// isBitwiseOperator reports whether op is one of Go's bit-manipulation operators, including the
// shifts and Go's `&^` (AND NOT), which C# spells as `& ~`.
func isBitwiseOperator(op token.Token) bool {
	return op == token.AND || op == token.OR || op == token.XOR ||
		op == token.SHL || op == token.SHR || op == token.AND_NOT
}

// switchTagExprContexts returns the contexts the switch TAG is converted under.
//
// A tag is an OPERAND OF A COMPARISON — the lowered if/else chain compares it against every case
// label — so it takes the same pointer context convBinaryExpr gives a comparison operand, and for
// the same reason. A pointer-typed parameter that has been ref-lowered is shadowed in its own body
// by `ref var x = ref Ꮡx.DerefOrNull()`, so an identifier read WITHOUT the pointer context renders
// the POINTEE. Under the nil context this used to pass, the tag of 1.24 runtime/lock_spinbit.go's
// `switch l { case &sched.lock: }` — *mutex against *mutex in Go — emitted the dereferenced VALUE
// and compared it against a pointer: CS0019 at the comparison.
//
// The quieter half is why this is not merely a compile defect. On a `case nil:` arm the same tag
// emits `exprᴛ1 == default`, which compares the POINTEE against its ZERO VALUE and COMPILES — a
// nil test that silently answers "is the pointee zero". A shape that reads as a wrong answer rather
// than as an error, and the reason the fix is not scoped to the arms that fail to build.
//
// The predicate is convBinaryExpr's, TRANSCRIBED rather than paraphrased so the two cannot drift:
// pointer or erased pointer core, excluding an interface tag (which already holds the box) and
// unsafe.Pointer (whose pointer arm renders `.Value`, the raw uintptr, and NullReferences on a nil
// one — the sync/atomic TestLoadPointer family). A non-pointer tag gets the default context, so
// every other switch in the corpus is untouched.
func (v *Visitor) switchTagExprContexts(tag ast.Expr) []ExprContext {
	identContext := DefaultIdentContext()
	basicLitContext := DefaultBasicLitContext()

	if tag != nil {
		tagType := v.info.TypeOf(tag)
		tagIsInterface, _ := isInterface(tagType)

		identContext.isPointer = (isPointer(tagType) || v.typeIsErasedPointerCore(tagType)) &&
			!tagIsInterface && !isUnsafePointer(tagType)
	}

	return []ExprContext{identContext, basicLitContext}
}

// caseLabelExpr renders a case label with decls open to the capture declarations of a func literal in it.
func (v *Visitor) caseLabelExpr(decls *strings.Builder, render func() string) string {
	saved := v.caseLabelDecls
	v.caseLabelDecls = decls
	defer func() { v.caseLabelDecls = saved }()

	return render()
}

// takeCaseLabelDecls moves the capture declarations of a func literal in a case label ahead of the switch, and returns
// those that stay where the literal is written: all of them outside a label.
func (v *Visitor) takeCaseLabelDecls(decls string) string {
	if v.caseLabelDecls == nil {
		return decls
	}

	v.caseLabelDecls.WriteString(strings.TrimRight(decls, " \r\n"))

	return ""
}

// caseLabelAsEqualityOperand is a tagged switch's rendered case label as the right operand of `tag == label`. Go
// compares the tag with the whole label, so a label that is itself a comparison, a logical expression or a bitwise
// one (`case a && b:`, `case x == y:`, `case m | n:`) is one operand; in C# each of those operators binds as loosely
// as `==` or more loosely, and `ᴛ == a && b` would read as `(ᴛ == a) && b`. Such a label is parenthesized. A label
// with no such operator outside its own brackets stays as written (the emitter spaces every binary operator).
func caseLabelAsEqualityOperand(label string) string {
	if hasTopLevelToken(label, " == ", " != ", " & ", " ^ ", " | ", " && ", " || ", " ?? ", " ? ") {
		return "(" + label + ")"
	}

	return label
}

// isUntypedConstant reports whether expr is a constant written with untyped constants alone, `switch magic`: it is emitted
// as golib's untyped wrapper, though go/types gives a switch tag its default type.
func (v *Visitor) isUntypedConstant(expr ast.Expr) bool {
	return v.info.Types[expr].Value != nil && v.onlyUntypedConstants(expr)
}

// switchTagForInterfaceLabel gives the tag as the left operand of an AreEqual where the tag is concrete and the label is
// an interface (`switch f { case zero:` with `var zero Value`, goja's builtin_function.go), or "" for any other pair. Go
// compares them as `f == zero` does: by the interface's dynamic type and value. No C# `==` takes the pair (CS0019), and
// a pointer tag takes the treatment that comparison gives it (convBinaryExpr).
func (v *Visitor) switchTagForInterfaceLabel(tag, label ast.Expr, tagName string) string {
	tagType, labelType := v.getType(tag, false), v.getType(label, false)

	if tagType == nil || labelType == nil {
		return ""
	}

	// A type parameter is concrete here: Go compares its value, not the constraint it is written with.
	if !types.IsInterface(labelType) || typeIsTypeParam(labelType) || types.IsInterface(tagType) && !typeIsTypeParam(tagType) {
		return ""
	}

	tagName = v.applyUntypedConstBoxCast(tag, tagName)

	if comparesAsTypedNil(tagType) {
		tagName = v.boxPointerIntoEmptyInterface(labelType, tag, tagName)
	}

	return tagName
}

// switchLabelsExclude reports whether no two clauses of the switch can match at once: its labels are constants, or nil, of a
// tag. Go refuses the same constant twice.
func switchLabelsExclude(tag ast.Expr, clauses []*ast.CaseClause, info *types.Info) bool {
	if tag == nil {
		return false
	}

	for _, clause := range clauses {
		for _, label := range clause.List {
			if tv := info.Types[label]; tv.Value == nil && !tv.IsNil() {
				return false
			}
		}
	}

	return true
}

// clauseNeedsMatchGuard reports whether clause i, which no fallthrough reaches, may be tested although an earlier clause
// matched. Its `else` leads up to the target of the last fallthrough above it, whose `if` stands by itself: the clauses that
// fall into that target enter it, unless one leaves by a `break` first, and any clause before those does not.
func clauseNeedsMatchGuard(i int, fallsThrough []bool, leavesBeforeFalling func(int) bool) bool {
	for target := i - 1; target > 0; target-- {
		if !fallsThrough[target-1] {
			continue
		}

		for source := target - 1; source >= 0; source-- {
			if !fallsThrough[source] || leavesBeforeFalling(source) {
				return true
			}
		}

		return false
	}

	return false
}
