// positionMapOperations.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/base64"
	"encoding/binary"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/ritchiecarroll/hashset"
	"golang.org/x/mod/module"
)

// The POSITION MAP is how a converted program answers `runtime.Caller` — and every traceback built
// on it — with the GO position its C# position was converted from, rather than with the converted
// C# position alone.
//
// It is ONE record per converted file — an `[assembly: GoPositionMap]` attribute carrying both
// halves of a position, the Go file's identity and the C#-line → Go-line table — emitted into the
// package's INFO file rather than into the converted source, so the converted source keeps reading
// like Go. One record cannot supply half a position, and that is the design's central constraint — the coordinator ruling of
// 2026-08-21 makes the pair INDIVISIBLE, because a Go file paired with a C# line
// (`log/log_test.go:69`) is a position in NEITHER tree. One record cannot supply half a position:
// a frame either has one, and reports a Go position that exists, or has none, and reports the
// honest converted `.cs` position exactly as it did before this map existed. Nothing anywhere
// composes a file from one source and a line from another.
//
// Falling out of that: a whole-file hand-own ([module: GoManualConversion]) is never re-emitted, so
// it carries no record and reports its `.cs` position — which is the honest answer, since its C#
// was written rather than converted and no line of it corresponds to a line of Go. The rule needs
// no special case; it is the absence of a record.
//
// WHY A SENTINEL RATHER THAN A LINE COUNT. The emitted line a statement lands on is not knowable
// while the statement is being emitted: visitBlockStmt swaps in a fresh builder for a nested block
// and splices it back later, hoisted declarations are spliced AHEAD of the statement that produced
// them, and the using directives and type aliases are markers resolved only once the whole file has
// been visited. So the walk writes an invisible sentinel carrying the Go LINE into the text itself,
// where every one of those movements carries it along, and finalizePositionMap reads the finished
// text once — the only point at which C# line numbers exist at all — then strips the sentinels.
//
// ⚠ THE SENTINEL IS INVISIBLE IN THE EMITTED TEXT, NOT IN THE CONVERTER'S OWN READS OF IT. A
// sentinel costs nothing to any consumer of the finished file, but the converter itself inspects
// emitted text in places — a captured block is read back as a string and rewritten before it lands
// (popBlockAppend's callers) — and those reads see it. Measured: convFuncLit decides whether a
// single-return literal collapses to an expression-bodied lambda by testing that nothing but the
// block's opening brace precedes the `return`, and an un-stripped sentinel made that test fail for
// EVERY such literal in the corpus — 110 files emitted a block body instead. Nothing was wrong with
// the map; the text simply was not neutral.
//
// So: any site that INSPECTS or REWRITES captured block text must read it through
// stripPositionSentinels; any site that merely appends it must not, or the position is lost. The
// standing guard is the corpus itself — a seeded reconvert must leave every converted source
// byte-identical, the records living in the info files alone, and the behavioral goldens pin the
// collapsed form directly — so a future non-neutral site shows up as drift, not as a wrong line.
//
// Design note: docs/phase4/DESIGN-position-map.md.

// positionMapRecords collects this package's emitted records, keyed by the package-info file each
// one belongs in. The key is the info file of the COMPILATION that compiles the mapped source,
// because an assembly attribute is only visible to its own assembly: production sources answer
// through package_info.cs, and each test variant through its own test-info anchor. Reset per
// package by resetPackageState.
var positionMapRecords = map[string][]string{}

// claimPositionMapTarget takes ownership of one target key for the conversion about to write it,
// clearing whatever a previous same-process conversion left there (the recompile-model fallback
// reconverts a variant's files into the same target, and without the claim each record would appear
// twice). Returns the target so the claim can sit inline in an options assignment.
func claimPositionMapTarget(target string) string {
	packageLock.Lock()
	delete(positionMapRecords, target)
	delete(boundedGoRecords, target)
	packageLock.Unlock()

	return target
}

// PositionSentinel delimits an in-text Go-line sentinel: SENTINEL <decimal Go line> SENTINEL, or
// SENTINEL <decimal Go line> ; <call payload> SENTINEL for a statement whose calls sit on later lines
// (writePositionSentinelCalls). NUL is the one byte that cannot occur in emitted C#, because the Go
// compiler disallows it in source text, so a sentinel can never collide with converted content — and a
// sentinel that somehow survived stripping would be a hard compile error rather than silent corruption.
const PositionSentinel = "\x00"

// ThunkSentinelMark is the content of a THUNK sentinel, SENTINEL 0 SENTINEL, written where a go/defer
// thunk's body begins (thunkBodySentinel). It is decimal like a statement sentinel's, so every site that reads
// emitted text treats it as one does, yet it can never be a statement's: Go lines start at 1. A letter would
// read as an IDENTIFIER to the text tests that ask whether a body names a local (measured: a `w` mark made
// archive/zip's AddFS emit its receiver's `ref var w` deref alias).
const ThunkSentinelMark = "0"

// thunkBodySentinel marks the start of a go/defer THUNK's body: the lambda the converter wraps a go or
// defer call in (`defer(() => where("x"), ref ᒐ)`). Go compiles such a call into a deferwrap/gowrap closure
// marked as a wrapper, and its tracebacks elide that frame; the runtime elides the thunk the same way,
// recognising its method by the body's (line, column), which is the lambda's first sequence point. The
// marked site lands in the file's GoPositionMap record (encodeThunkSites), not in the converted source.
// Write it immediately after the thunk's `=> `, and only for a thunk: a Go func literal is a frame of its own.
func (v *Visitor) thunkBodySentinel() string {
	if v.fset == nil {
		return ""
	}

	return PositionSentinel + ThunkSentinelMark + PositionSentinel
}

// ClosureSentinelMark is the content of a DEFERRED-CLOSURE sentinel, SENTINEL 000 SENTINEL. Decimal like the thunk's,
// for the same reason, and never a statement's Go line.
const ClosureSentinelMark = "000"

// markDeferredClosureBody marks the lambda body of a Go func literal handed straight to defer, so its file's
// GoPositionMap record lists it (encodeThunkSites over the closure sites; runtime's isRecordedDeferredClosure). A
// panic such a closure raises is first caught by the deferring function's GoFrame.Run, exactly as one a converter thunk
// raises; Go prints the closure's frame and elides the thunk, and the record is what tells the two apart at run time.
// The runtime matches the lambda's FIRST SEQUENCE POINT, which a Debug build puts at a block body's `{` and a Release
// build at its first statement, so a block body is marked at both; a collapsed body is an expression, the same in both.
func (v *Visitor) markDeferredClosureBody(body string) string {
	if v.fset == nil {
		return body
	}

	sentinel := PositionSentinel + ClosureSentinelMark + PositionSentinel

	if !strings.HasPrefix(body, "{") {
		return sentinel + body
	}

	if statement := firstStatementOffset(body); statement > 0 {
		return sentinel + body[:statement] + sentinel + body[statement:]
	}

	return sentinel + body
}

// firstStatementOffset finds where a block's first statement starts: the first line after the block's `{` that holds
// code, past its indentation and any sentinel ahead of it, or 0 when the block holds none (`{ }`). A blank line, or one
// that opens with a comment, holds no sequence point and is passed over.
func firstStatementOffset(block string) int {
	line := strings.Index(block, "\n")

	for line >= 0 && line+1 < len(block) {
		at := line + 1

		for {
			for at < len(block) && (block[at] == ' ' || block[at] == '\t') {
				at++
			}

			if !strings.HasPrefix(block[at:], PositionSentinel) {
				break
			}

			end := strings.Index(block[at+1:], PositionSentinel)

			if end < 0 {
				return 0
			}

			at += end + 2
		}

		rest := block[at:]

		switch {
		case strings.HasPrefix(rest, "}"):
			return 0
		case rest == "" || rest[0] == '\r' || rest[0] == '\n' || strings.HasPrefix(rest, "//") || strings.HasPrefix(rest, "/*"):
			next := strings.Index(rest, "\n")

			if next < 0 {
				return 0
			}

			line = at + next
			continue
		}

		return at
	}

	return 0
}

// thunkSite is one marked thunk body: its 1-based emitted C# line and 1-based UTF-16 column, the units a
// portable PDB's sequence point counts in.
type thunkSite struct {
	csLine int
	column int
}

// positionEntry is one mapped line: the emitted C# line, the Go line it was emitted for, and the
// statement's later-line call payload when it has one (see writePositionSentinelCalls).
type positionEntry struct {
	csLine int
	goLine int
	calls  string
}

// writePositionSentinel records that what is emitted next came from goPos. Called at the points
// that HAVE a Go position and can hold a frame — every statement (visitStmt) and every function
// declaration (visitFuncDecl).
func (v *Visitor) writePositionSentinel(goPos token.Pos) {
	v.writePositionSentinelCalls(goPos)
}

// writePositionSentinelCalls is writePositionSentinel for a construct whose calls can sit on LATER
// lines than its own: a statement, a package var's initializer. Go answers a call's caller with the
// line of the call's own `(`; the converted frame's line is its statement's sequence point, which C#
// writes once per statement, so the map's statement line is all a frame inside one has. The sentinel
// therefore carries, after the Go line, one entry per call of `roots` whose `(` sits on a later line:
// enough for the runtime to tell which call of the statement a frame is suspended in, and answer that
// call's line (laterLineCallPayload has the entry shape).
func (v *Visitor) writePositionSentinelCalls(goPos token.Pos, roots ...ast.Node) {
	if !goPos.IsValid() || v.fset == nil {
		return
	}

	line := v.fset.Position(goPos).Line

	if line <= 0 {
		return
	}

	content := strconv.Itoa(line)

	if payload := v.laterLineCallPayload(line, roots...); payload != "" {
		content += ";" + payload
	}

	v.outputBuilder.WriteString(PositionSentinel + content + PositionSentinel)
}

// laterLineCallPayload answers the entries for the calls under roots whose `(` is on a later Go line
// than stmtLine, comma-joined, or "" when there are none or the statement cannot be described.
//
// An entry is `name/ordinal/total/delta`: the callee's Go name (the C# name the IL call names, less the
// converter's `@`/`Δ` decoration, which the runtime strips too; `Invoke` for a call of a func VALUE,
// since that is a delegate invocation); the call's ordinal among the statement's calls to that name and
// the total of them, both in EVALUATION order (a call's arguments before the call: post-order), which
// is the order of the IL call instructions; and the call's Go line less stmtLine. The runtime finds the
// frame's call instruction, counts its same-name calls in the statement's IL, and answers the entry
// whose ordinal AND total match. The total is the check: a statement the emission splits or hoists
// counts differently in its IL than here, and then nothing matches and the frame keeps the
// statement's line, today's answer, rather than another call's.
//
// Calls inside a function literal are not the statement's (the literal's statements carry their own
// sentinels). A conversion and a builtin are not calls a frame can be suspended in, so they are not
// counted. An immediately invoked literal (`func() { … }()`) is counted as `Invoke`: the converted call
// invokes the delegate its lambda becomes, and Go answers the literal's caller with the line of its
// `}(`, which is the call's own `(`.
func (v *Visitor) laterLineCallPayload(stmtLine int, roots ...ast.Node) string {
	if len(roots) == 0 || v.info == nil {
		return ""
	}

	type countedCall struct {
		name string
		line int
	}

	var calls []countedCall
	describable := true

	for _, root := range roots {
		if root == nil {
			continue
		}

		var visit func(node ast.Node)

		visit = func(node ast.Node) {
			ast.Inspect(node, func(n ast.Node) bool {
				if !describable {
					return false
				}

				switch n := n.(type) {
				case *ast.FuncLit:
					return false
				case *ast.CallExpr:
					// Post-order: the callee expression and the arguments are evaluated first.
					visit(n.Fun)

					for _, arg := range n.Args {
						visit(arg)
					}

					name, counted, ok := v.laterLineCallName(n)

					if !ok {
						describable = false
					} else if counted {
						calls = append(calls, countedCall{name: name, line: v.fset.Position(n.Lparen).Line})
					}

					return false
				}

				return true
			})
		}

		visit(root)
	}

	if !describable {
		return ""
	}

	totals := map[string]int{}

	for _, call := range calls {
		totals[call.name]++
	}

	seen := map[string]int{}
	var entries []string

	for _, call := range calls {
		seen[call.name]++

		if call.line > stmtLine {
			entries = append(entries, call.name+"/"+strconv.Itoa(seen[call.name])+"/"+strconv.Itoa(totals[call.name])+"/"+strconv.Itoa(call.line-stmtLine))
		}
	}

	return strings.Join(entries, ",")
}

// sentinelCallRoots answers the parts of a statement whose calls belong to the statement's own
// sentinel (writePositionSentinelCalls): the whole of a simple statement, the header of an `if` or
// `switch` with no init clause. Nothing for any other statement: a block's statements carry their own
// sentinels; a `for` header's clauses are separate sequence points; `go` and `defer` run their call
// elsewhere; and a statement the emission splits into several (an init clause, a var block of more than
// one name) would key its later calls to the wrong C# statement.
func sentinelCallRoots(stmt ast.Stmt) []ast.Node {
	switch stmt := stmt.(type) {
	case *ast.ExprStmt, *ast.AssignStmt, *ast.ReturnStmt, *ast.SendStmt, *ast.IncDecStmt:
		return []ast.Node{stmt}
	case *ast.DeclStmt:
		if decl, ok := stmt.Decl.(*ast.GenDecl); ok && decl.Tok == token.VAR && len(decl.Specs) == 1 {
			if spec, ok := decl.Specs[0].(*ast.ValueSpec); ok && len(spec.Names) == 1 {
				return []ast.Node{spec}
			}
		}
	case *ast.IfStmt:
		if stmt.Init == nil {
			return []ast.Node{stmt.Cond}
		}
	case *ast.SwitchStmt:
		if stmt.Init == nil && stmt.Tag != nil {
			return []ast.Node{stmt.Tag}
		}
	}

	return nil
}

// specValueCallRoots answers the initializer of a package var spec's name at index, whose C# is that
// name's own field initializer (or init method), when the spec pairs each name with one value; nothing
// for a spec whose names share a multi-value call.
func specValueCallRoots(spec *ast.ValueSpec, index int) []ast.Node {
	if len(spec.Values) != len(spec.Names) || index < 0 || index >= len(spec.Values) {
		return nil
	}

	return []ast.Node{spec.Values[index]}
}

// laterLineCallName answers the name a call is counted under (see laterLineCallPayload), whether it is
// counted at all, and false when the call cannot be described.
func (v *Visitor) laterLineCallName(call *ast.CallExpr) (name string, counted bool, ok bool) {
	if tv, found := v.info.Types[call.Fun]; found && tv.IsType() {
		return "", false, true
	}

	fun := ast.Unparen(call.Fun)

	switch generic := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(generic.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(generic.X)
	}

	var obj types.Object

	switch fun := fun.(type) {
	case *ast.Ident:
		obj = v.info.Uses[fun]
	case *ast.SelectorExpr:
		if selection := v.info.Selections[fun]; selection != nil {
			obj = selection.Obj()
		} else {
			obj = v.info.Uses[fun.Sel]
		}
	}

	switch obj := obj.(type) {
	case *types.Builtin:
		return "", false, true
	case *types.Func:
		return obj.Name(), true, true
	}

	// A func-typed variable, field or parameter, an immediately invoked literal (`func() { … }()`), or any
	// other expression yielding a func value: a delegate, invoked through Invoke, whose call the per-call
	// table counts like any other.
	return "Invoke", true, true
}

// positionSentinelText is writePositionSentinel's text, for an emission built as a string before it is
// written (goFrameTail). "" when goPos has no line.
func (v *Visitor) positionSentinelText(goPos token.Pos) string {
	if !goPos.IsValid() || v.fset == nil {
		return ""
	}

	line := v.fset.Position(goPos).Line

	if line <= 0 {
		return ""
	}

	return PositionSentinel + strconv.Itoa(line) + PositionSentinel
}

// deferEpilogueEndPos is the Go position the frame-form epilogue (`finally { ᒐ.Run(); }`) is marked
// with: the function's closing brace when its body CAN FALL OFF THE END, and NoPos otherwise. Go
// reports a deferred call's caller at the line of the exit that ran it: the closing brace when the
// function falls off the end (deferreturn), and the `return` statement's own line at an explicit return
// (measured, go1.24.13). Every exit shares the one epilogue, so the brace marks it only where falling off
// is possible. A body ending in a terminating statement keeps the epilogue's inherited marker, the last
// statement's line, which is its final exit's line.
//
// STATED RESIDUALS: an EARLY return in a function that can also fall off the end reports the brace, where
// Go reports that return's line. And the epilogue line is only what an OPTIMIZED frame reports: under
// tiered compilation a frame whose return address is inside the `finally` funclet reports IL offset 0,
// so a deferred call's caller reads its function's first line whatever this marker says (measured, .NET
// 10.0.12; TC=0 maps the finally line).
func deferEpilogueEndPos(body *ast.BlockStmt) token.Pos {
	if body == nil || isGoSpecTerminatingList(body.List, "") {
		return token.NoPos
	}

	return body.Rbrace
}

// isGoSpecTerminating is the Go specification's "terminating statement", as go/types checks it (its
// isTerminating is unexported). isTerminatingStmt (visitSwitchStmt.go) is deliberately CONSERVATIVE for
// its own use: it reports every for/switch/select as not terminating. Whether a body can fall off its end
// needs the exact rule: a `for` with no condition and no break, a switch or type switch with a default
// whose every clause terminates or falls through and none breaks out, and a select whose every clause
// terminates and none breaks out. label names the enclosing labeled statement, if any.
func isGoSpecTerminating(s ast.Stmt, label string) bool {
	switch s := s.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return s.Tok == token.GOTO || s.Tok == token.FALLTHROUGH
	case *ast.ExprStmt:
		// A call to the predeclared panic. A declaration shadowing it is not resolved here; a false
		// "terminating" only keeps the epilogue's inherited marker.
		if call, ok := ast.Unparen(s.X).(*ast.CallExpr); ok {
			if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "panic" {
				return true
			}
		}
	case *ast.BlockStmt:
		return isGoSpecTerminatingList(s.List, "")
	case *ast.IfStmt:
		return s.Else != nil && isGoSpecTerminating(s.Body, "") && isGoSpecTerminating(s.Else, "")
	case *ast.LabeledStmt:
		return isGoSpecTerminating(s.Stmt, s.Label.Name)
	case *ast.ForStmt:
		return s.Cond == nil && !hasBreak(s.Body, label, true)
	case *ast.SwitchStmt:
		return isGoSpecTerminatingSwitch(s.Body, label)
	case *ast.TypeSwitchStmt:
		return isGoSpecTerminatingSwitch(s.Body, label)
	case *ast.SelectStmt:
		for _, clause := range s.Body.List {
			cc := clause.(*ast.CommClause)

			if !isGoSpecTerminatingList(cc.Body, "") || hasBreakList(cc.Body, label, true) {
				return false
			}
		}

		return true
	}

	return false
}

func isGoSpecTerminatingList(list []ast.Stmt, label string) bool {
	// Trailing empty statements are permitted.
	for i := len(list) - 1; i >= 0; i-- {
		if _, empty := list[i].(*ast.EmptyStmt); !empty {
			return isGoSpecTerminating(list[i], label)
		}
	}

	return false
}

func isGoSpecTerminatingSwitch(body *ast.BlockStmt, label string) bool {
	hasDefault := false

	for _, clause := range body.List {
		cc := clause.(*ast.CaseClause)

		if cc.List == nil {
			hasDefault = true
		}

		if !isGoSpecTerminatingList(cc.Body, "") || hasBreakList(cc.Body, label, true) {
			return false
		}
	}

	return hasDefault
}

// hasBreak reports whether s holds a break that leaves the statement labeled label (or, when implicit,
// the innermost enclosing for/switch/select), not looking into function literals.
func hasBreak(s ast.Stmt, label string, implicit bool) bool {
	switch s := s.(type) {
	case *ast.BranchStmt:
		if s.Tok == token.BREAK {
			if s.Label == nil {
				return implicit
			}

			return s.Label.Name == label
		}
	case *ast.LabeledStmt:
		return hasBreak(s.Stmt, label, implicit)
	case *ast.BlockStmt:
		return hasBreakList(s.List, label, implicit)
	case *ast.IfStmt:
		return hasBreak(s.Body, label, implicit) || (s.Else != nil && hasBreak(s.Else, label, implicit))
	case *ast.CaseClause:
		return hasBreakList(s.Body, label, implicit)
	case *ast.CommClause:
		return hasBreakList(s.Body, label, implicit)
	case *ast.SwitchStmt:
		return label != "" && hasBreak(s.Body, label, false)
	case *ast.TypeSwitchStmt:
		return label != "" && hasBreak(s.Body, label, false)
	case *ast.SelectStmt:
		return label != "" && hasBreak(s.Body, label, false)
	case *ast.ForStmt:
		return label != "" && hasBreak(s.Body, label, false)
	case *ast.RangeStmt:
		return label != "" && hasBreak(s.Body, label, false)
	}

	return false
}

func hasBreakList(list []ast.Stmt, label string, implicit bool) bool {
	for _, s := range list {
		if hasBreak(s, label, implicit) {
			return true
		}
	}

	return false
}

// finalizePositionMap turns the sentinels the walk left in the finished file text into this file's
// position-map record, and strips them. Called once per emitted file, after every marker
// substitution, with the path the file is about to be written to.
//
// The record does NOT stay in the file. It is collected here and emitted into the package's info
// file (writeGoSourcePositionMaps), because a per-file assembly attribute is visible plumbing in
// exactly the surface go2cs promises to keep reading like Go, and package_info.cs is where every
// other assembly-level record family already lives. The relocation is semantics-free: the record
// shape is unchanged, so the file/line pair stays INDIVISIBLE as a property of the record rather
// than of its declaring file, and an assembly attribute answers the same wherever it is declared.
func (v *Visitor) finalizePositionMap(outputFileName string) {
	text := v.outputBuilder.String()

	if !strings.Contains(text, PositionSentinel) {
		return
	}

	stripped, entries, thunks, bounded, closures := extractPositionAndThunkSentinels(text)
	bounded = assignBoundedGoOrdinals(stripped, bounded)

	v.outputBuilder.Reset()
	v.outputBuilder.WriteString(stripped)

	// A hand-own's .cs.auto review sibling: strip the sentinels (the sibling is written to disk
	// and read by people) but record NOTHING. The compiled file at that path is the HAND-OWN,
	// whose C# was written rather than converted -- a record keyed to it with the auto
	// conversion's table would map lines of a file that does not contain them, the exact
	// fabrication the ruling forbids. Under the old in-file placement this was structurally
	// impossible (the record lived in the never-compiled sibling); the centralized section has
	// to say it.
	if v.manualConversion {
		return
	}

	target := strings.TrimSpace(v.options.positionMapTarget)

	if target == "" {
		// No info file owns this emission — a single-FILE conversion (`go2cs x.go x.cs`) writes no
		// package info at all. Stated rather than silently skipped: such a file carries no record,
		// so its frames report the converted .cs position, exactly as a hand-own's do.
		return
	}

	// The FUNCTION-LITERAL half rides the same record, as an optional fourth argument emitted
	// only when the file declares literals — a three-argument record stays exactly what it was,
	// and an older artifact without the argument simply answers the runtime's fallback derivation.
	//
	// The METHOD-VALUE half is the optional fifth argument, the PER-CALL half the optional sixth, the
	// THUNK half the optional seventh and the DEFERRED-CLOSURE half the optional eighth, so a file that
	// records a later one passes an empty string for each earlier one it lacks; a file that records none
	// keeps exactly the record it had.
	optional := []string{
		encodeFuncLitNames(v.funcLitEntries),
		encodeMethodValueNames(v.methodValueEntries),
		encodePositionCalls(entries),
		encodeThunkSites(thunks),
		encodeThunkSites(closures),
		v.encodeKeptRangeBodies(),
	}

	for len(optional) > 0 && optional[len(optional)-1] == "" {
		optional = optional[:len(optional)-1]
	}

	funcLits := ""

	for _, encoded := range optional {
		funcLits += ", " + csharpStringLiteral(encoded)
	}

	record := "[assembly: " + globalQualifyRooted("go.GoPositionMap") + "(" +
		csharpStringLiteral(v.goSourceIdentity(outputFileName)) + ", " +
		csharpStringLiteral(positionMapCsName(outputFileName)) + ", " +
		csharpStringLiteral(encodePositionTable(entries)) + funcLits + ")]"

	packageLock.Lock()
	positionMapRecords[target] = append(positionMapRecords[target], record)
	packageLock.Unlock()

	// The bounded go statements this file holds (goroutineStackRecords.go), recorded in the same compilation's info file.
	recordBoundedGoSites(target, positionMapCsName(outputFileName), bounded)
}

// goSourcePositionMapsProseLines returns the <GoSourcePositionMaps> section's explanatory comment.
// Like every emitted-artifact comment it states what the section holds and the constraint that shape
// serves, and nothing about how it came to be that way. package_info-template.txt carries the same
// lines for a file created from scratch; the two must agree.
func goSourcePositionMapsProseLines() []string {
	return []string{
		"// Go source positions are recorded here, one `GoPositionMap` attribute per converted",
		"// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it",
		"// can name the GO file and line a frame was converted from rather than the emitted C# one.",
		"// Each record carries the Go file's identity and an encoded C#-line to Go-line table",
		"// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,",
		"// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.",
	}
}

// positionMapSectionLines renders the delimited section for one info file: the opening tag, the
// records, the closing tag. Always emitted, even when the compilation converted nothing, so the
// section's absence never has to be told apart from its emptiness.
//
// existing carries the section lines already in the file. Under a merging write they are KEPT for
// any source file this conversion did not re-record — the -tests flow seeds package_test_info.cs
// from the production package_info.cs, and under the recompile model that seed is the only route
// the production records have into the test assembly (productionCSFiles excludes package_info.cs
// from its compile items). A record this conversion DID produce replaces its predecessor by csFile
// key, so a stale table can never shadow a fresh one.
//
// bare says whether the info file carries `using go;`: every record, fresh or kept, is then spelled
// as rootAttributeName gives it, so the section never mixes spellings.
func positionMapSectionLines(infoFileName string, existing []string, mergeExisting bool, bare bool) []string {
	packageLock.Lock()
	records := append([]string(nil), positionMapRecords[infoFileName]...)
	packageLock.Unlock()

	if mergeExisting {
		recorded := hashset.HashSet[string]{}

		for _, record := range records {
			recorded.Add(positionMapRecordKey(record))
		}

		for _, line := range existing {
			trimmed := strings.TrimSpace(line)

			if strings.HasPrefix(trimmed, "[assembly:") && !recorded.Contains(positionMapRecordKey(trimmed)) {
				records = append(records, trimmed)
			}
		}
	}

	for i, record := range records {
		records[i] = respellRootAttribute(record, "GoPositionMap", bare)
	}

	// The converter visits a package's files in directory order but the records are appended as each
	// file finishes; sorting makes the emitted block reproducible regardless.
	sort.Strings(records)

	lines := make([]string, 0, len(records)+2)
	lines = append(lines, "// <GoSourcePositionMaps>")
	lines = append(lines, records...)
	lines = append(lines, "// </GoSourcePositionMaps>")

	return lines
}

// positionMapRecordKey is the csFile argument — the record's identity for merge dedup, since one
// emitted file has exactly one record in its compilation.
func positionMapRecordKey(record string) string {
	// The record is [assembly: …GoPositionMap("<goFile>", "<csFile>", "<table>")] and none of the
	// three strings can contain a quote (csharpStringLiteral escapes; the inputs cannot anyway),
	// so the quoted fields split cleanly.
	parts := strings.Split(record, "\"")

	if len(parts) >= 4 {
		return parts[3]
	}

	return record
}

// positionMapCsName is the emitted file's own name, the key the runtime matches a frame's PDB file
// name against. The `.cs.auto` review sibling of a hand-own is named for the `.cs` it reviews, so
// its record reads as the hand-own's would — the sibling is never compiled, so nothing binds it.
func positionMapCsName(outputFileName string) string {
	return filepath.Base(outputFileName)
}

// extractPositionSentinels walks the finished text ONCE, binding each sentinel to the emitted line
// of the construct it marks, and removing it.
//
// WHICH LINE a sentinel marks is not the line it sits on. A statement is emitted as "newline,
// indent, text", so the sentinel written immediately before that emission lands at the END of the
// PRECEDING line — the line its own construct has not started yet. The rule that reads this
// correctly is positional rather than syntactic: a sentinel with content still to come on its own
// line marks THAT line (a `for`/`if`/`switch` init clause, emitted mid-header), and a sentinel with
// nothing after it marks the line that follows. Measured before the rule existed, every statement
// in the corpus bound one construct too early — a function's first statement was swallowed by the
// signature line and every later statement inherited its successor's Go line.
//
// The FIRST binding of an emitted line wins, and bindings only ever advance, so the table stays
// strictly ascending in the C# line — which is what gives the runtime's predecessor search its
// meaning. On a `for` header that means the `for` statement itself wins over its own init clause,
// which is the frame Go reports. A later mark on the same line from the same Go line still gives the
// entry its per-call payload when the first carried none (an `if` and the init emitted onto its line).
// Line boundaries are counted by splitting on bare LF, never on the caller's own newline
// convention: the converter emits CRLF everywhere EXCEPT inside a multi-line string literal,
// where it preserves the Go source's bare LF verbatim (autocrlf gotcha, CLAUDE.md) — so a
// \r\n-only split undercounts every physical line inside such a literal, and every statement
// after it binds to a Go line far too late. Splitting on "\n" alone counts every line a text
// editor or the .NET PDB would, whether or not it carries a trailing "\r"; that "\r", where
// present, simply rides along as ordinary trailing content in the split piece — the "ownLine"
// check below already treats it as whitespace (strings.TrimSpace trims '\r'), and rejoining on
// "\n" reproduces it verbatim, so no separate strip/re-add step is needed for round-trip fidelity.
func extractPositionSentinels(text string) (string, []positionEntry) {
	stripped, entries, _, _, _ := extractPositionAndThunkSentinels(text)
	return stripped, entries
}

// extractPositionAndThunkSentinels is extractPositionSentinels that also answers the thunk sites the text
// marks (thunkBodySentinel), the bounded goǃ invocations (boundedGoSentinel) and the deferred closures' bodies
// (markDeferredClosureBody), in emitted order: each at the line it sits on and the column of the text that
// follows it once every sentinel is stripped.
func extractPositionAndThunkSentinels(text string) (string, []positionEntry, []thunkSite, []boundedGoSite, []thunkSite) {
	lines := strings.Split(text, "\n")
	entries := make([]positionEntry, 0, len(lines))
	var thunks []thunkSite
	var bounded []boundedGoSite
	var closures []thunkSite
	bound := 0

	for index, line := range lines {
		if !strings.Contains(line, PositionSentinel) {
			continue
		}

		var rebuilt strings.Builder
		var marks []positionMark

		remainder := line

		for {
			open := strings.Index(remainder, PositionSentinel)

			if open < 0 {
				break
			}

			end := strings.Index(remainder[open+1:], PositionSentinel)

			if end < 0 {
				break
			}

			end += open + 1
			lineText, calls, _ := strings.Cut(remainder[open+1:end], ";")
			goLine, err := strconv.Atoi(lineText)

			rebuilt.WriteString(remainder[:open])
			remainder = remainder[end+1:]

			if lineText == ThunkSentinelMark {
				thunks = append(thunks, thunkSite{csLine: index + 1, column: len(utf16.Encode([]rune(rebuilt.String()))) + 1})
				continue
			}

			if lineText == BoundedGoSentinelMark {
				bounded = append(bounded, boundedGoSite{csLine: index + 1, column: len(utf16.Encode([]rune(rebuilt.String()))) + 1})
				continue
			}

			if lineText == ClosureSentinelMark {
				closures = append(closures, thunkSite{csLine: index + 1, column: len(utf16.Encode([]rune(rebuilt.String()))) + 1})
				continue
			}

			if err == nil {
				marks = append(marks, positionMark{
					goLine:  goLine,
					ownLine: strings.TrimSpace(stripPositionSentinels(remainder)) != "",
					calls:   calls,
				})
			}
		}

		rebuilt.WriteString(remainder)
		lines[index] = rebuilt.String()

		for _, mark := range marks {
			// index is 0-based; the emitted line is index+1, and the line after it index+2.
			csLine := index + 1

			if !mark.ownLine {
				csLine++
			}

			if csLine > len(lines) {
				continue
			}

			if csLine <= bound {
				// The line's first binding stands, but a later-line call payload it lacks is kept: an init
				// emitted onto its `if`'s line (`init; if (cond) {`) follows the if's own mark, which carries
				// none, and its calls key to this line as the init's sequence point does. Only from the same
				// Go line, whose deltas the payload counts from.
				if last := len(entries) - 1; last >= 0 && entries[last].csLine == csLine &&
					entries[last].goLine == mark.goLine && entries[last].calls == "" {
					entries[last].calls = mark.calls
				}

				continue
			}

			bound = csLine
			entries = append(entries, positionEntry{csLine: csLine, goLine: mark.goLine, calls: mark.calls})
		}
	}

	return strings.Join(lines, "\n"), entries, thunks, bounded, closures
}

// encodeThunkSites renders the THUNK half of a record: one `<line>:<column>` per marked thunk body, comma-joined
// in emitted order, or "" when the file has none (see thunkBodySentinel).
func encodeThunkSites(sites []thunkSite) string {
	encoded := make([]string, len(sites))

	for i, site := range sites {
		encoded[i] = strconv.Itoa(site.csLine) + ":" + strconv.Itoa(site.column)
	}

	return strings.Join(encoded, ",")
}

// positionMark is one sentinel read off a line: the Go line it carries, whether the construct it
// marks starts on that same emitted line or on the next one, and its later-line call payload.
type positionMark struct {
	goLine  int
	ownLine bool
	calls   string
}

// encodePositionCalls renders the PER-CALL table: one `<csLine>=<entries>` group per mapped line whose
// statement has calls on later Go lines, semicolon-joined in ascending C# line order, the entries as
// laterLineCallPayload wrote them. Keyed by the C# line the statement's sequence point starts on, which
// is the line a frame inside it reports; "" when no statement of the file has one.
func encodePositionCalls(entries []positionEntry) string {
	var groups []string

	for _, entry := range entries {
		if entry.calls != "" {
			groups = append(groups, strconv.Itoa(entry.csLine)+"="+entry.calls)
		}
	}

	return strings.Join(groups, ";")
}

// stripPositionSentinels removes any remaining sentinel pairs from a line fragment, so the test for
// "is there real content after this sentinel" sees the emitted text rather than a later sentinel.
func stripPositionSentinels(fragment string) string {
	for {
		open := strings.Index(fragment, PositionSentinel)

		if open < 0 {
			return fragment
		}

		end := strings.Index(fragment[open+1:], PositionSentinel)

		if end < 0 {
			return fragment
		}

		fragment = fragment[:open] + fragment[open+end+2:]
	}
}

// returnedWithSentinels is the text after the first `return ` of a block's text, its sentinels kept: what convFuncLit's collapse
// makes of a literal whose one statement is a return. The sentinels before that `return ` are the statement's own.
func returnedWithSentinels(block string) string {
	const keyword = "return "

	for at := 0; at < len(block); {
		if strings.HasPrefix(block[at:], PositionSentinel) {
			end := strings.Index(block[at+len(PositionSentinel):], PositionSentinel)

			if end < 0 {
				break
			}

			at += end + 2*len(PositionSentinel)
			continue
		}

		if strings.HasPrefix(block[at:], keyword) {
			return block[at+len(keyword):]
		}

		at++
	}

	return ""
}

// encodePositionTable renders the map as Base64 over a delta stream — one record per mapped line,
// in ascending C# line order.
//
// A byte with the high bit set packs a whole record: bits 6-4 are ΔcsLine-1 and bits 3-0 are the
// zig-zag ΔgoLine, which covers the overwhelmingly common step (the next C# line for the next Go
// line) in ONE byte. A 0x00 byte introduces the extended form for anything wider: an unsigned varint
// ΔcsLine-1 followed by an unsigned varint zig-zag ΔgoLine. No other byte value below 0x80 is ever
// produced, so a decoder can reject a corrupt stream rather than mis-read it.
func encodePositionTable(entries []positionEntry) string {
	buffer := make([]byte, 0, len(entries)+len(entries)/4)
	previousCs, previousGo := 0, 0

	for _, entry := range entries {
		// Two statements can share an emitted line (an init clause); the first already recorded it.
		if entry.csLine <= previousCs {
			continue
		}

		advance := uint64(entry.csLine - previousCs - 1)
		delta := int64(entry.goLine - previousGo)
		zigzag := uint64(delta<<1) ^ uint64(delta>>63)

		previousCs, previousGo = entry.csLine, entry.goLine

		if advance <= 7 && zigzag <= 15 {
			buffer = append(buffer, byte(0x80|(advance<<4)|zigzag))
			continue
		}

		buffer = append(buffer, 0x00)
		buffer = binary.AppendUvarint(buffer, advance)
		buffer = binary.AppendUvarint(buffer, zigzag)
	}

	return base64.StdEncoding.EncodeToString(buffer)
}

// ----------------------------------------------------------------------------------------------
// The FUNCTION-LITERAL name map: the ordinal half of caller attribution, recorded the same way
// the file half is (coordinator ruling, 2026-08-29 — DESIGN-position-map.md §8's dated amendment).
//
// Go names an anonymous function literal `Outer.funcN` — a per-enclosing-function counter over
// that function's DIRECT literals, in source order, starting at 1 — and a literal nested inside
// another appends its own per-parent counter (`Outer.funcN.M`), each nesting level one more dotted
// segment (cmd/compile's ClosureName: every function, named or literal, owns a Closgen counter).
// Measured against go1.23.12 rather than reasoned about (with inlining disabled, since gc renames
// a closure whose enclosing function is inlined and go2cs performs no inlining):
//
//     two siblings                    -> main.siblings.func1, main.siblings.func2
//     nested, then a later sibling    -> main.nested.func1, main.nested.func1.1, main.nested.func2
//     three levels                    -> main.deep.func1, main.deep.func1.1, main.deep.func1.1.1
//     siblings inside one literal     -> main.nestedSiblings.func1.1, main.nestedSiblings.func1.2
//
// Roslyn's compiler-generated lambda name (`<Outer>b__X_Y`) carries a closure-GROUP index plus a
// per-group index that matches Go's counter only by coincidence, which is why the runtime reads
// the RECORD (managed_impl.cs goFrameName) and falls back to the old Roslyn-derived ordinal only
// when no record exists. The record is keyed in GO line space — the literal's source-line span —
// because the frame's Go line already comes from this same record's line table, so both halves of
// the answer are conversion-time facts and nothing is derived from Roslyn's numbering.
//
// Package-level literals (a `var x = func() { … }` initializer) are NOT recorded here: cmd/compile
// numbers those `init.funcN` with one package counter in initialization order (types.Info.InitOrder),
// which is not a per-file source fact. Their names, like every literal's, ride the literal's own
// [GoFunc] attribute (funcLitGoNames.go), which the runtime reads before this record.
// ----------------------------------------------------------------------------------------------

// funcLitEntry is one function literal's recorded name: the Go source lines it spans, and the
// dotted counter suffix Go names it with (`1` -> Outer.func1, `1.2` -> Outer.func1.2).
type funcLitEntry struct {
	startLine int
	endLine   int
	suffix    string
}

// collectFuncLitNames records the name suffix and source-line span of every function literal
// declared inside funcDecl, in this file's entry list. Called once per function declaration at
// visit time (visitFuncDecl); the walk is over the AST alone, so the counter cannot be perturbed
// by how — or how many times — an expression is later converted.
func (v *Visitor) collectFuncLitNames(funcDecl *ast.FuncDecl) {
	if funcDecl == nil || funcDecl.Body == nil || v.fset == nil {
		return
	}

	v.appendFuncLitNames(funcDecl.Body, "")
}

// appendFuncLitNames numbers root's DIRECT function literals in source order — a nested literal
// belongs to its parent's walk, not this one — and recurses into each with its dotted suffix as
// the new prefix, which is exactly cmd/compile's per-function Closgen counter.
func (v *Visitor) appendFuncLitNames(root ast.Node, prefix string) {
	counter := 0

	ast.Inspect(root, func(node ast.Node) bool {
		lit, ok := node.(*ast.FuncLit)

		if !ok || node == root {
			return true
		}

		counter++
		suffix := strconv.Itoa(counter)

		if prefix != "" {
			suffix = prefix + "." + suffix
		}

		v.funcLitEntries = append(v.funcLitEntries, funcLitEntry{
			startLine: v.fset.Position(lit.Pos()).Line,
			endLine:   v.fset.Position(lit.End()).Line,
			suffix:    suffix,
		})

		v.appendFuncLitNames(lit, suffix)

		return false // the recursion above owns this literal's children
	})
}

// encodeKeptRangeBodies records, for each range-over-func loop of this file kept on the coroutine, the Go lines of
// its body and the body's Go name: `<startLine>-<endLine>:<name>[:<holder>]` entries, semicolon-joined. The body runs
// in the method that holds the loop, so the runtime names a frame of that method on those lines by the record. A
// body that starts on its `for` line is left out: that line is also the enclosing function's call of the iterator.
func (v *Visitor) encodeKeptRangeBodies() string {
	if v.astFile == nil || v.fset == nil {
		return ""
	}

	var parts []string

	packageLock.Lock()
	defer packageLock.Unlock()

	ast.Inspect(v.astFile, func(node ast.Node) bool {
		rangeStmt, ok := node.(*ast.RangeStmt)

		if !ok {
			return true
		}

		body, ok := packageKeptRangeBodies[rangeStmt]

		if !ok || len(rangeStmt.Body.List) == 0 {
			return true
		}

		start := v.fset.Position(rangeStmt.Body.List[0].Pos()).Line
		end := v.fset.Position(rangeStmt.Body.List[len(rangeStmt.Body.List)-1].End()).Line

		if start <= v.fset.Position(rangeStmt.For).Line {
			return true
		}

		part := strconv.Itoa(start) + "-" + strconv.Itoa(end) + ":" + body.name

		if body.holder != "" {
			part += ":" + body.holder
		}

		parts = append(parts, part)

		return true
	})

	return strings.Join(parts, ";")
}

// methodValueEntry is one value-receiver method value's recorded name: the Go line it is taken on, and
// the `pkg.Recv.Method` Go names its autogenerated `-fm` wrapper by.
type methodValueEntry struct {
	line int
	name string
}

// collectMethodValueNames records every value-receiver METHOD VALUE (`t.M`, not called) inside
// funcDecl, nested literals included. The converter emits one as a lambda over a copy of the receiver,
// and the runtime names that lambda `<name>-fm` (and hides its frame) when the frame's Go line carries
// an entry and the lambda's single call targets the method. Go spells the wrapper by the method's
// DECLARING receiver -- a promoted method value `s.M` of an embedded E is `main.E.M-fm`, a generic
// receiver `main.G[...].V-fm` (measured on go1.24.13) -- in its package, `main` for a main package.
// A pointer-receiver or interface method value binds the method itself, which the runtime already
// names, and is not recorded. Like the literal names, an AST and types fact recorded at visit time.
func (v *Visitor) collectMethodValueNames(funcDecl *ast.FuncDecl) {
	if funcDecl == nil || funcDecl.Body == nil || v.fset == nil || v.info == nil {
		return
	}

	called := map[ast.Expr]bool{}

	ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			called[ast.Unparen(call.Fun)] = true
		}
		return true
	})

	ast.Inspect(funcDecl.Body, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)

		if !ok || called[sel] {
			return true
		}

		selection, ok := v.info.Selections[sel]

		if !ok || selection.Kind() != types.MethodVal {
			return true
		}

		method, ok := selection.Obj().(*types.Func)

		if !ok {
			return true
		}

		recv := method.Type().(*types.Signature).Recv()

		if recv == nil || types.IsInterface(recv.Type().Underlying()) {
			return true
		}

		if _, pointer := types.Unalias(recv.Type()).(*types.Pointer); pointer {
			return true
		}

		named, ok := types.Unalias(recv.Type()).(*types.Named)

		if !ok || method.Pkg() == nil {
			return true
		}

		receiver := named.Obj().Name()

		if named.TypeParams().Len() > 0 || named.TypeArgs().Len() > 0 {
			receiver += "[...]"
		}

		pkgName := method.Pkg().Path()

		if method.Pkg().Name() == "main" {
			pkgName = "main"
		}

		v.methodValueEntries = append(v.methodValueEntries, methodValueEntry{
			line: v.fset.Position(sel.Pos()).Line,
			name: pkgName + "." + receiver + "." + method.Name(),
		})

		return true
	})
}

// encodeMethodValueNames renders the method-value table: `<goLine>=<pkg.Recv.Method>` per method value,
// semicolon-joined, ordered by line then name, duplicates (two on one line naming one method) folded.
func encodeMethodValueNames(entries []methodValueEntry) string {
	if len(entries) == 0 {
		return ""
	}

	ordered := append([]methodValueEntry(nil), entries...)

	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].line != ordered[j].line {
			return ordered[i].line < ordered[j].line
		}

		return ordered[i].name < ordered[j].name
	})

	parts := make([]string, 0, len(ordered))

	for i, entry := range ordered {
		if i > 0 && entry == ordered[i-1] {
			continue
		}

		parts = append(parts, strconv.Itoa(entry.line)+"="+entry.name)
	}

	return strings.Join(parts, ";")
}

// encodeFuncLitNames renders the literal-name table: `<startLine>-<endLine>:<suffix>` per literal,
// semicolon-joined, ordered by ascending start line then descending end line so an enclosing span
// always precedes the spans it contains. Plain text rather than the line table's packed deltas:
// there are a handful of entries per file where the line table has hundreds, and a reviewable span
// that visibly matches the Go source is worth more than the few bytes packing would save.
func encodeFuncLitNames(entries []funcLitEntry) string {
	if len(entries) == 0 {
		return ""
	}

	ordered := append([]funcLitEntry(nil), entries...)

	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].startLine != ordered[j].startLine {
			return ordered[i].startLine < ordered[j].startLine
		}

		return ordered[i].endLine > ordered[j].endLine
	})

	parts := make([]string, 0, len(ordered))

	for _, entry := range ordered {
		parts = append(parts, strconv.Itoa(entry.startLine)+"-"+strconv.Itoa(entry.endLine)+":"+entry.suffix)
	}

	return strings.Join(parts, ";")
}

// goSourceIdentity spells this file's Go source the way Go itself would have baked it for the same
// build. Go decides this at COMPILE time and go2cs decides it at CONVERSION time, which is the same
// decision point: cmd/go builds the standard library with -trimpath, so a GOROOT package's frames
// name `runtime/debug/stack.go`, while an ordinary user build bakes the absolute source path.
//
// Three forms, and the middle one exists for a reason worth stating: a conversion whose output is
// COMMITTED (the behavioral corpus, and any converted package that ships as source) cannot bake an
// absolute path, because that path names a directory that does not exist on the next clone — a
// fabricated position on every machine but the converting one, and corpus-wide golden drift on
// every machine including it. Recording the bare name instead, for the case where the Go source sits
// BESIDE its emitted C#, keeps the artifact machine-independent while letting the runtime root it
// against the C# file's own compile-time directory: the absolute path Go answers, naming a file that
// genuinely exists, derived from two recorded facts rather than composed from a namespace.
//
// The three forms are distinguishable without a discriminator field, and deliberately so: the GOROOT
// form always carries a separator (it is `<import path>/<stem>.go`), the beside-the-C# form never
// does, and the absolute form is rooted.
func (v *Visitor) goSourceIdentity(outputFileName string) string {
	source, err := filepath.Abs(v.sourceFilePath)

	if err != nil {
		source = filepath.Clean(v.sourceFilePath)
	}

	// A go.mod-less module-cache release converts from a copy (copyModuleCacheRelease): its sources are the release's.
	source = releaseSourcePath(source)

	// A standard library source: GOROOT/src-relative, which IS the import-path form.
	if goRoot := strings.TrimSpace(v.options.goRoot); goRoot != "" {
		goRootSrc := filepath.Join(filepath.Clean(goRoot), "src")

		if isPathUnder(source, goRootSrc) {
			if relative, relErr := filepath.Rel(goRootSrc, source); relErr == nil {
				return filepath.ToSlash(relative)
			}
		}
	}

	// A module-cache source: <module>@<version>/<file>, the -trimpath form cmd/go applies to module
	// packages, rooted by the runtime against the link-time module cache when a host hands it one. A
	// packed assembly carries this string, so the cache path -- under the user's profile on Windows --
	// never reaches it.
	if identity, ok := moduleCacheSourceIdentity(source, goModCacheDir()); ok {
		return identity
	}

	// Converted beside its own source: the bare name, rooted by the runtime.
	if outputFileName != "" {
		if output, absErr := filepath.Abs(outputFileName); absErr == nil && sameDirectory(filepath.Dir(source), filepath.Dir(output)) {
			return filepath.Base(source)
		}
	}

	// A main-module (or local replace) source converted into its own output root — the -recurse case. Its output
	// is a source artifact built and shipped elsewhere, so by default it records what `go build -trimpath` bakes,
	// the module path and the path inside the module, never this machine's directories (COORD's ruling,
	// 2026-11-10). The record writes it `<module>@/<path>`: the module-cache form with an EMPTY version, which the
	// runtime reports as `<module>/<path>`, unrooted. A plain `<module>/<path>` would read as the GOROOT-relative
	// form and be rooted under the link-time GOROOT, a path that does not exist (resolveRecordedGoFile).
	if !v.options.noTrimPath {
		if identity, ok := mainModuleSourceIdentity(source); ok {
			return identity
		}
	}

	// Anything else — -trimpath=false, or a source outside any module — is what Go bakes for an ordinary
	// untrimmed build: the absolute source path, forward-slashed as Go spells one everywhere.
	return filepath.ToSlash(source)
}

// mainModuleSourceIdentity spells a source by the module that holds it, `<module path>@/<path in module>`: the
// nearest go.mod above it names the module, and the rest is the source's path below that go.mod. A module a `replace` or the
// vendor folder supplies has the version it is required at too, `<module path>@<version>/<path in module>`, as -trimpath
// writes it. False when no go.mod is found or it names no module.
func mainModuleSourceIdentity(source string) (string, bool) {
	root := moduleRootDir(filepath.Dir(source))
	modulePath, _ := moduleNameAt(root)

	if modulePath == "" {
		return "", false
	}

	relative, err := filepath.Rel(root, source)

	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}

	return modulePath + "@" + suppliedModules[root].version + "/" + filepath.ToSlash(relative), true
}

// moduleCacheSourceIdentity spells a source under the module cache as <module>@<version>/<file>: the
// cache holds a module at <cache>/<escaped path>@<escaped version>, and the escaping (an upper-case
// letter as '!' and its lower case) is undone, so the identity names the module as go.mod does.
func moduleCacheSourceIdentity(source string, cache string) (string, bool) {
	if strings.TrimSpace(cache) == "" || !isPathUnder(source, filepath.Clean(cache)) {
		return "", false
	}

	relative, err := filepath.Rel(filepath.Clean(cache), source)

	if err != nil {
		return "", false
	}

	relative = filepath.ToSlash(relative)
	at := strings.Index(relative, "@")

	if at <= 0 {
		return "", false
	}

	slash := strings.Index(relative[at:], "/")

	if slash < 0 {
		return "", false
	}

	modulePath, err := module.UnescapePath(relative[:at])

	if err != nil {
		return "", false
	}

	version, err := module.UnescapeVersion(relative[at+1 : at+slash])

	if err != nil {
		return "", false
	}

	return modulePath + "@" + version + relative[at+slash:], true
}

// sameDirectory compares two directory paths the way the host filesystem does — case-insensitively
// on Windows, where the same directory is legitimately spelled several ways (pathReplaceExact's
// rationale), exactly on every other platform.
func sameDirectory(left string, right string) bool {
	left = filepath.Clean(left)
	right = filepath.Clean(right)

	if runtime.GOOS == "windows" {
		return strings.EqualFold(left, right)
	}

	return left == right
}

// csharpStringLiteral renders a C# string literal. The three inputs are a slash-separated path, a
// file name and Base64, none of which can contain a quote or a backslash — the escaping is here so
// the emission is correct by construction rather than by that argument holding.
func csharpStringLiteral(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"")
	return "\"" + replacer.Replace(value) + "\""
}
