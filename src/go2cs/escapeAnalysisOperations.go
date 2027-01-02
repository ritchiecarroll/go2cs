// escapeAnalysisOperations.go - Gbtc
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
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// The escape analysis function is used to determine if a variable escapes the current
// stack and thus needs to be heap allocated. This is important for C# code generation
// since Go allows variables to escape the current stack automatically, adding them to
// the heap, behind the scenes. C# does not have this feature, so we need to manually
// determine if a variable needs to be heap allocated. The map that is created as a
// result of this analysis is called `identEscapesHeap`.

// The analysis works per function, marking variables that "may" escape, and it feeds two
// cooperating mechanisms rather than a single heap decision. Where every consumer of an
// address permits it, Phase-A REF-LOWERING keeps the variable on the stack and passes it
// as a C# `ref` — the "ref structure operations" an earlier version of this comment
// predicted as future work — with the A2 reversion census walking candidates back to
// stack form when a lowering proves total (see docs/phase4/EXEMPLARS-a2-ref-lowering.md).
// Everything else takes the ж<T> identity box, whose invariant is that an OBSERVED
// address always aliases its storage: capture-mode method calls on value-field chains and
// type-switch bindings (which live in Implicits) are marked here precisely so writes
// through their addresses land in the real storage, never a copy.

// Headroom that remains genuinely future: Phase A never lowers a METHOD's pointer
// parameters (the §10.1 boundary in the ref-lowering doc), and no cross-function
// lookahead exists yet — the same lowering logic could extend to same-package,
// private-scope callees whose parameter uses would tolerate `ref`, widening the
// stack-kept set beyond what a single function's view can prove.

func performEscapeAnalysis(files []FileEntry, fset *token.FileSet, pkg *types.Package, info *types.Info) {
	// The //go:cgo_unsafe_args block lift is decided once per package, ahead of every per-file
	// visitor below: its consumed `&first` must not heap-box the parameter (objectAddressTaken
	// consults the mark), and the emission visitors read the same verdict. See cgoUnsafeArgsLift.go.
	collectCgoUnsafeArgsLifts(files, info)

	// Likewise the `&x` a value pun READ consumes (`*(*uint64)(unsafe.Pointer(&f))`, math.Float64bits):
	// the read renders as a bitcast of x's value, so that address-of boxes nothing. See valuePunOperations.go.
	collectValuePunReads(files, info)

	// And the func words: a func value carried as a number, read or stored (funcWordOperations.go).
	collectFuncWords(files, info)

	// And where each dereference stands: one read for its value may be an array load door (arrayPointerElementDoor.go).
	collectArrayPointerLoads(files, info)

	// And each slice converted to an array pointer whose array is only read there (sliceArrayRead.go).
	collectSliceArrayReads(files, info)

	var concurrentTasks sync.WaitGroup

	// A panic raised on THIS side of the `go` statement below cannot be recovered by the caller:
	// Go unwinds only the panicking goroutine's own stack, so it takes down the whole process. Both
	// batch drivers already wrap each package in a recover precisely so ONE unconvertible package
	// fails alone (ModuleConverter.convertAll records it in `failed` and converts the rest;
	// StdLibConverter.convertPackage turns it into an error) — and this pass silently defeated both
	// of them. Issue #33 is exactly that: a -recurse run over 1,726 packages died at [736/1726],
	// discarding ~1,000 packages of queued work over a single-package fault. So each worker
	// captures its own panic and the first one is re-raised on the caller's goroutine, where the
	// per-package recovers can see it.
	var (
		firstPanic     any
		firstStack     []byte
		firstPanicOnce sync.Once
	)

	// The workers run at once, so none of them writes package-wide state. A capture-mode box mark goes to its own
	// file's set, and the sets are merged into packageCaptureModeBoxIdents once every worker has finished. Every
	// object marked is a parameter, result, receiver or local of the worker's own file, so no worker needs another's
	// marks. Before 2026-12-01 they all wrote the one package map: a multi-file conversion crashed with `concurrent
	// map writes` (1 of 10 runs of a 12-file package), and a write lost without a crash would have dropped a box.
	fileBoxIdents := make([]map[types.Object]bool, len(files))

	for fileIndex, fileEntry := range files {
		concurrentTasks.Add(1)

		go func(fileIndex int, fileEntry FileEntry) {
			defer concurrentTasks.Done()

			defer func() {
				if r := recover(); r != nil {
					// Captured before unwinding leaves this goroutine, so the recorded stack is
					// still the FAULTING one — re-panicking on the caller would otherwise report
					// only the re-raise site, which names no converter code at all.
					stack := debug.Stack()

					firstPanicOnce.Do(func() {
						firstPanic, firstStack = r, stack
					})
				}
			}()

			visitor := &Visitor{
				fset:             fset,
				pkg:              pkg,
				info:             info,
				identEscapesHeap: fileEntry.identEscapesHeap,
				sstringEligible:  fileEntry.sstringEligible,
				ssliceEligible:   fileEntry.ssliceEligible,
				packForwardOnly:  fileEntry.packForwardOnly,
				sstringConvExprs: fileEntry.sstringConvExprs,

				fileCaptureModeBoxIdents: make(map[types.Object]bool),
			}

			fileBoxIdents[fileIndex] = visitor.fileCaptureModeBoxIdents

			// Unnamed `string(x)` temporaries consumed within a comparison (`string(buf) == "…"`) or a
			// concatenation (`string(buf) + suffix`) never outlive the expression, so they are safe to
			// emit as a zero-copy sstring view when the other operand cannot mutate the source first.
			visitor.markSStringBinaryOperandConversions(fileEntry.file)

			// `switch string(x) { case …: … }` lowers to a temp compared against each case with `==`
			// (never a C# switch/pattern — string labels are not C# case constants); the tag is likewise
			// a zero-copy sstring view when every case label is a mutation-safe comparison operand.
			visitor.markSStringSwitchConversions(fileEntry.file)

			// A `string(x)` argument at a registered unicode/utf8 twin parameter (`utf8.RuneCountInString(
			// string(p))`) is read by the twin's sstring overload within the call, so it too is a view.
			visitor.markSStringTwinArgumentConversions(fileEntry.file)

			ast.Inspect(fileEntry.file, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.FuncDecl:
					if node.Body == nil {
						return true
					}

					visitor.markCaptureModeBoxedParams(node.Type.Params, node.Body, false)
					visitor.markVariadicSSliceEligible(node.Type.Params, node.Body)

					// A method's VALUE RECEIVER whose own address is taken (`&r`, `&r.field…`,
					// `&r[i]`) is the THIRD signature-declared category — declared on Recv, not
					// by any body statement, so neither the define-walk below nor the parameter
					// scan above ever reaches it. Same defect, same remedy as the parameter arm.
					visitor.markAddressTakenBoxedReceiver(node.Recv, node.Body)

					visitor.analyzeBodyDeclaredVars(node.Body)

					// A named RESULT whose address is taken (`&err` / passed as `*T` /
					// `&result.field`) — e.g. tabwriter's `defer b.handlePanic(&err, …)` in
					// flush/Write — must be heap-boxed at entry, exactly like an escaping
					// address-taken local, so the box `Ꮡerr`, the deferred handler's write
					// through the pointer, and the final `return err` all reference the SAME
					// storage (Go promotes such a result to the heap). A named result is
					// declared in the signature, not by any body statement, so the define-walk
					// above never feeds it to the escape analysis — it reached one only when it
					// also happened to sit on a `:=` LHS. Analyze them explicitly against the
					// same body here.
					visitor.analyzeNamedResults(node.Type.Results, node.Body)

				case *ast.FuncLit:
					// A literal OUTSIDE any function declaration (a package-level var
					// initializer). Literals inside a FuncDecl were already marked above —
					// the already-analyzed guard makes this re-visit a no-op for them.
					visitor.markCaptureModeBoxedParams(node.Type.Params, node.Body, true)
					visitor.markVariadicSSliceEligible(node.Type.Params, node.Body)

					// The literal's own LOCALS need the same define-walk the FuncDecl arm runs.
					// Only a FuncDecl body reached it before, so a literal that is not inside one
					// — every `var tests = []struct{…; f func()}{{…, func(){ … }}}` table, sync
					// mutex_test's misuseTests being the worked case — had NO local analyzed at
					// all: `var mu sync.Mutex; mu.Unlock()` stayed unboxed and emitted the VALUE
					// receiver form, which binds no ж<Mutex> extension (CS1929 ×16). Literals
					// nested inside a FuncDecl were already walked against the enclosing body (a
					// superset), and performEscapeAnalysis short-circuits on an already-analyzed
					// object, so this re-visit is a no-op for them.
					visitor.analyzeBodyDeclaredVars(node.Body)

					// A function literal's named results take the same address-taken escape
					// treatment as a declaration's (see analyzeNamedResults). Nested literals
					// hit this case too — the already-analyzed guard makes any overlap a no-op.
					visitor.analyzeNamedResults(node.Type.Results, node.Body)
				}
				return true
			})
		}(fileIndex, fileEntry)
	}

	concurrentTasks.Wait()

	if firstPanic != nil {
		panic(fmt.Sprintf("escape analysis: %v\n\n%s", firstPanic, firstStack))
	}

	if packageCaptureModeBoxIdents != nil {
		for _, marks := range fileBoxIdents {
			for obj := range marks {
				packageCaptureModeBoxIdents[obj] = true
			}
		}
	}
}

// analyzeBodyDeclaredVars runs escape analysis over every variable DECLARED inside body — `:=`
// defines, range/for/if/switch/type-switch init defines, and `var` declarations — plus the value
// parameters of any function literal nested within it. Shared by the FuncDecl and the standalone
// FuncLit arms of the file walk so a literal that is not inside a declaration (a package-level var
// initializer) gets identical treatment; the analysis is idempotent per object, so the overlap
// between the two arms is a no-op.
//
// Nested-literal value params are marked FIRST, matching the order the declaration's own params
// take: a mixed `t, y := …` re-use of a literal param would otherwise record the define-walk's
// escape verdict first, and markCaptureModeBoxedParams skips already-analyzed objects.
func (v *Visitor) analyzeBodyDeclaredVars(body *ast.BlockStmt) {
	if body == nil {
		return
	}

	ast.Inspect(body, func(n ast.Node) bool {
		if funcLit, ok := n.(*ast.FuncLit); ok {
			v.markCaptureModeBoxedParams(funcLit.Type.Params, funcLit.Body, true)
		}
		return true
	})

	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, lhs := range n.Lhs {
					if ident := getIdentifier(lhs); ident != nil {
						v.performEscapeAnalysis(ident, body)
					}
				}

				// A single-value `s := string(x)` may be emittable as a stack-only
				// sstring; decide now that identEscapesHeap is populated for the LHS.
				if len(n.Lhs) == 1 && len(n.Rhs) == 1 {
					if ident := getIdentifier(n.Lhs[0]); ident != nil {
						v.markSStringEligible(ident, n.Rhs[0], body)
					}
				}
			}
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				if key := getIdentifier(n.Key); key != nil {
					v.performEscapeAnalysis(key, body)
				}
				if value := getIdentifier(n.Value); value != nil {
					v.performEscapeAnalysis(value, body)
				}
			}
		case *ast.DeclStmt:
			if genDecl, ok := n.Decl.(*ast.GenDecl); ok {
				for _, spec := range genDecl.Specs {
					if valueSpec, ok := spec.(*ast.ValueSpec); ok {
						for _, ident := range valueSpec.Names {
							if !isDiscardedVar(ident.Name) {
								v.performEscapeAnalysis(ident, body)
							}
						}
					}
				}
			}
		case *ast.ForStmt:
			if init, ok := n.Init.(*ast.AssignStmt); ok && init.Tok == token.DEFINE {
				for _, lhs := range init.Lhs {
					if ident := getIdentifier(lhs); ident != nil {
						v.performEscapeAnalysis(ident, body)
					}
				}
			}
		case *ast.IfStmt:
			if init, ok := n.Init.(*ast.AssignStmt); ok && init.Tok == token.DEFINE {
				for _, lhs := range init.Lhs {
					if ident := getIdentifier(lhs); ident != nil {
						v.performEscapeAnalysis(ident, body)
					}
				}
			}
		case *ast.SwitchStmt:
			if init, ok := n.Init.(*ast.AssignStmt); ok && init.Tok == token.DEFINE {
				for _, lhs := range init.Lhs {
					if ident := getIdentifier(lhs); ident != nil {
						v.performEscapeAnalysis(ident, body)
					}
				}
			}
		case *ast.TypeSwitchStmt:
			if assign, ok := n.Assign.(*ast.AssignStmt); ok && assign.Tok == token.DEFINE {
				for _, lhs := range assign.Lhs {
					if ident := getIdentifier(lhs); ident != nil {
						v.performEscapeAnalysis(ident, body)
					}
				}

				// The guard ident above resolves to NO object (go/types: "symbolic variables t in
				// t := x.(type) … the corresponding objects are nil"), so the call is a no-op. The
				// real bindings are one implicit *types.Var PER CASE CLAUSE, in info.Implicits —
				// analyze each so an address-taken binding is heap-boxed like any other local
				// (`&t1.Name` handed to a ж<Name> parameter wrote into a `Ꮡ(t1)` COPY box, the
				// encoding/xml Token() lost write). Narrowed to non-inherently-heap types: a
				// binding bound at an interface/slice/map type is already a reference and today's
				// no-entry state is load-bearing for it (identEscapesHeap is read raw by the
				// capture analysis), while the write-loss class is exactly the value-typed
				// bindings. The same category joins the ref-lowering locals census
				// (censusFuncLocals), so a binding whose every address-connected use feeds a
				// lowered position still reverts to a plain stack local.
				//
				// A binding of an inherently-heap type takes the analysis too when its ADDRESS is needed: a bare
				// `&v`, a pointer-receiver method value (`push := v.Push`) or a capture-mode pointer-method call,
				// the three uses identHasHeapBox boxes such a type for. A single-type arm over a slice, map,
				// pointer, chan, func, interface or type parameter, and every RE-BIND arm (multi-type, default,
				// nil: bound at the guard's interface type), otherwise boxed a COPY at `&v` and lost the write
				// (G's hunt R7; P3's re-bind FOUND). Gated on those uses, so a binding whose address is never
				// taken keeps the no-entry state the capture analysis reads.
				for _, stmt := range n.Body.List {
					if caseClause, ok := stmt.(*ast.CaseClause); ok {
						if implicitVar, ok := v.info.Implicits[caseClause].(*types.Var); ok {
							if !isInherentlyHeapAllocatedType(implicitVar.Type()) || v.inherentlyHeapBindingAddressNeeded(implicitVar, body) {
								v.performEscapeAnalysisForObject(implicitVar, body)
							}
						}
					}
				}
			}
		}
		return true
	})
}

// inherentlyHeapBindingAddressNeeded reports whether a type-switch binding of an inherently-heap type has a use that
// needs its address: a bare `&v`, a pointer-receiver method value, or a capture-mode pointer-method call. These are
// the reasons identHasHeapBox boxes such a type, so the binding is analyzed exactly when its box would be read.
//
// A binding whose every address-connected use feeds a ref-lowered position (`isNil(&v)` emitted as `isNil(ref v)`)
// reverts to a plain stack local (refLoweringLocalReverts), as a value-typed binding does: no box is read there.
func (v *Visitor) inherentlyHeapBindingAddressNeeded(obj types.Object, body *ast.BlockStmt) bool {
	if refLoweringLocalReverts(obj) {
		return false
	}

	return v.objectAddressTaken(obj, body, true) ||
		v.pointerMethodValueAddressTaken(obj, body) ||
		v.bodyCallsCaptureModeMethodOnObject(obj, body)
}

// markVariadicSSliceEligible records whether the final variadic parameter may bind directly to its
// incoming params Span<T> through a stack-only sslice<T>. The proof is deliberately narrow: every
// use must consume only the slice header within this frame (len/cap, direct range, element access,
// copy source, or a pass-through spread -- see ssliceUsesAreSafe). Anything that could retain,
// capture, reassign, grow, box or return the slice falls back to the existing heap slice<T> prologue.
func (v *Visitor) markVariadicSSliceEligible(params *ast.FieldList, body *ast.BlockStmt) {
	if params == nil || body == nil || len(params.List) == 0 {
		return
	}

	field := params.List[len(params.List)-1]

	if _, ok := field.Type.(*ast.Ellipsis); !ok {
		return
	}

	for _, ident := range field.Names {
		if isDiscardedVar(ident.Name) {
			continue
		}

		obj := v.info.ObjectOf(ident)

		if obj == nil || v.identEscapesHeap[obj] {
			continue
		}

		safe, forwardOnly := v.ssliceUsesAreSafe(obj, body)

		if !safe {
			continue
		}

		v.ssliceEligible[obj] = true

		if forwardOnly && v.packForwardOnly != nil {
			v.packForwardOnly[obj] = true
		}

		if os.Getenv("GO2CS_DEBUG_SSLICE") != "" {
			pos := v.fset.Position(ident.Pos())
			fmt.Fprintf(os.Stderr, "[sslice] eligible variadic: %s at %s:%d:%d\n", ident.Name, pos.Filename, pos.Line, pos.Column)
		}
	}
}

// ssliceUsesAreSafe reports whether every occurrence of obj is a non-escaping operation supported
// directly by sslice<T>: len/cap, the base of an element READ, or the expression ranged over. An element
// write refuses the view (ssliceElementIsWritten).
// A use inside a nested function literal rejects the candidate because it would capture a ref struct.
// Taking an indexed element's address is also rejected: the converter's element-address helpers are
// heap-slice based, and the resulting pointer may outlive the stack view.
//
// Two more uses are admitted (REC-C, docs/phase4/DESIGN-slice-idiom-allocations.md §A), both of which
// only READ the pack or lend it for the duration of one call, and so cannot let it outlive the frame:
//
//   - COPY SOURCE, `copy(dst, v)`: golib's `copy(…, in sslice<T>)` reads the view's storage. Only the
//     source position; `copy(v, src)` writes through the pack and stays refused.
//   - PASS-THROUGH, `f(x, v...)` (builtin `append(s, v...)` included). Refused when the call is a
//     `defer` or `go` statement's: the arguments of those are captured, and a span cannot be. Only the
//     spread position: `append(v, …)` grows the pack and stays refused. The builtin append only reads
//     the pack (golib's `appendꓸꓸꓸ(…, in sslice<T>)`). A NON-builtin callee receives Go's pack header
//     itself, and may keep it and write it later, so the forward must hand on the caller's own pack
//     (golib variadic<T>, which carries a spread caller's slice) and nothing in this frame may read the
//     pack after the callee could have written it: a non-builtin pass-through is admitted only as the
//     pack's SOLE use and outside any loop, and is then reported forwardOnly (the prologue binds the
//     pack itself, `var v = vʗp;`). Any other use beside it keeps the heap prologue, whose slice is
//     shared with the callee exactly as in Go.
//
// Measured by the two-seeded -stdlib emission at fa18863b94, the two admit 161 prologues on windows and
// 158 on linux and darwin (every changed line a `.slice()` -> `.sslice()` swap). log's Printf, whose
// pack a closure captures (log.go's `l.output(…, func(b []byte) … fmt.Appendf(b, format, v...))`), is
// still refused by the nested-function rule above.
func (v *Visitor) ssliceUsesAreSafe(obj types.Object, body *ast.BlockStmt) (safe, forwardOnly bool) {
	safeIdents := map[*ast.Ident]bool{}
	forwards := 0
	forwardInLoop := false
	var stack []ast.Node

	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		inNestedFunc := stackHasFuncLit(stack)

		switch e := n.(type) {
		case *ast.CallExpr:
			if !inNestedFunc {
				// LEN only: a spread's view spans its length window, so cap would read len (cap keeps .slice()).
				if fn, ok := e.Fun.(*ast.Ident); ok && fn.Name == "len" {
					if builtin, ok := v.info.ObjectOf(fn).(*types.Builtin); ok && builtin.Name() == "len" {
						for _, arg := range e.Args {
							if id, ok := arg.(*ast.Ident); ok && v.info.ObjectOf(id) == obj {
								safeIdents[id] = true
							}
						}
					}
				}

				// COPY SOURCE: the second argument of the builtin copy.
				if fn, ok := e.Fun.(*ast.Ident); ok && fn.Name == "copy" && len(e.Args) == 2 {
					if builtin, ok := v.info.ObjectOf(fn).(*types.Builtin); ok && builtin.Name() == "copy" {
						if id, ok := e.Args[1].(*ast.Ident); ok && v.info.ObjectOf(id) == obj {
							safeIdents[id] = true
						}
					}
				}

				// PASS-THROUGH: the pack spread as the final argument of a call that is not deferred
				// or launched as a goroutine.
				if e.Ellipsis.IsValid() && len(e.Args) > 0 && !ssliceCallIsDeferredOrGo(e, stack) {
					if id, ok := e.Args[len(e.Args)-1].(*ast.Ident); ok && v.info.ObjectOf(id) == obj {
						safeIdents[id] = true

						if !v.isBuiltinCall(e) {
							forwards++
							forwardInLoop = forwardInLoop || ssliceStackHasLoop(stack)
						}
					}
				}
			}

		case *ast.IndexExpr:
			if !inNestedFunc {
				if id, ok := e.X.(*ast.Ident); ok && v.info.ObjectOf(id) == obj {
					if !v.ssliceElementIsAddressed(e, stack) && !ssliceElementIsWritten(e, stack) {
						safeIdents[id] = true
					}
				}
			}

		case *ast.RangeStmt:
			if !inNestedFunc {
				if id, ok := e.X.(*ast.Ident); ok && v.info.ObjectOf(id) == obj {
					safeIdents[id] = true
				}
			}
		}

		stack = append(stack, n)
		return true
	})

	allSafe := true
	uses := 0

	ast.Inspect(body, func(n ast.Node) bool {
		if !allSafe {
			return false
		}

		if id, ok := n.(*ast.Ident); ok && v.info.ObjectOf(id) == obj {
			uses++

			if !safeIdents[id] {
				allSafe = false
			}
		}

		return true
	})

	if !allSafe {
		return false, false
	}

	// A non-builtin forward is admitted only as the pack's sole use, outside any loop.
	if forwards > 0 {
		if forwards != 1 || uses != 1 || forwardInLoop {
			return false, false
		}

		return true, true
	}

	return true, false
}

// ssliceStackHasLoop reports whether the node being visited sits inside a for or range statement of
// the body: a forward there runs again after the callee could have written the pack.
func ssliceStackHasLoop(stack []ast.Node) bool {
	for _, node := range stack {
		switch node.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return true
		}
	}

	return false
}

// ssliceElementIsAddressed reports whether the code needs a pointer into the element of the pack that index names: the
// address of the element, of a field of it or of an element of an array in it (`&in[0]`, `&in[0].f`, `&in[0].a[1]`), and
// a pointer method that takes its receiver as a box, is deferred, or is a value and not a call (`in[0].mu.Lock()`,
// `defer in[0].inc()`, `f := in[0].inc`). golib's `Ꮡ(pack, i)` makes that pointer from the heap slice alone; no pointer can
// keep the stack view. A step through a pointer or a slice leaves the element, and the pack is only read. A slice of an
// array in the element keeps the view: the array's storage is on the heap.
func (v *Visitor) ssliceElementIsAddressed(index *ast.IndexExpr, stack []ast.Node) bool {
	var target ast.Expr = index

	for k := len(stack) - 1; k >= 0; k-- {
		switch parent := stack[k].(type) {
		case *ast.ParenExpr:
			target = parent

		case *ast.UnaryExpr:
			return parent.Op == token.AND

		case *ast.IndexExpr:
			if _, isArray := v.getType(target, true).(*types.Array); parent.X != target || !isArray {
				return false
			}

			target = parent

		case *ast.SelectorExpr:
			selection := v.info.Selections[parent]

			if selection == nil {
				return false
			}

			if selection.Kind() == types.MethodVal {
				if selection.Indirect() || !hasPointerReceiver(selection.Obj().(*types.Func)) {
					return false
				}

				if k > 0 {
					if call, ok := stack[k-1].(*ast.CallExpr); ok && call.Fun == parent {
						return v.isCaptureModeMethod(parent) || ssliceCallIsDeferredOrGo(call, stack[:k-1])
					}
				}

				return true
			}

			if selection.Indirect() {
				return false
			}

			target = parent

		default:
			return false
		}
	}

	return false
}

// ssliceElementIsWritten reports whether index is a WRITE of one element of the pack: an assignment
// target, an ++/-- operand or a range clause's key or value, each possibly parenthesised. Any such
// write refuses the stack view, whatever the element type. A literal pack's elements are storage the
// compiler chose: for an all-constant primitive list it is the module's read-only data (a write is an
// access violation), and nothing in the language keeps it from reusing storage for other constant
// lists either. The heap prologue copies a literal pack (and shares a spread's slice), so a pack its
// callee writes always takes it. A write to a FIELD of an element (`xs[i].f = v`) is not one of these and
// keeps the view: a struct element is never a constant, so its storage is per call, and a spread's is the
// caller's, as in Go.
func ssliceElementIsWritten(index *ast.IndexExpr, stack []ast.Node) bool {
	var target ast.Expr = index
	k := len(stack) - 1

	for k >= 0 {
		paren, ok := stack[k].(*ast.ParenExpr)

		if !ok || paren.X != target {
			break
		}

		target = paren
		k--
	}

	if k < 0 {
		return false
	}

	switch parent := stack[k].(type) {
	case *ast.AssignStmt:
		for _, lhs := range parent.Lhs {
			if lhs == target {
				return true
			}
		}
	case *ast.IncDecStmt:
		return parent.X == target
	case *ast.RangeStmt:
		return parent.Key == target || parent.Value == target
	}

	return false
}

// ssliceCallIsDeferredOrGo reports whether call is the call of a `defer` or `go` statement, the two
// forms whose arguments are evaluated now and captured for later -- which a stack view cannot be.
func ssliceCallIsDeferredOrGo(call *ast.CallExpr, stack []ast.Node) bool {
	if len(stack) == 0 {
		return false
	}

	switch parent := stack[len(stack)-1].(type) {
	case *ast.DeferStmt:
		return parent.Call == call
	case *ast.GoStmt:
		return parent.Call == call
	}

	return false
}

// markCaptureModeBoxedParams marks the function's VALUE parameters that need an entry-time heap
// box. Two triggers:
//
//   - The body calls a capture-mode (direct-ж) method on the parameter — go/format's
//     `format(…, cfg printer.Config)` calling `cfg.Fprint(…)`, where (*Config).Fprint is emitted
//     with only the `this ж<Config>` receiver (CS1929 on the raw value).
//   - The parameter's own storage has its ADDRESS TAKEN (`&r`, `&r.field…`, `&r[i]` — see
//     paramAddressTakenNeedsBox), the form that hands other code a pointer INTO it. Without a
//     box this emits the call-site `Ꮡ(r)` copy-box, which compiles but silently drops every write
//     the callee makes through the pointer: image/draw's `DrawMask(…, r image.Rectangle, …)` calls
//     `clip(dst, &r, …)`, so the clipped rectangle never reaches the drawing loop. Go promotes such
//     a parameter to the heap; this is the parameter-side analogue of analyzeNamedResults, which
//     closed the identical gap for the other signature-declared category.
//
// Parameters are otherwise deliberately NOT fed through the full escape analysis, so this is the
// primary writer of a parameter into identEscapesHeap — visitFuncDecl reads such an entry as the
// entry-time-box trigger (see paramNeedsHeapBox): the incoming value arrives under the `ʗp` name
// and the parameter preamble declares `ref var cfg = ref heap(cfgʗp, out var Ꮡcfg);`, so body uses
// hit the boxed alias, `&cfg` renders as the identity box `Ꮡcfg`, and convSelectorExpr routes
// capture-mode calls through it. Entry-time boxing (never a call-site copy-box) preserves Go's
// by-value parameter + auto-address semantics exactly. Serves both function DECLARATIONS and
// function LITERALS (whose prologue/rename convFuncLit emits — see funcLitHeapBoxParamIdents).
//
// The trigger set here and paramBoxReasonHolds's (the emission-side re-verification) must stay
// IDENTICAL: a reason recorded by analysis but missing there leaves body uses referencing a box
// that was never declared (CS0103), and the reverse declares a box nothing references.
func (v *Visitor) markCaptureModeBoxedParams(params *ast.FieldList, body *ast.BlockStmt, isLiteral bool) {
	if params == nil {
		return
	}

	// A variadic parameter is marked like any other. Its unnamed []T type carries no methods, so only a bare
	// `&xs` boxes it (paramAddressTakenNeedsBox). The prologue then declares the name once, as the box over the
	// slice the pack gives: `ref var xs = ref heap(xsʗp.slice(), out var Ꮡxs);`. In a spread call that is the
	// caller's own slice, so an element store still reaches the caller. A function that never takes the address,
	// or only lends it to a ref-lowered parameter (refLoweringLocalReverts), keeps the plain
	// `var xs = xsʗp.slice();`.
	for _, field := range params.List {
		for _, ident := range field.Names {
			if isDiscardedVar(ident.Name) {
				continue
			}

			obj := v.info.ObjectOf(ident)

			if obj == nil {
				continue
			}

			// A declaration's pointer parameter already carries its box (`Ꮡp` IS the emitted parameter), and one whose own
			// address is taken is pointerParamIsBoxedLocal's. A literal's is a plain local, boxed for its own address alone.
			if _, isPointer := types.Unalias(obj.Type()).(*types.Pointer); isPointer {
				if isLiteral && v.literalPointerParamIsBoxedLocal(obj, body) {
					v.identEscapesHeap[obj] = true
				}

				continue
			}

			if _, found := v.identEscapesHeap[obj]; found {
				continue
			}

			// A METHOD VALUE of a pointer-receiver method (`cfg.Fprint` handed to a func
			// parameter, never called here) implicitly takes `&cfg` exactly like the call
			// form does — see pointerMethodValueAddressTaken.
			captureMode := v.bodyCallsCaptureModeMethodOn(ident, body) || v.pointerMethodValueAddressTaken(obj, body)

			// ж-box A2 (§3.3's reversion): a value parameter address-taken ONLY into ref-lowered
			// positions stays a plain parameter — `ref x` at those sites aliases its own storage.
			// A reverting verdict is mutually exclusive with captureMode, and since 2026-08-26
			// that holds for a stated reason rather than by breadth: captureMode is exactly
			// `bodyCallsCaptureModeMethodOn || pointerMethodValueAddressTaken`, and B′ §4.2's
			// receiverUseKeptReason records a kept-reason for precisely those two shapes (the
			// direct-ж callee and the method value — collectCaptureModeMethods writes both
			// method sets under one condition, so they never diverge). What it no longer keeps
			// is the ordinary call on a `[GoRecv] ref` method, which consumes no box.
			if refLoweringLocalReverts(obj) {
				continue
			}

			if captureMode || v.paramAddressTakenNeedsBox(obj, body) {
				v.identEscapesHeap[obj] = true

				// An inherently-heap value (named slice/map/chan) is already a reference, so
				// identHasHeapBox boxes it only for a recorded capture-mode reason — same rule
				// as the local-var arm in performEscapeAnalysis. The ADDRESS-TAKEN reason
				// deliberately records none: identHasHeapBox's own `identAddressTaken` gate
				// already answers that case, and answers it correctly (see
				// paramAddressTakenNeedsBox).
				if captureMode && packageCaptureModeBoxIdents != nil && isInherentlyHeapAllocatedType(obj.Type()) {
					v.markCaptureModeBoxIdent(obj)
				}
			}
		}
	}
}

// analyzeNamedResults heap-marks a function's (or literal's) named result whose address is taken
// in its body. A named result is declared in the signature, not by any body statement, so the
// body's define-walk never reaches it unless it also happens to sit on a `:=` LHS; without this an
// address-taken named result (`&err` passed to a deferred handler — tabwriter's
// `defer b.handlePanic(&err, …)`) is left unboxed and `Ꮡ(err)` boxes a COPY, silently dropping
// writes the handler makes through the pointer (Go promotes such a result to the heap).
//
// The trigger is ADDRESS-TAKEN specifically — the one condition that hands other code a pointer
// into the result's own storage, requiring the box `Ꮡerr`, the pointee write, and `return err` to
// share one slot (mirrors identHasHeapBox's box gate for an inherently-heap ident). Go's two
// IMPLICIT address-of forms count too: a call of a capture-mode pointer method on the result and a
// pointer-method value of it (see the parameter arm, markCaptureModeBoxedParams). A result that
// is merely referenced or WRITTEN inside a closure does NOT qualify: a C# closure already captures
// the outer local by reference, so the full escape analysis (which blanket-marks any inherently-
// heap ident referenced in a closure) would needlessly flip such a result to box-ref emission. The
// verdict is only ever SET true here — a non-address-taken result stays absent from the map, so
// emission for every result that does not take its own address is byte-unchanged.
func (v *Visitor) analyzeNamedResults(results *ast.FieldList, body *ast.BlockStmt) {
	if results == nil || body == nil {
		return
	}

	for _, field := range results.List {
		for _, name := range field.Names {
			if isDiscardedVar(name.Name) {
				continue
			}

			obj := v.info.ObjectOf(name)

			if obj == nil {
				continue
			}

			// Already analyzed (it also sits on a `:=` LHS) — keep the existing verdict.
			if _, found := v.identEscapesHeap[obj]; found {
				continue
			}

			// ж-box A2 (§3.3's reversion): a named result address-taken ONLY into ref-lowered
			// positions stays a plain result local — same refinement as the parameter arm.
			if refLoweringLocalReverts(obj) {
				continue
			}

			// Go also takes `&r` implicitly for a call of a capture-mode (direct-ж) pointer method on
			// the result or on a value chain rooted at it (`r.SetBigInt(bi)`, modernc.org/mathutil's
			// NewInt128FromFloat32, sqlite-cs S8c), and for a pointer-method VALUE of it. The method's
			// only emitted receiver is the box, so an unboxed result failed with CS1929. Same two
			// reasons, same record, as the parameter and receiver arms.
			captureMode := v.bodyCallsCaptureModeMethodOnObject(obj, body) || v.pointerMethodValueAddressTaken(obj, body)

			if captureMode || v.objectAddressTaken(obj, body, false) {
				v.identEscapesHeap[obj] = true

				// An inherently-heap result (named slice/map/chan) boxes only for a recorded
				// capture-mode reason, as in the parameter arm (see identHasHeapBox).
				if captureMode && packageCaptureModeBoxIdents != nil && isInherentlyHeapAllocatedType(obj.Type()) {
					v.markCaptureModeBoxIdent(obj)
				}
			}
		}
	}
}

// markAddressTakenBoxedReceiver marks a method's VALUE RECEIVER whose own address is taken in the
// body — `&r`, `&r.field…` or `&r[i]` — so the receiver is heap-boxed AT ENTRY. This is the third
// and last SIGNATURE-declared category, after named results (analyzeNamedResults) and value
// parameters (the address-taken arm of markCaptureModeBoxedParams): the receiver is declared on
// `funcDecl.Recv`, not by any body statement, so the define-walk never reaches it and the parameter
// scan never sees it (it walks `funcType.Params`). Without a box the address-of falls back to the
// call-site `Ꮡ(r)` COPY box, which compiles and silently drops every write the callee makes through
// the pointer — `func (b Box) Bumped() int { bumpBox(&b); return b.N }` returns the UNBUMPED value —
// and an ARRAY receiver's `&a[i]` is worse than silent: the emission already spells the identity box
// `Ꮡa` (the array-parameter copy-box fallback in convUnaryExpr is keyed on identIsParameter, which
// deliberately excludes the receiver), naming a box that was never declared (CS0103).
//
// The trigger is the SAME restricted predicate the parameter arm uses (paramAddressTakenNeedsBox),
// so an inherently-heap receiver — a named slice/map/chan/func/interface type — boxes only for the
// bare `&r`: `&r[i]` on a slice receiver addresses the shared backing array, which the emitted
// `Ꮡ(r, i)` element form already aliases. Emission re-verifies through recvBoxReasonHolds; the two
// must stay identical for the same reason the parameter pair must (CS0103 one way, a box nothing
// references the other).
//
// The receiver also boxes for the parameter arm's two IMPLICIT address-of forms, because Go takes
// `&r` for both: a call of a capture-mode (direct-ж) pointer method on it or on a value chain rooted
// at it (`r.M()`, `r.f.M()`), whose only emitted receiver is the box, and a pointer-method VALUE of
// it (`r.M` — see pointerMethodValueAddressTaken). packageDirectBoxReceiverMethods serves only a
// POINTER receiver, which already is its box; a value receiver had none, so the direct call emitted
// on the raw value (CS1929), a receiver redefined by `:=` before it named an undeclared `Ꮡr`
// (CS0103), and the method value and the field call went through a copy box `Ꮡ(r)` that drops the
// method's writes (x/text's Tag.minimize calling (*Tag).RemakeString, TS seat C8).
//
// Still NARROWER than the parameter trigger in one way: a receiver the capture analysis routed to
// box-ref storage must NOT take the `ʗp` form (see paramNeedsHeapBox).
func (v *Visitor) markAddressTakenBoxedReceiver(recv *ast.FieldList, body *ast.BlockStmt) {
	if recv == nil || body == nil {
		return
	}

	for _, field := range recv.List {
		for _, ident := range field.Names {
			if isDiscardedVar(ident.Name) {
				continue
			}

			obj := v.info.ObjectOf(ident)

			if obj == nil {
				continue
			}

			// A pointer receiver already carries its box (`Ꮡr` IS the emitted receiver).
			if _, isPointer := types.Unalias(obj.Type()).(*types.Pointer); isPointer {
				continue
			}

			if _, found := v.identEscapesHeap[obj]; found {
				continue
			}

			// ж-box A2 (§3.3's reversion), as the parameter arm: a receiver address-taken ONLY into ref-lowered
			// positions stays a plain parameter, unrenamed — `ref r` at those sites aliases its own storage.
			if refLoweringLocalReverts(obj) {
				continue
			}

			captureMode := v.bodyCallsCaptureModeMethodOn(ident, body) || v.pointerMethodValueAddressTaken(obj, body)

			if captureMode || v.paramAddressTakenNeedsBox(obj, body) {
				v.identEscapesHeap[obj] = true

				// An inherently-heap receiver (named slice/map/chan) boxes only for a recorded
				// capture-mode reason, as in the parameter arm.
				if captureMode && packageCaptureModeBoxIdents != nil && isInherentlyHeapAllocatedType(obj.Type()) {
					v.markCaptureModeBoxIdent(obj)
				}
			}
		}
	}
}

// paramAddressTakenNeedsBox reports whether the VALUE PARAMETER obj has its address taken in body
// in a form that requires obj's OWN storage to be heap-boxed at entry. A method's value RECEIVER is
// parameter 0 in this model — the converter itself concatenates it as such (getParameters) — and
// takes the identical rule (see markAddressTakenBoxedReceiver).
//
// For an ordinary value type (struct, array, basic, named struct) every address form qualifies:
// `&p`, `&p.field…` and `&p[i]` all hand out a pointer INTO the parameter's storage, so the box,
// the callee's write through the pointer, and every later body read must share one slot.
//
// An INHERENTLY-HEAP type (slice/map/chan/interface/func — and a type parameter, whose underlying
// is its constraint interface) is already a reference: only the address of the reference VARIABLE
// ITSELF (`&p`) needs a box. `&p[i]` addresses the SHARED BACKING ARRAY, which aliases correctly
// with no box — Go likewise does not heap-promote a slice header for an element address, and the
// emitted element form (`Ꮡ(p, i)`) already shares storage. Mirroring identHasHeapBox's own box gate
// here keeps the analysis verdict, that gate, and every emitter in agreement (a verdict the gate
// then refuses would leave `identEscapesHeap` set with no box — read raw by the capture analysis and
// several emitters), and keeps hot slice-parameter helpers allocation-free: without the restriction
// unicode's `is16`/`is32`, `slices.Equal`, `subtle.XORBytes` and 40-odd other `&s[i]` sites boxed
// their slice header on every call for no semantic gain.
func (v *Visitor) paramAddressTakenNeedsBox(obj types.Object, body ast.Node) bool {
	if obj == nil {
		return false
	}

	// A type parameter's array is the exception: an element address points into the parameter's own storage, as it
	// does for a concrete array, so every address form boxes it (see isTypeParamArray).
	return v.objectAddressTaken(obj, body, isInherentlyHeapAllocatedType(obj.Type()) && !isTypeParamArray(obj.Type()))
}

// objectAddressTaken reports whether the storage of obj has its address taken anywhere in body
// (including nested function literals): `&obj`, `&obj.field…` (a value-field selector chain rooted
// at obj), or `&obj[i]`. When directOnly is set, only the bare `&obj` form counts — the address of
// obj's own reference variable — which is what an inherently-heap parameter needs (see
// paramAddressTakenNeedsBox). Only such a form hands other code a pointer INTO obj's own storage —
// the case that needs obj heap-boxed, so the box, the pointee write, and every later read share one
// slot. This is the analogue of performEscapeAnalysis's UnaryExpr address-of arm for the two
// SIGNATURE-declared categories the body's define-walk never reaches: named results
// (analyzeNamedResults) and value parameters (paramAddressTakenNeedsBox).
//
// This is the single implementation of the walk. identAddressTaken is its memoized
// current-function, directOnly specialization, used at emission time rather than during analysis.
func (v *Visitor) objectAddressTaken(obj types.Object, body ast.Node, directOnly bool) bool {
	if obj == nil || body == nil {
		return false
	}

	found := false
	pinFree := pinFreeInlineCopySlices(body, v.info)

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		// A slice of an array held inline in obj's storage is an address of it (inlineArraySliceBase), unless a copy
		// reads or writes it without one (inlineArrayCopyOperand).
		if slice, ok := n.(*ast.SliceExpr); ok && !directOnly && !pinFree[slice] && v.inlineArraySliceRootsAt(slice, obj) {
			found = true
			return false
		}

		// So is a pointer method selected on one (inlineArrayPointerReceiver).
		if sel, ok := n.(*ast.SelectorExpr); ok && !directOnly && v.inlineArrayMethodRootsAt(sel, obj) {
			found = true
			return false
		}

		unary, ok := n.(*ast.UnaryExpr)

		if !ok || unary.Op != token.AND {
			return true
		}

		// The `&first` a //go:cgo_unsafe_args block lift CONSUMES (cgoUnsafeArgsLift.go): the lift
		// reads the parameter's VALUE into its synthesized block, so this address-of hands nobody a
		// pointer into the parameter's storage and must not box it.
		if packageLiftConsumedAddressOf[unary] {
			return true
		}

		// The `&x` a value pun READ consumes (valuePunOperations.go): rendered as a bitcast of x's value.
		if packageValuePunAddressOf[unary] {
			return true
		}

		switch x := unary.X.(type) {
		case *ast.Ident:
			if v.info.ObjectOf(x) == obj {
				found = true
			}
		case *ast.IndexExpr:
			if id, ok := x.X.(*ast.Ident); !directOnly && ok && v.info.ObjectOf(id) == obj {
				found = true
			} else if !directOnly && storageChainRootsAtIdent(x, obj, v.info) {
				found = true
			}
		case *ast.SelectorExpr:
			if !directOnly && storageChainRootsAtIdent(x, obj, v.info) {
				found = true
			}
		}

		return !found
	})

	return found
}

// refLoweringLocalReverts reports whether obj is an address-taken local/value-parameter/named-
// result the ж-box classification (stage A2, DESIGN-zh-box-reduction §3.3) proved reverts to a
// plain stack local: its EVERY address-connected use feeds a Phase-A ref-lowered position —
// directly, outside defer/go, outside any nested closure — so no heap box (and no eager pinnable
// slot) is needed; the lowered call sites take `ref obj` into the plain local's own storage.
// The classification pass runs BEFORE escape analysis in every conversion driver, so the verdict
// is always resolved by the time this is consulted. Deliberately consulted only for types that
// are NOT inherently heap-allocated: an inherently-heap ident's identEscapesHeap verdict serves
// purposes beyond boxing, so those keep today's behavior (allocation-neutral, conservative).
func refLoweringLocalReverts(obj types.Object) bool {
	result := packageRefLoweringResult

	if result == nil || result.RevertedLocalVars == nil {
		return false
	}

	objVar, ok := obj.(*types.Var)

	return ok && result.RevertedLocalVars[objVar]
}

// Perform escape analysis on the given identifier within the specified block
func (v *Visitor) performEscapeAnalysis(ident *ast.Ident, parentBlock *ast.BlockStmt) {
	identObj := v.info.ObjectOf(ident)

	if identObj == nil {
		return // Could not find the object of ident
	}

	v.performEscapeAnalysisForObject(identObj, parentBlock)
}

// performEscapeAnalysisForObject is performEscapeAnalysis keyed by the resolved object — the
// form a type-switch case binding needs: its defining ident is the shared guard (`t1 := x.(type)`),
// whose ObjectOf is nil, while the real per-case *types.Var lives in info.Implicits keyed by the
// case clause. Body uses resolve to that object through info.Uses, so every arm of the walk below
// matches by object identity exactly as it does for a Defs-declared local.
func (v *Visitor) performEscapeAnalysisForObject(identObj types.Object, parentBlock *ast.BlockStmt) {
	if parentBlock == nil || identObj == nil {
		return
	}

	// If analysis has already been performed, return
	if _, found := v.identEscapesHeap[identObj]; found {
		return
	}

	// Check if the type is inherently heap allocated
	if isInherentlyHeapAllocatedType(identObj.Type()) {
		v.identEscapesHeap[identObj] = true

		// An inherently-heap value var is already a reference, so identHasHeapBox does NOT box it
		// by default. But a capture-mode pointer-receiver method called on it (`frontier.Push(…)`
		// with Push/Pop on `*orderEventList`, a NAMED SLICE) needs the ж overload's receiver box
		// (CS1929 without it). Record that reason so identHasHeapBox forces the box for exactly
		// these vars (a non-inherently-heap struct like atomic.Int32 is already boxed below).
		// A pointer-receiver METHOD VALUE (`l.push` passed as a func arg) needs the same box:
		// `Ꮡ(l)` copy-boxes the slice HEADER, so every `*l = append(*l, …)` the method value
		// performs lands in the copy and the caller's `l` never grows.
		if packageCaptureModeBoxIdents != nil &&
			(v.bodyCallsCaptureModeMethodOnObject(identObj, parentBlock) || v.pointerMethodValueAddressTaken(identObj, parentBlock)) {
			v.markCaptureModeBoxIdent(identObj)
		}

		return
	}

	// ж-box A2 (§3.3's reversion): address-taken ONLY into Phase-A ref-lowered positions →
	// stack. The classification already proved no other box-forcing use exists (no closure
	// crossing, no defer/go feed, no BOX-CONSUMING receiver use, no escape), so the address-of
	// walk below could only re-derive the box this refinement exists to remove.
	//
	// "Box-consuming receiver use" is B′ §4.2's call-site selection, not the blanket
	// "any pointer-receiver call" this said until 2026-08-26: a `[GoRecv] this ref T` method
	// binds the local's own storage, so an ordinary call on one consumes no box and must not
	// hold the local off the stack (receiverUseKeptReason). The three shapes that DO consume it
	// — a direct-ж callee, a method value, a defer/go receiver — still record a kept-reason, so
	// this arm remains unreachable for them.
	if refLoweringLocalReverts(identObj) {
		v.identEscapesHeap[identObj] = false
		return
	}

	escapes := false
	pinFree := pinFreeInlineCopySlices(parentBlock, v.info)

	// Visitor function to traverse the AST
	inspectFunc := func(node ast.Node) bool {
		// A pointer method selected on an array held inline in the ident's own storage is called on the array's address.
		if sel, ok := node.(*ast.SelectorExpr); ok && v.inlineArrayMethodRootsAt(sel, identObj) {
			escapes = true
		}

		if escapes {
			return false // Stop traversal if escape is found
		}

		switch n := node.(type) {
		case *ast.UnaryExpr:
			// Check if ident is used in an address-of operation
			if n.Op == token.AND && !packageValuePunAddressOf[n] {
				// Direct address of identifier
				if id, ok := n.X.(*ast.Ident); ok {
					if obj := v.info.ObjectOf(id); obj == identObj {
						escapes = true
						return false
					}
				}

				// Address of array/slice element
				if indexExpr, ok := n.X.(*ast.IndexExpr); ok {
					if id, ok := indexExpr.X.(*ast.Ident); ok {
						if obj := v.info.ObjectOf(id); obj == identObj {
							escapes = true
							return false
						}
					}
				}

				// Address of a struct-field chain rooted at the identifier: `&x.field`,
				// `&x.a.b`. Only the CallExpr arm below peeled selector roots — and only for
				// pointer ARGUMENTS — so an assignment/return/composite-position field address
				// left the local unboxed and the emitted `Ꮡ(x).of(T.Ꮡval)` boxed a COPY,
				// silently dropping writes made through the pointer (Go reads the write back
				// through `x`; C# did not).
				if storageChainRootsAtIdent(n.X, identObj, v.info) {
					escapes = true
					return false
				}

				// For composite literals, special case:
				// If the variable is used only as part of calculating a value for a field,
				// it doesn't escape to the heap
				if compLit, ok := n.X.(*ast.CompositeLit); ok {
					// First check if our identifier is used in the type part
					// (like array size) - if so, it doesn't escape
					if containsIdentInTypeExpr(compLit.Type, identObj, v.info) {
						return true
					}

					// Now check if our identifier is directly stored in a field
					// or just used in a calculation
					for _, elt := range compLit.Elts {
						// Check value expressions - by default assume safe unless
						// we find a direct assignment of our identifier
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							// Key doesn't matter, only value
							if id, ok := kv.Value.(*ast.Ident); ok {
								if obj := v.info.ObjectOf(id); obj == identObj {
									// Direct assignment of our identifier to a field
									// This is a gray area - in many cases it's safe,
									// but for simplicity assume escape
									escapes = true
									return false
								}
							}

							// If our identifier is used in a calculation but not
							// directly stored, it doesn't escape
							// e.g., &Struct{field: n+1} doesn't make n escape
							if containsIdentInValueCalc(kv.Value, identObj, v.info) {
								// Don't mark as escaping - continue checking other elements
								continue
							}
						} else if id, ok := elt.(*ast.Ident); ok {
							// Direct use of identifier as element
							if obj := v.info.ObjectOf(id); obj == identObj {
								escapes = true
								return false
							}
						}
					}

					// If we get here, the identifier is only used in calculations
					// for field values, not directly stored in the composite literal
					return true
				}
			}

		case *ast.SliceExpr:
			// A slice of an array held inline in the ident's own storage, `x.f[lo:hi]`, is Go's (&x.f)[lo:hi]: it is
			// emitted over the field's address (inlineArraySliceBase), so the ident lives in a box, as for `&x.f`. A
			// copy that reads or writes the slice over a reference instead (inlineArrayCopyOperand) takes no address.
			if !pinFree[n] && v.inlineArraySliceRootsAt(n, identObj) {
				escapes = true
				return false
			}

		case *ast.CallExpr:
			// Check if ident's STORAGE is passed as a pointer argument. Only a literal
			// address-of whose peeled ROOT is the ident (`&i`, `&i.field`, `&i[k]`) — or the
			// bare ident itself — hands the callee a pointer into the ident's storage. An
			// ident that merely appears in a subexpression of a pointer arg computes a VALUE:
			// in `xs[i].link(&xs[i+1])` or `typesEqual(tin[i], vin[i], seen)` the element/
			// slice storage escapes (the peeled root `xs`/`tin`), but the INDEX `i` does not —
			// the old contains-anywhere check heap-boxed every such loop index (a spurious
			// allocation, and duplicate hoisted boxes for sibling loops).
			for i, arg := range n.Args {
				// Skip this arg if it's a nested call expression
				if _, isNestedCall := arg.(*ast.CallExpr); isNestedCall {
					continue
				}

				if argRootIsIdent(arg, identObj, v.info) {
					// Get the function type
					funType := v.info.TypeOf(n.Fun)

					// An expression whose operand went INVALID is never recorded at all —
					// go/types' Checker.record returns early for `mode == invalid` — so TypeOf
					// hands back a nil interface and any method call on it is a hard crash. That
					// is not a hypothetical: a -recurse run converts whatever app and third-party
					// packages it is given, and some of those legitimately do not type-check on
					// the host (a symbol behind a build tag, a cgo-only file, a dependency whose
					// own import failed). The package loads with errors, the converter reports
					// them and converts best-effort — and hit this line (issue #33, on both a
					// third-party `could not import … (invalid package name: "")` and, under
					// -recurse=module, the app's own `undefined: …`). An untyped callee simply
					// tells us nothing about whether the argument escapes, so move on.
					if funType == nil {
						continue
					}

					sig, ok := funType.Underlying().(*types.Signature)

					if !ok {
						continue
					}

					var paramType types.Type

					if paramType, ok = getParameterType(sig, i); !ok {
						continue
					}

					// Check if paramType is a pointer type
					if _, ok := paramType.Underlying().(*types.Pointer); ok {
						// Passed as a pointer; may cause escape
						escapes = true
						return false
					}

					// We do not currently consider interface types as causing an escape since
					// in C# value types are boxed as needed making value basically read-only,
					// thus matching Go semantics
				}
			}

		case *ast.GoStmt:
			// Check if ident is used inside a goroutine
			goStmtContainsIdent := false
			takesAddress := false
			usedAsRef := false

			ast.Inspect(n.Call, func(n ast.Node) bool {
				if id := getIdentifier(n); id != nil {
					obj := v.info.ObjectOf(id)
					if obj == identObj {
						goStmtContainsIdent = true

						// Check if it's a value type
						if _, ok := obj.Type().Underlying().(*types.Basic); ok {
							// Value types only escape if their address is taken
							return true // continue checking for address operations
						}
						// Reference types still need to escape
						return false
					}
				}

				// Check for address-of operations
				if unary, ok := n.(*ast.UnaryExpr); ok && unary.Op == token.AND {
					if id := getIdentifier(unary.X); id != nil {
						if obj := v.info.ObjectOf(id); obj == identObj {
							takesAddress = true
							return false
						}
					}
				}

				return true
			})

			// Only escape if:
			// 1. It's a reference type used in goroutine
			// 2. It's a value type whose address is taken
			// 3. It's passed by reference somewhere
			if goStmtContainsIdent && (!isValueType(identObj.Type()) || takesAddress || usedAsRef) {
				escapes = true
				return false
			}

		case *ast.DeferStmt:
			// Check if ident is used inside a deferred function
			deferStmtContainsIdent := false
			takesAddress := false
			usedAsRef := false

			ast.Inspect(n.Call, func(n ast.Node) bool {
				if id := getIdentifier(n); id != nil {
					obj := v.info.ObjectOf(id)
					if obj == identObj {
						deferStmtContainsIdent = true

						// Check if it's a value type
						if _, ok := obj.Type().Underlying().(*types.Basic); ok {
							// Value types only escape if their address is taken
							return true // continue checking
						}
						return false
					}
				}

				// Check for address-of operations
				if unary, ok := n.(*ast.UnaryExpr); ok && unary.Op == token.AND {
					if id := getIdentifier(unary.X); id != nil {
						if obj := v.info.ObjectOf(id); obj == identObj {
							takesAddress = true
							return false
						}
					}
				}

				return true
			})

			// Only escape if necessary
			if deferStmtContainsIdent && (!isValueType(identObj.Type()) || takesAddress || usedAsRef) {
				escapes = true
				return false
			}

		case *ast.FuncLit:
			// A variable DECLARED INSIDE this literal is not CAPTURED by it — it is one of its
			// own locals, and Go scoping puts it out of reach of every frame but this one, so
			// there is nothing for a shared box to make visible. The walk below cannot tell the
			// two apart on its own: it matches any mention of the object lexically inside the
			// literal's body, which for an inside-declared variable is its own declaration. That
			// made `var t Time; t.UnmarshalText(in)` inside a closure heap-box `t` — 128 bytes
			// per call, and the box `Ꮡt` was never even referenced (`time`'s
			// TestUnmarshalTextAllocations asserts zero) — while the identical statements outside
			// one emitted a plain local. Compare it with the pointer-method-value note below: the
			// escape trigger is code OUTSIDE the frame reaching the storage, and no code outside
			// this literal can name this variable.
			//
			// Skip only THIS literal, and keep descending: a literal NESTED inside it does close
			// over the variable, and its own turn through this arm marks the escape correctly.
			// Everything that makes an inside-declared variable genuinely escape — `&x`, `&x.f`,
			// `&x[i]`, a pointer argument, a capture-mode method, a pointer-receiver method value,
			// a go/defer use — is decided by an arm that walks the WHOLE enclosing body, literal
			// bodies included, so none of them is lost here.
			if identObj.Pos() >= n.Pos() && identObj.Pos() < n.End() {
				return true
			}

			// Check if ident is used inside a closure
			closureContainsIdent := false
			takesAddress := false
			usedAsRef := false

			ast.Inspect(n.Body, func(n ast.Node) bool {
				if id := getIdentifier(n); id != nil {
					obj := v.info.ObjectOf(id)
					if obj == identObj {
						closureContainsIdent = true

						// Check if it's a value type
						if _, ok := obj.Type().Underlying().(*types.Basic); ok {
							// Value types only escape if their address is taken
							return true // continue checking for address operations
						}
						// Reference types still need to escape
						return false
					}
				}

				// Check for address-of operations
				if unary, ok := n.(*ast.UnaryExpr); ok && unary.Op == token.AND {
					if id := getIdentifier(unary.X); id != nil {
						if obj := v.info.ObjectOf(id); obj == identObj {
							takesAddress = true
							return false
						}
					}
				}

				return true
			})

			// Only escape if:
			// 1. It's a reference type used in closure
			// 2. It's a value type whose address is taken
			// 3. It's passed by reference somewhere
			escapes = (closureContainsIdent && !isValueType(identObj.Type())) ||
				takesAddress ||
				usedAsRef
		}

		return true // Continue traversing
	}

	ast.Inspect(parentBlock, inspectFunc)

	// A value var on which a capture-mode pointer-receiver method is called (e.g.
	// `var i atomic.Int32; i.Store(10)`, or `var frontier orderEventList; frontier.Push(…)`)
	// must be heap-boxed so the call can be routed through the ж overload — the only path that
	// sets up the receiver box the method needs for `&recv.field`. The receiver operand may be
	// the var itself or a value-field chain rooted at it (`x.i.Add(delta)` — see
	// bodyCallsCaptureModeMethodOnObject).
	if !escapes && v.bodyCallsCaptureModeMethodOnObject(identObj, parentBlock) {
		escapes = true
	}

	// A pointer-receiver METHOD VALUE taken on the var (`bufio`'s `s.Split(c.split)`) is Go
	// shorthand for `(&c).split` — the same implicit address-of the UnaryExpr arm catches for
	// an explicit `&c`, just written without the `&` (see pointerMethodValueAddressTaken).
	if !escapes && v.pointerMethodValueAddressTaken(identObj, parentBlock) {
		escapes = true
	}

	v.identEscapesHeap[identObj] = escapes
}

// pointerMethodValueAddressTaken reports whether body forms a METHOD VALUE — `x.M` evaluated as a
// func value rather than called — that selects a POINTER-receiver method on obj's own (non-pointer)
// storage, either directly (`c.split`) or through a value-field chain rooted at obj (`h.c.dec`).
//
// Go's spec makes such a method value shorthand for `(&x).M`: it binds a pointer INTO x's storage
// at evaluation time, so every write the method performs through its receiver must be visible in x
// afterwards. That is the identical escape condition as an explicit `&x`, written without the `&`,
// and it is the one address-of form the UnaryExpr / CallExpr arms above cannot see. Left unmarked,
// the local stays unpromoted and emission falls back to the copy-box `Ꮡ(c).split` — which compiles
// and runs, but mutates a COPY, silently dropping the method's writes (bufio's `s.Split(c.split)`
// scan-counter never decremented: "stopped with 10000 left to process"). Heap-promoting obj makes
// emission use the aliasing box `Ꮡc.split` instead, matching Go exactly.
//
// A method value is only recognized OUTSIDE call position: `c.dec()` is a call, not a value, and
// binds C#'s `this ref counter c` extension receiver directly against the variable — already
// correct, and promoting for it would heap-box every local that calls a pointer-receiver method.
// A pointer-typed base (`p.M` where p is `*counter`) is excluded too: it passes the pointer VALUE,
// taking no address of p. A VALUE-receiver method value (`c.get`) is likewise excluded — Go copies
// the receiver at evaluation time there, which is what the current copy emission already does.
//
// The call of a `defer` or `go` statement counts as a method value: Go evaluates `&c` at the statement
// and the method runs later, so `defer c.Inc()` and `go s.Bump(3)` hand the deferred call a pointer
// into c's storage exactly as `c.Inc` does. Without the box the deferred call bound a copy and its
// writes were lost (a parameter, a named result, a basic local, a value receiver), and an array
// element's address named a box that was never declared (`Ꮡvʗ1.arr.at<Inner>(0)`, CS0103).
func (v *Visitor) pointerMethodValueAddressTaken(obj types.Object, body ast.Node) bool {
	if obj == nil || body == nil {
		return false
	}

	var candidates []*ast.SelectorExpr
	callFuns := make(map[ast.Expr]bool)
	deferredFuns := make(map[ast.Expr]bool)

	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.DeferStmt:
			deferredFuns[ast.Unparen(node.Call.Fun)] = true
		case *ast.GoStmt:
			deferredFuns[ast.Unparen(node.Call.Fun)] = true
		case *ast.CallExpr:
			callFuns[ast.Unparen(node.Fun)] = true
		case *ast.SelectorExpr:
			if v.selectsPointerMethodOn(node, obj) {
				candidates = append(candidates, node)
			}
		}

		return true
	})

	for _, candidate := range candidates {
		if !callFuns[candidate] || deferredFuns[candidate] {
			return true
		}
	}

	return false
}

// selectsPointerMethodOn reports whether sel selects a pointer-receiver method whose receiver
// operand is obj's own storage — the bare ident, or a value chain rooted at it (non-indirect
// fields and array elements: storageChainRootsAtIdent, the same root walk the explicit-`&` arm
// uses). Call position is NOT
// considered here; pointerMethodValueAddressTaken filters that.
func (v *Visitor) selectsPointerMethodOn(sel *ast.SelectorExpr, obj types.Object) bool {
	base := ast.Unparen(sel.X)

	if ident, ok := base.(*ast.Ident); ok {
		if v.info.ObjectOf(ident) != obj {
			return false
		}
	} else if !storageChainRootsAtIdent(base, obj, v.info) {
		return false
	}

	// A pointer-typed receiver operand hands over the pointer VALUE — no address of obj is taken.
	if baseType := v.info.TypeOf(base); baseType == nil {
		return false
	} else if _, isPointer := baseType.Underlying().(*types.Pointer); isPointer {
		return false
	}

	selection, ok := v.info.Selections[sel]

	// A method promoted through an embedded POINTER binds that pointer's value, so no address of
	// obj is taken either.
	if !ok || selection.Kind() != types.MethodVal || selection.Indirect() {
		return false
	}

	sig, ok := selection.Obj().Type().(*types.Signature)

	if !ok || sig.Recv() == nil {
		return false
	}

	_, isPointerRecv := types.Unalias(sig.Recv().Type()).(*types.Pointer)

	return isPointerRecv
}

// argRootIsIdent reports whether passing arg to a pointer parameter hands the callee a
// pointer into identObj's own storage: arg is `&expr` whose storage root — peeled through
// parens, field selectors, index expressions (the CONTAINER, never the index), and derefs —
// is the ident, or arg is the bare ident itself (only possible when the ident is already
// pointer-typed). Anything else (the ident inside an index, an operand of arithmetic, a
// nested composite) contributes a value, not the ident's address; a literal `&ident` deeper
// inside such an expression is caught independently by the UnaryExpr arm.
func argRootIsIdent(arg ast.Expr, identObj types.Object, info *types.Info) bool {
	root := arg

	if unary, ok := arg.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		root = unary.X

		for {
			switch expr := root.(type) {
			case *ast.ParenExpr:
				root = expr.X
				continue
			case *ast.SelectorExpr:
				root = expr.X
				continue
			case *ast.IndexExpr:
				root = expr.X
				continue
			case *ast.StarExpr:
				root = expr.X
				continue
			}

			break
		}
	}

	if id, ok := root.(*ast.Ident); ok {
		return info.ObjectOf(id) == identObj
	}

	return false
}

// storageChainRootsAtIdent reports whether expr is a chain of VALUE hops, at least one long, whose
// peeled root is the ident under analysis: struct-field selections (`x.f1.…fn`) and ARRAY element
// indexes (`x[i]`, `x.f[i].g[j]`). Every such hop stays inside the root's own storage, so taking
// the chain's address (explicitly, or as a pointer method's implicit receiver) aliases the root
// local, and the local must be heap-boxed. The `Ꮡ(x).of(T.Ꮡval)` copy-box fallback otherwise
// orphans writes made through the pointer (Go reads the write back through `x`; C# did not).
//
// A hop that leaves the root's storage stops the walk and answers false:
//   - a field reached through a pointer (an explicit `ptr.field`, or one promoted through an
//     embedded pointer; both are Selection.Indirect()) aliases the POINTEE, and the pointer value
//     already routes through `.of(…)` (see convUnaryExpr);
//   - an index into a SLICE, a map, a string or a pointer-to-array names the backing store, never
//     the root's own storage (an `x.s[i]` slice element needs no box of x);
//   - a missing Selections entry is a package qualifier, and a method value cannot stand under `&`.
//
// The array-index hop was missing until 2026-09-28: `&h.counts[i]`, an imported pointer method
// called on `h.counts[i]` or on a local array's `a[i]`, and the method value `h.local[i].inc` all
// left the local unboxed while emission addressed it through `Ꮡh`, a name nothing declared (CS0103;
// the i9 found it on a closure-local, and the shape does not depend on the closure).
func storageChainRootsAtIdent(expr ast.Expr, identObj types.Object, info *types.Info) bool {
	hops := 0

	for {
		switch e := ast.Unparen(expr).(type) {
		case *ast.SelectorExpr:
			if selection, ok := info.Selections[e]; !ok || selection.Kind() != types.FieldVal || selection.Indirect() {
				return false
			}

			expr = e.X
		case *ast.IndexExpr:
			containerType := info.TypeOf(e.X)

			if containerType == nil {
				return false
			}

			if _, isArray := arrayCore(containerType); !isArray {
				return false
			}

			expr = e.X
		case *ast.Ident:
			return hops > 0 && info.ObjectOf(e) == identObj
		default:
			return false
		}

		hops++
	}
}

// Check if the identifier is used in a type expression (like array size)
func containsIdentInTypeExpr(node ast.Expr, targetObj types.Object, info *types.Info) bool {
	if node == nil {
		return false
	}

	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		if id, ok := n.(*ast.Ident); ok {
			if obj := info.ObjectOf(id); obj == targetObj {
				found = true
				return false
			}
		}

		return true
	})

	return found
}

// Check if the identifier is used in a value calculation but not directly stored
func containsIdentInValueCalc(node ast.Expr, targetObj types.Object, info *types.Info) bool {
	// Direct assignment of identifier is handled separately
	if id, ok := node.(*ast.Ident); ok {
		if obj := info.ObjectOf(id); obj == targetObj {
			return false // This is direct assignment, not just calculation
		}
		return false // Some other identifier
	}

	// Check if identifier is used in a binary operation
	if binExpr, ok := node.(*ast.BinaryExpr); ok {
		return containsIdentInValueCalc(binExpr.X, targetObj, info) ||
			containsIdentInValueCalc(binExpr.Y, targetObj, info)
	}

	// Check if identifier is used in a function call argument
	if callExpr, ok := node.(*ast.CallExpr); ok {
		for _, arg := range callExpr.Args {
			if containsIdentInValueCalc(arg, targetObj, info) {
				return true
			}
		}

		return false
	}

	// For other expression types, do a general search
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		if id, ok := n.(*ast.Ident); ok {
			if obj := info.ObjectOf(id); obj == targetObj {
				found = true
				return false
			}
		}

		return true
	})

	return found
}

// markSStringEligible records whether the string local bound by `ident := string(x)` may be emitted
// as a stack-only sstring — a zero-copy view over x's bytes — instead of the heap @string. The
// predicate is deliberately CONSERVATIVE (the MVP's safest idiom): it fires only for a plain-string
// local that does not escape, is never returned, is used only through safe reads (len/cap, byte
// index, or comparison against a string literal), and whose bytes cannot be written for the lifetime
// of the view. Any uncertainty leaves the local as @string.
//
// sstring is a ref struct, so most missed escapes (storing into a field/slice/map, boxing to an
// interface, sending on a channel) become COMPILE errors rather than silent bugs. A capture is one too,
// but ordinary Go has it, so sstringUsesAreSafe refuses it. The two vectors that would be silently
// wrong — the local escaping via `return`, and mutation of the source buffer while the view is alive —
// are guarded explicitly below.
func (v *Visitor) markSStringEligible(ident *ast.Ident, rhs ast.Expr, body *ast.BlockStmt) {
	obj := v.info.ObjectOf(ident)

	if obj == nil {
		return
	}

	// Must be the built-in `string` type exactly — a named string type (`type S string`) would lose
	// its identity if emitted as sstring.
	if !types.Identical(obj.Type(), types.Typ[types.String]) {
		return
	}

	// Must not escape by any channel the escape analysis already detects.
	if v.identEscapesHeap[obj] {
		return
	}

	// A local of a literal written as a C# iterator may live across a `yield return`, which a view, a ref struct,
	// cannot: the literal would stay a lambda, and a `foreach` over it would run it on a coroutine (pullIterator.go).
	if inPullLiteral(ident.Pos()) {
		return
	}

	// Initializer must be a `string(x)` conversion whose source x is an unnamed []byte (a []rune must
	// UTF-8-encode — an allocation, no view; a named slice needs a two-hop cast C# will not chain).
	call := v.unnamedByteSliceStringConv(rhs)

	if call == nil {
		return
	}

	// The source's storage root must be an identifiable local/param so the mutation scan can track it.
	srcRoot := rootIdentObject(call.Args[0], v.info)

	if srcRoot == nil {
		return
	}

	// Every use of the local must be a safe read, and it must not be returned.
	if !v.sstringUsesAreSafe(obj, ident, body) {
		return
	}

	// The source must not be written anywhere in the function.
	if v.objectIsWritten(srcRoot, body) {
		return
	}

	// Nor may its bytes be written through another name while the view is read (sstringViewLifetime.go).
	if v.viewMayGoStale(obj, ident, body) {
		return
	}

	v.sstringEligible[obj] = true

	if os.Getenv("GO2CS_DEBUG_SSTRING") != "" {
		pos := v.fset.Position(ident.Pos())
		fmt.Fprintf(os.Stderr, "[sstring] eligible: %s at %s:%d:%d\n", ident.Name, pos.Filename, pos.Line, pos.Column)
	}
}

// sstringUsesAreSafe reports whether every use of the sstring-candidate local `obj` (other than its
// declaring occurrence `declIdent`) is a safe read: an argument to len/cap, the base of a byte index
// `s[i]`, or an operand of a comparison against a string literal (`s == "x"`). Any other use — passed
// to a function, stored, ranged, converted, returned, reassigned, captured by a func literal — makes it
// ineligible.
func (v *Visitor) sstringUsesAreSafe(obj types.Object, declIdent *ast.Ident, body *ast.BlockStmt) bool {
	// Pass 1: collect the identifier nodes that sit in a safe-read slot.
	safeIdents := map[*ast.Ident]bool{}

	ast.Inspect(body, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.CallExpr:
			if fn, ok := e.Fun.(*ast.Ident); ok && (fn.Name == "len" || fn.Name == "cap") {
				for _, arg := range e.Args {
					if id, ok := arg.(*ast.Ident); ok {
						safeIdents[id] = true
					}
				}
			}
		case *ast.IndexExpr:
			// `s[i]`: the indexed BASE is a safe byte read (an ident used as the index is separate).
			if id, ok := e.X.(*ast.Ident); ok {
				safeIdents[id] = true
			}
		case *ast.BinaryExpr:
			// A COMPARISON against a string literal (`s == "x"`) or a plain-`string` operand
			// (variable/field, `s == want`), or a string CONCATENATION (`s + suffix`): the stack
			// string compares/concatenates against a `u8` literal, another sstring, or — via the mixed
			// sstring/@string operators — a heap @string, with no heap copy of `s` (concatenation still
			// allocates the RESULT @string, but not the operand). The local never escapes through
			// either — a comparison yields a bool, a concatenation a fresh @string, neither aliasing
			// `s`. An operand that may write the bytes, `s == next()`, takes the view away later (viewMayGoStale).
			if isComparisonOp(e.Op) || e.Op == token.ADD {
				if id, ok := e.X.(*ast.Ident); ok && v.isPlainStringOperand(e.Y) {
					safeIdents[id] = true
				}
				if id, ok := e.Y.(*ast.Ident); ok && v.isPlainStringOperand(e.X) {
					safeIdents[id] = true
				}
			}
		case *ast.SwitchStmt:
			// `switch s { case …: … }` — the local is a switch tag over mutation-safe case labels.
			// That lowers to `var exprᴛN = s;` followed by `exprᴛN == label` comparisons (the same safe
			// `==` form as a direct comparison), so the tag read is a safe use.
			if id, ok := e.Tag.(*ast.Ident); ok && v.allCaseLabelsSafe(e.Body) {
				safeIdents[id] = true
			}
		}

		return true
	})

	// Pass 2: every occurrence of the local must be the declaration or one of those safe slots. A read in a C# lambda
	// the declaration is not in, sort.Search(n, func(i int) bool { return words[i] >= s }), is a capture, and a lambda
	// cannot hold an sstring, a ref struct (CS8175).
	allSafe := true
	var stack, declaredIn []ast.Node

	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}

		if !allSafe {
			return false
		}

		if id, ok := n.(*ast.Ident); ok {
			if id == declIdent {
				declaredIn = slices.Clone(stack)
			} else if v.info.ObjectOf(id) == obj {
				captured := slices.ContainsFunc(stack, func(outer ast.Node) bool {
					return v.emitsLambda(outer) && !slices.Contains(declaredIn, outer)
				})

				allSafe = safeIdents[id] && !captured
			}
		}

		stack = append(stack, n)
		return true
	})

	return allSafe
}

// emitsLambda reports whether n's body is a lambda in C#: a func literal, and a range over a func, whose body is the
// yield function.
func (v *Visitor) emitsLambda(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.FuncLit:
		return true
	case *ast.RangeStmt:
		rangeType := v.info.TypeOf(n.X)

		if rangeType == nil {
			return false
		}

		_, overFunc := rangeType.Underlying().(*types.Signature)
		return overFunc
	}

	return false
}

// objectIsWritten reports whether `root`'s storage is (potentially) written anywhere in the body:
// as an assignment / increment target, through an address-of, or by being passed to a call that is
// not a conversion or len/cap (a slice shares its backing array, so any such callee could mutate it).
// This is the conservative "no write to the source for the whole function" form of the mutation guard.
func (v *Visitor) objectIsWritten(root types.Object, body *ast.BlockStmt) bool {
	written := false

	ast.Inspect(body, func(n ast.Node) bool {
		if written {
			return false
		}

		switch node := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				// Skip root's OWN declaration (`root := …`): that establishes the initial value
				// before the view exists, it is not a mutation of it. Any later reassignment
				// (`root = append(root, …)`, `root = …`) is a distinct occurrence and IS flagged.
				if id := rootIdent(lhs); id != nil && v.info.ObjectOf(id) == root && id.Pos() != root.Pos() {
					written = true
				}
			}
		case *ast.RangeStmt:
			// `for _, b = range bufs` and `for _, b[0] = range data` write on every iteration.
			if node.Tok == token.ASSIGN && (rootIdentObject(node.Key, v.info) == root || rootIdentObject(node.Value, v.info) == root) {
				written = true
			}
		case *ast.IncDecStmt:
			if rootIdentObject(node.X, v.info) == root {
				written = true
			}
		case *ast.UnaryExpr:
			if node.Op == token.AND && rootIdentObject(node.X, v.info) == root {
				written = true
			}
		case *ast.CallExpr:
			// A conversion (`string(root)`, `[]byte(root)`) reads its operand; len/cap read too.
			if tv, ok := v.info.Types[node.Fun]; ok && tv.IsType() {
				return true
			}
			if fn, ok := node.Fun.(*ast.Ident); ok && (fn.Name == "len" || fn.Name == "cap") {
				return true
			}
			// Any other call receiving root (or a sub-slice of it) may mutate the shared backing.
			for _, arg := range node.Args {
				if rootIdentObject(arg, v.info) == root {
					written = true
				}
			}
		}

		return true
	})

	return written
}

// rootIdent peels an expression through parens, indexes, slice expressions and derefs to its root
// identifier, or nil if the root is not a plain identifier (a call result, a composite literal, ...).
func rootIdent(expr ast.Expr) *ast.Ident {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.SliceExpr:
			expr = e.X
		case *ast.StarExpr:
			expr = e.X
		case *ast.Ident:
			return e
		default:
			return nil
		}
	}
}

// rootIdentObject peels an expression to the object of its root identifier, or nil if the root is
// not a plain identifier, in which case the storage cannot be tracked.
func rootIdentObject(expr ast.Expr, info *types.Info) types.Object {
	if id := rootIdent(expr); id != nil {
		return info.ObjectOf(id)
	}

	return nil
}

// markSStringBinaryOperandConversions flags every `string(x)` conversion CallExpr that is an operand
// of a COMPARISON (`string(buf) == "…"` / `string(buf) == want`, any of ==/!=/</<=/>/>=) or a string
// CONCATENATION (`string(buf) + suffix`). Such a temporary is created and consumed within the single
// binary expression, so it cannot escape (the comparison yields a bool, the concatenation a fresh
// @string that shares no storage with the view); emitting it as a zero-copy sstring view is safe with
// NO escape analysis, provided the OTHER operand cannot mutate the source buffer before the view is
// read (see sstringOtherOperandSafe — a literal, a pure-read plain-`string` expression, or another
// `string(bytes)` conversion, none of which run code that could write x). Restricted to an unnamed
// []byte source, like the local case. Concatenation still allocates the RESULT @string; the win is
// skipping the intermediate `((@string)x)` copy of the operand (see sstring's `+` overloads).
func (v *Visitor) markSStringBinaryOperandConversions(file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		binaryExpr, ok := n.(*ast.BinaryExpr)

		if !ok || !(isComparisonOp(binaryExpr.Op) || binaryExpr.Op == token.ADD) {
			return true
		}

		if call := v.unnamedByteSliceStringConv(binaryExpr.X); call != nil && v.sstringOtherOperandSafe(binaryExpr.Y) {
			v.sstringConvExprs[call] = true
		}

		if call := v.unnamedByteSliceStringConv(binaryExpr.Y); call != nil && v.sstringOtherOperandSafe(binaryExpr.X) {
			v.sstringConvExprs[call] = true
		}

		return true
	})
}

// markSStringSwitchConversions flags the `string(x)` conversion tag of a `switch string(x) { case … }`
// so it emits the zero-copy sstring view. A Go string switch ALWAYS lowers to a single temp assigned
// the tag value, then compared against each case label with `==` — an if/else chain, never a C#
// `switch` and never the constant-pattern (`is`) form: string constants render as `static readonly
// @string` (not a C# `const`), and string literals as `"…"u8`, neither of which is a C# case constant,
// so a `ref struct` is never made the subject of a pattern. Thus `var exprᴛN = ((sstring)x)` infers the
// stack string and every `exprᴛN == label` binds a zero-allocation operator (span for a `u8` literal,
// the mixed operator for an `@string` const/variable). The tag is evaluated exactly ONCE into the temp,
// so — as with the comparison case — the only requirement is that no case label can mutate x before the
// view is read: every label must be `sstringOtherOperandSafe` (a literal, a pure read, or another
// conversion — never a call), which also excludes a named string type that has no operator.
func (v *Visitor) markSStringSwitchConversions(file *ast.File) {
	ast.Inspect(file, func(n ast.Node) bool {
		switchStmt, ok := n.(*ast.SwitchStmt)

		if !ok || switchStmt.Tag == nil {
			return true
		}

		call := v.unnamedByteSliceStringConv(switchStmt.Tag)

		if call == nil {
			return true
		}

		if !v.allCaseLabelsSafe(switchStmt.Body) {
			return true
		}

		v.sstringConvExprs[call] = true

		return true
	})
}

// markSStringTwinArgumentConversions flags a `string(x)` conversion passed at a registered parameter of
// a unicode/utf8 twin (`utf8.RuneCountInString(string(p))`), so the call binds the twin's sstring
// overload with a zero-copy view instead of copying x into a fresh @string. The twin only reads the
// parameter, and an sstring cannot be stored, so the view ends with the call; what remains is that
// nothing evaluated before the twin's body reads the view can write x, so every OTHER argument must be
// call-free. A deferred or `go` call is excluded: its arguments are evaluated at the statement and read
// later, by which time x may have changed (and the lowering would capture the ref struct); every call
// inside such a statement is left alone, since its lowering decides when each part runs. Only utf8
// twins qualify: a fmt twin's body runs caller code (Stringer, Formatter) that could write x.
//
// The twin is read from the registry, not through isSStringTwin: escape analysis runs before the
// imported packages' published twin records are loaded, and the registry covers every utf8 twin.
func (v *Visitor) markSStringTwinArgumentConversions(file *ast.File) {
	deferredCalls := map[*ast.CallExpr]bool{}

	markDeferred := func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			deferredCalls[call] = true
		}

		return true
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.DeferStmt:
			ast.Inspect(stmt.Call, markDeferred)
		case *ast.GoStmt:
			ast.Inspect(stmt.Call, markDeferred)
		}

		return true
	})

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)

		if !ok || deferredCalls[call] {
			return true
		}

		fn := v.callRegisteredTwin(call)

		if fn == nil || !strings.HasPrefix(sstringTwinKey(fn), "unicode/utf8.") {
			return true
		}

		for _, index := range sstringTwinIndices(fn) {
			if index >= len(call.Args) {
				continue
			}

			if conv := v.unnamedByteSliceStringConv(call.Args[index]); conv != nil && otherArgumentsCallFree(call.Args, index) {
				v.sstringConvExprs[conv] = true
			}
		}

		return true
	})
}

// callRegisteredTwin returns the function a call names directly when the twin registry lists it, else nil.
func (v *Visitor) callRegisteredTwin(call *ast.CallExpr) *types.Func {
	var ident *ast.Ident

	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return nil
	}

	fn, ok := v.info.Uses[ident].(*types.Func)

	if !ok || len(sstringTwinIndices(fn)) == 0 {
		return nil
	}

	return originFunc(fn)
}

// otherArgumentsCallFree reports whether every argument but args[index] executes no call, so none can
// write the source of a view passed at args[index] before the callee reads it.
func otherArgumentsCallFree(args []ast.Expr, index int) bool {
	for i, arg := range args {
		if i == index {
			continue
		}

		hasCall := false

		ast.Inspect(arg, func(n ast.Node) bool {
			if _, ok := n.(*ast.CallExpr); ok {
				hasCall = true
			}

			return !hasCall
		})

		if hasCall {
			return false
		}
	}

	return true
}

// allCaseLabelsSafe reports whether every case label in a switch body is a mutation-safe comparison
// operand (`sstringOtherOperandSafe`) and at least one real case label is present (a `default` clause,
// which has no labels, is allowed). This is the condition under which the switch's `string(x)` tag can
// be a zero-copy sstring view: the switch lowers to `==` comparisons (see markSStringSwitchConversions)
// and no label evaluated during matching can write the tag's source.
func (v *Visitor) allCaseLabelsSafe(body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}

	hasLabel := false

	for _, stmt := range body.List {
		caseClause, ok := stmt.(*ast.CaseClause)

		if !ok {
			return false
		}

		for _, label := range caseClause.List {
			if !v.sstringOtherOperandSafe(label) {
				return false
			}

			// The tag is read again for each label: `case string(r.change())` may write its bytes first.
			if call := v.unnamedByteSliceStringConv(label); call != nil && !isPureReadExpr(call.Args[0]) {
				return false
			}

			hasLabel = true
		}
	}

	return hasLabel
}

// sstringOtherOperandSafe reports whether `expr` — the operand ON THE OTHER SIDE of a comparison whose
// first operand is an unnamed `string(bytes)` conversion — is one that (a) the emitted stack-string
// comparison operators can handle and (b) cannot mutate the converted source before the comparison
// reads the zero-copy view. Three safe shapes: another `string(bytes)` conversion (also a view; the
// two compare as sstring == sstring); a string literal (`"…"u8`); or a PURE-READ plain-`string`
// expression — a variable, field, or index read, which executes no function call and so cannot write
// the buffer. A named string type is excluded (no operator against sstring). Anything with a call is
// rejected: `string(x) == f()` could see f mutate x between the (lazy) view and the compare.
func (v *Visitor) sstringOtherOperandSafe(expr ast.Expr) bool {
	if v.unnamedByteSliceStringConv(expr) != nil {
		return true
	}

	if isStringLiteralExpr(expr) {
		return true
	}

	if !isPureReadExpr(expr) {
		return false
	}

	t := v.info.TypeOf(expr)

	return t != nil && types.Identical(t, types.Typ[types.String])
}

// isPlainStringOperand reports whether `expr` is a string literal or an expression whose type is the
// built-in `string` exactly (not a named string type) — the operands an sstring can be compared
// against via its literal (u8), sstring, or mixed-@string comparison operators. Used for the
// named-local case, whose source is already proven never-written, so mutation ordering is moot and no
// purity check is needed.
func (v *Visitor) isPlainStringOperand(expr ast.Expr) bool {
	if isStringLiteralExpr(expr) {
		return true
	}

	t := v.info.TypeOf(expr)

	return t != nil && types.Identical(t, types.Typ[types.String])
}

// isPureReadExpr reports whether evaluating `expr` runs no function/method call, channel receive, or
// other side-effecting operation — so it cannot mutate anything, in particular the source buffer of a
// sibling `string(bytes)` view being compared against it. Conservative: only literals, identifiers,
// and reads composed of them (selector/index/slice/paren) qualify; a call or any other node fails.
func isPureReadExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BasicLit, *ast.Ident:
		return true
	case *ast.ParenExpr:
		return isPureReadExpr(e.X)
	case *ast.SelectorExpr:
		return isPureReadExpr(e.X)
	case *ast.IndexExpr:
		return isPureReadExpr(e.X) && isPureReadExpr(e.Index)
	case *ast.SliceExpr:
		return isPureReadExpr(e.X) &&
			(e.Low == nil || isPureReadExpr(e.Low)) &&
			(e.High == nil || isPureReadExpr(e.High)) &&
			(e.Max == nil || isPureReadExpr(e.Max))
	}

	return false
}

// unnamedByteSliceStringConv returns the CallExpr if expr is a `string(x)` conversion whose source x
// is an UNNAMED []byte — the form that can become a zero-copy sstring view — else nil. A []rune source
// must UTF-8-encode (an allocation), and a named []byte would need a two-hop cast C# will not chain.
func (v *Visitor) unnamedByteSliceStringConv(expr ast.Expr) *ast.CallExpr {
	call, ok := expr.(*ast.CallExpr)

	if !ok || len(call.Args) != 1 {
		return nil
	}

	if tv, ok := v.info.Types[call.Fun]; !ok || !tv.IsType() || !types.Identical(tv.Type, types.Typ[types.String]) {
		return nil
	}

	srcType := v.info.TypeOf(call.Args[0])

	if srcType == nil {
		return nil
	}

	if _, isNamed := types.Unalias(srcType).(*types.Named); isNamed {
		return nil
	}

	if slice, ok := srcType.Underlying().(*types.Slice); !ok {
		return nil
	} else if basic, ok := slice.Elem().Underlying().(*types.Basic); !ok || basic.Kind() != types.Uint8 {
		return nil
	}

	return call
}

func isStringLiteralExpr(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)

	return ok && lit.Kind == token.STRING
}

func isComparisonOp(op token.Token) bool {
	switch op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return true
	}

	return false
}

// ---- Heap boxing: acting on what the escape analysis above concluded ----
//
// The pass above DECIDES which identifiers need a heap box; the functions below act on that
// decision at emission time — asking whether a given identifier got one, and writing the C#
// declaration that creates it.
//
// identAddressTaken sits here beside objectAddressTaken and DELEGATES to it, so there is exactly
// one implementation of the walk and the two cannot drift apart.
//
// It asks for the directOnly sense — bare `&ident` only, never `&ident[i]` or `&ident.f` — and that
// narrowness is the point, not an omission. Its single caller is identHasHeapBox's INHERENTLY-HEAP
// branch, where `&s[i]` addresses the shared backing array and aliases correctly with no box;
// counting it would cost 40-odd hot stdlib helpers a per-call slice-header allocation for nothing.
// paramAddressTakenNeedsBox states the same policy for parameters, and says it mirrors this gate.
// Expressed as an argument, that agreement is visible; expressed as a missing case, it was not.

// identHasHeapBox reports whether the local behind obj is backed by a `Ꮡname` heap box.
// An escaping VALUE-type local always boxes. An INHERENTLY heap-allocated local (pointer/
// slice/map/chan/interface/func — already a reference, and blanket-marked escaping by the
// escape analysis) normally needs no box; it boxes only when its address is genuinely
// taken — by a capturing closure (a box-ref var: the closure writes through `&name` must
// reach the outer storage) or ANYWHERE in the current function (`zeroArray(&typ)` with
// `typ Type` — the `Ꮡ(typ)` copy-box fallback silently loses the callee's write through
// the pointer; dwarf zeroArray / InterfaceCasting replaceAnimal).
func (v *Visitor) identHasHeapBox(obj types.Object, identType types.Type) bool {
	// A pointer parameter whose own address is taken is boxed at entry (see addressTakenPointerParams).
	if v.pointerParamIsBoxedLocal(obj) {
		return true
	}

	if !v.identEscapesHeap[obj] {
		return false
	}

	if !isInherentlyHeapAllocatedType(identType) {
		return true
	}

	// An inherently-heap type (named slice/map/chan) is already a reference, so it is boxed only
	// when its address is genuinely needed: `&ident` taken, captured by-box in a closure, OR a
	// capture-mode pointer-receiver method is called on it (`frontier.Push(…)` with Push on
	// `*orderEventList`), which needs the ж overload's receiver box (CS1929 without it).
	return v.isLambdaBoxRefVar(obj) || v.identAddressTaken(obj) || v.isCaptureModeBoxIdent(obj) ||
		v.typeParamArrayElementAddressTaken(obj, identType)
}

// typeParamArrayElementAddressTaken reports whether obj is a type parameter's array (isTypeParamArray) whose element,
// or a field chain under one, has its address taken anywhere in the declaration that declares it: `&a[0]`,
// `&a[i].base.inner`. coreArrayElementBox spells that address through the box `Ꮡa`, so this is the reason the
// declaration must create the box; without it the address named a box nothing declared (CS0103). Memoized beside
// identAddressTaken, on the same per-object reasoning.
func (v *Visitor) typeParamArrayElementAddressTaken(obj types.Object, identType types.Type) bool {
	if !isTypeParamArray(identType) {
		return false
	}

	if taken, found := v.typeParamArrayAddressCache[obj]; found {
		return taken
	}

	taken := v.objectAddressTaken(obj, v.addressTakenScope(obj), false)

	if v.typeParamArrayAddressCache == nil {
		v.typeParamArrayAddressCache = make(map[types.Object]bool)
	}

	v.typeParamArrayAddressCache[obj] = taken
	return taken
}

// identAddressTaken reports whether the bare form `&ident` occurs for obj anywhere in the current
// function, including nested function literals. Only the bare form: this is objectAddressTaken's
// directOnly sense, scoped by addressTakenScope (the top-level declaration that declares obj: the
// current function declaration, or a package-level var initializer) and memoized, and it is the sense
// its one caller wants — see the section note above for why `&ident[i]` must not count here.
//
// The memo is what earns the wrapper. This runs per identifier OCCURRENCE during emission, while
// objectAddressTaken walks a whole function body per call, so calling straight through would turn
// a cached lookup into a repeated full-body walk for every mention of every inherently-heap local.
//
// Visitor.identAddressTakenCache is safe across functions WITHOUT being reset: the key is the
// *types.Object, and a given object belongs to exactly one declaration, so an entry left over from
// an earlier function can never be consulted while converting a later one. That is why the cache is
// only lazily created and never cleared.
func (v *Visitor) identAddressTaken(obj types.Object) bool {
	if taken, found := v.identAddressTakenCache[obj]; found {
		return taken
	}

	scope := v.addressTakenScope(obj)

	if scope == nil {
		return false
	}

	taken := v.objectAddressTaken(obj, scope, true)

	if v.identAddressTakenCache == nil {
		v.identAddressTakenCache = make(map[types.Object]bool)
	}

	v.identAddressTakenCache[obj] = taken
	return taken
}

// addressTakenScope answers the node identAddressTaken walks for obj: the top-level declaration of the file that
// declares obj. For a local of the function declaration being emitted that is v.currentFuncDecl; for a local of a
// package-level var initializer's function literal (`var fs = []func() string{func() string { var v any; set(&v);
// … }}`) it is the var's declaration (localFunctionDefine's proof walks the same node). v.currentFuncDecl cannot
// answer the second: while an initializer converts it is nil (visitFuncDecl clears it at the function's end; until
// 2026-12-09 it held the LAST function converted, which never contains obj). Before then identAddressTaken walked it
// regardless, so a pointer or interface local of such a literal (a slice, map, chan or func local too) never took
// its box: `&v` rendered the `Ꮡ(v)` copy box and the callee's write through it was lost (Go 42, the conversion
// <nil>; a `*int` local panicked on a nil dereference). A value local was unaffected, since identHasHeapBox boxes an
// escaping value local without asking. Returns nil (never a typed nil *ast.FuncDecl inside the interface, which
// objectAddressTaken's own `body == nil` check cannot see) when there is nothing to walk.
func (v *Visitor) addressTakenScope(obj types.Object) ast.Node {
	if obj == nil {
		return nil
	}

	if v.currentFuncDecl != nil && nodeContains(v.currentFuncDecl, obj.Pos()) {
		return v.currentFuncDecl
	}

	if v.astFile == nil || !obj.Pos().IsValid() {
		return nil
	}

	for _, decl := range v.astFile.Decls {
		if nodeContains(decl, obj.Pos()) {
			return decl
		}
	}

	return nil
}

// nodeContains reports whether pos lies within node's source range.
func nodeContains(node ast.Node, pos token.Pos) bool {
	return node.Pos() <= pos && pos < node.End()
}

// heapTypeDeclWithValue turns a zero-valued box declaration from convertToHeapTypeDecl(ident, false)
// (`ref var x = ref heap<T>(out var Ꮡx);`) into the one that boxes value (`ref var x = ref heap<T>(value,
// out var Ꮡx)`, golib's `heap<T>(T, out ж<T>)` overload), with no closing semicolon: the caller ends the
// statement as it ends an assignment. Every declaration form takes its `out` argument first, so the value
// goes in ahead of it.
func heapTypeDeclWithValue(decl, value string) string {
	at := strings.Index(decl, "(out ")

	if at < 0 {
		panic("heapTypeDeclWithValue: not a zero-valued heap declaration: " + decl)
	}

	return decl[:at+1] + value + ", " + strings.TrimSuffix(decl[at+1:], ";")
}

func (v *Visitor) convertToHeapTypeDecl(ident *ast.Ident, createNew bool) string {
	identType := v.info.TypeOf(ident)

	// The caller asks for a box that holds the zero value; the other form is assigned a value at once.
	holdsZero := createNew

	// Check both Defs and Uses maps
	obj := v.info.Defs[ident]

	if obj == nil {
		obj = v.info.Uses[ident]
	}

	// A per-iteration for-clause variable's CARRIER is a plain value: its heap box (if any) is
	// declared fresh inside the loop body each pass, never at the clause declaration site (see
	// forClausePerIterVars).
	if obj != nil && v.forPerIterVars[obj] {
		return ""
	}

	if obj != nil && !v.identHasHeapBox(obj, identType) {
		return ""
	}

	goTypeName := v.getScopeCheckedTypeName(identType)
	csIDName := v.getIdentName(ident)

	// If identifier is discarded, return empty string
	if csIDName == "_" {
		return ""
	}

	// The local's name is sanitized (a C# keyword such as `base`/`as`/`event` becomes `@base`…),
	// matching how it is referenced elsewhere. The box keeps the raw name with the Ꮡ prefix
	// (`Ꮡbase` is already a valid identifier and is how its address is emitted everywhere).
	varName := getSanitizedIdentifier(csIDName)

	// Handle array types. A SLICE (`[]T` — empty length) is NOT an array: it must fall
	// through to the generic path (`heap<slice<T>>`), or the boxed ref-local's type
	// mismatches every use (a `[]nint` local boxed as `heap<array<nint>>`, CS0029).
	if arrayLen := strings.Split(strings.TrimPrefix(goTypeName, "["), "]")[0]; strings.HasPrefix(goTypeName, "[") && arrayLen != "" {

		// Get array element type
		arrayType := v.qualifyPackageReferences(convertToCSTypeName(goTypeName[strings.Index(goTypeName, "]")+1:]))

		// A heap-boxed local array needs the SAME per-element construction the plain-local and
		// global paths already emit: `new array<array<int32>>(16)` fills its backing with
		// `default(array<int32>)`, whose inner length exists only in the Go type — every element
		// reports len 0 and the first indexed write panics (flate's `leafCounts [16][16]int32`,
		// which is boxed because `copy(leafCounts[i][:i], …)` slices an element). Only the
		// address-taken shapes reach here, so the plain length is unchanged for every element
		// type whose `default(T)` is already the correct Go zero value (arrayZeroValueArgs).
		arrayCtorArgs := v.arrayZeroValueArgs(arrayLen, identType)

		if v.options.preferVarDecl {
			if createNew {
				return fmt.Sprintf("ref var %s = ref %s(new array<%s>(%s), out var %s%s);", varName, v.heapIntrinsicName(), arrayType, arrayCtorArgs, AddressPrefix, csIDName)
			}

			return fmt.Sprintf("ref var %s = ref %s<array<%s>>(out var %s%s);", varName, v.heapIntrinsicName(), arrayType, AddressPrefix, csIDName)
		}

		if createNew {
			return fmt.Sprintf("ref array<%s> %s = ref %s(new array<%s>(%s), out %s<array<%s>> %s%s);", arrayType, varName, v.heapIntrinsicName(), arrayType, arrayCtorArgs, PointerPrefix, arrayType, AddressPrefix, csIDName)
		}

		return fmt.Sprintf("ref array<%s> %s = ref %s<array<%s>>(out %s%s);", arrayType, varName, v.heapIntrinsicName(), arrayType, AddressPrefix, csIDName)
	}

	csTypeName := v.qualifyPackageReferences(convertToCSTypeName(goTypeName))

	// An inherently heap-allocated type (interface/pointer/slice/map/chan/func) takes the
	// parameterless box form: `new Animal()` is invalid for an interface (CS0144), and the
	// reference-like zero value is exactly what `heap<T>(out …)` provides.
	if isInherentlyHeapAllocatedType(identType) {
		createNew = false
	}

	// `unsafe.Pointer` belongs in that set and the classifier cannot see it: go/types models it as a
	// BASIC kind, not a *types.Pointer, while golib models it as `Pointer : ж<uintptr>` — a CLASS
	// with no parameterless constructor. So `var x unsafe.Pointer` emitted
	// `heap(new @unsafe.Pointer(), …)`, which is CS1729 (reflect's all_test).
	//
	// Deliberately narrowed to THIS site rather than taught to isInherentlyHeapAllocatedType, which
	// has NINETEEN consumers spanning escape analysis, capture mode, star-expr deref, global
	// declarations, struct fields and IIFE prologues. Widening it there also flipped a
	// `ж<unsafe.Pointer>` deref from `.Value` to `.ValueSlot` in UnsafePointerReinterpret — a
	// project with no stdout comparison, so the change compiled and could not be shown correct.
	// The zero-value form is the whole of this defect; the rest of that surface is untouched.
	if basic, isBasic := identType.Underlying().(*types.Basic); isBasic && basic.Kind() == types.UnsafePointer {
		createNew = false
	}

	// An address-taken TYPE-PARAMETER local (`var z T; p := &z`), or a struct holding one by value, boxes the zero
	// typeParamZero builds, as the plain local does: `heap<T>(out …)` boxes golib's unchecked zero, a length-0
	// array for an array type argument, companion or not (arrayTypeArgZero.go). Only a box that holds the zero takes
	// it: the other form is assigned a value at once (heapTypeDeclWithValue folds `c := *p` into it).
	if zero := v.typeParamZero(identType); holdsZero && zero != "" {
		if v.options.preferVarDecl {
			return fmt.Sprintf("ref var %s = ref %s(%s, out var %s%s);", varName, v.heapIntrinsicName(), zero, AddressPrefix, csIDName)
		}

		return fmt.Sprintf("ref %s %s = ref %s(%s, out %s<%s> %s%s);", csTypeName, varName, v.heapIntrinsicName(), zero, PointerPrefix, csTypeName, AddressPrefix, csIDName)
	}

	// A box holding the nil POINTER to an array holds the typed nil that carries the lengths, as the unboxed local does
	// (visitArrayType's zero ladder): `heap(ж<array<int32>>.NilBoxOfDims(4L), out var Ꮡp)`, so
	// `reflect.TypeOf(&p).Elem().Elem()` reads the length. `heap<T>(out …)` would box the dims-less null.
	if nilArray := v.nilArrayPtrValueForTarget(identType); holdsZero && nilArray != "" {
		if v.options.preferVarDecl {
			return fmt.Sprintf("ref var %s = ref %s(%s, out var %s%s);", varName, v.heapIntrinsicName(), nilArray, AddressPrefix, csIDName)
		}

		return fmt.Sprintf("ref %s %s = ref %s(%s, out %s<%s> %s%s);", csTypeName, varName, v.heapIntrinsicName(), nilArray, PointerPrefix, csTypeName, AddressPrefix, csIDName)
	}

	// A box holding the nil DIRECTIONAL channel holds the directional nil factory, as the unboxed local does
	// (visitValueSpec's chan rung): `heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡc)`. `heap<T>(out …)` boxes the
	// unstamped default, which reflect reads as bidirectional, so a reflect Set of a `<-chan int` through `&c`
	// was refused. A channel with arrays on its element chain keeps the dims form below.
	if nilChan := v.chanDirNilValue(identType); holdsZero && nilChan != "" && len(zeroValueBoxDims(identType)) == 0 {
		if v.options.preferVarDecl {
			return fmt.Sprintf("ref var %s = ref %s(%s, out var %s%s);", varName, v.heapIntrinsicName(), nilChan, AddressPrefix, csIDName)
		}

		return fmt.Sprintf("ref %s %s = ref %s(%s, out %s<%s> %s%s);", csTypeName, varName, v.heapIntrinsicName(), nilChan, PointerPrefix, csTypeName, AddressPrefix, csIDName)
	}

	// A box holding the ZERO of a slice, map or channel with arrays on its element chain carries their
	// lengths (zeroValueBoxDims): `heap<T>(out var Ꮡx, 4L)` binds golib's `heap<T>(out ж<T>, params
	// long[])`. Only the zero-holding form: the other is folded into `heap<T>(value, out …)` by
	// heapTypeDeclWithValue, which has no dims overload, and a value carries its own lengths anyway.
	dimsArgs := ""

	if holdsZero {
		if dims := zeroValueBoxDims(identType); len(dims) > 0 {
			dimsArgs = ", " + dimsLiteralArgs(dims)
		}
	}

	// An ALIAS of an array type (`type vec = [4]int`) prints its own name, so the array branch above does not see it,
	// and `new vec()` would box an array of length 0. It takes the arguments the written-out type takes there.
	ctorArgs := ""

	if array, isArray := types.Unalias(identType).(*types.Array); isArray {
		ctorArgs = v.arrayZeroValueArgs(strconv.FormatInt(array.Len(), 10), array)
	}

	if v.options.preferVarDecl {
		if createNew {
			return fmt.Sprintf("ref var %s = ref %s(new %s(%s), out var %s%s);", varName, v.heapIntrinsicName(), csTypeName, ctorArgs, AddressPrefix, csIDName)
		}

		return fmt.Sprintf("ref var %s = ref %s<%s>(out var %s%s%s);", varName, v.heapIntrinsicName(), csTypeName, AddressPrefix, csIDName, dimsArgs)
	}

	if createNew && ctorArgs != "" {
		return fmt.Sprintf("ref %s %s = ref %s(new %s(%s), out %s<%s> %s%s);", csTypeName, varName, v.heapIntrinsicName(), csTypeName, ctorArgs, PointerPrefix, csTypeName, AddressPrefix, csIDName)
	}

	if createNew {
		return fmt.Sprintf("ref %s %s = ref %s(out %s<%s> %s%s);", csTypeName, varName, v.heapIntrinsicName(), PointerPrefix, csTypeName, AddressPrefix, csIDName)
	}

	return fmt.Sprintf("ref %s %s = ref %s<%s>(out %s%s%s);", csTypeName, varName, v.heapIntrinsicName(), csTypeName, AddressPrefix, csIDName, dimsArgs)
}

// isBoxedPointerLocal reports whether ident is a box-ref LOCAL of an inherently heap-allocated type
// (pointer/slice/map/chan/interface/func), or of unsafe.Pointer: exactly the case convertToHeapTypeDecl heap-boxes as a
// `ж<ж<T>>` because its address is taken inside a capturing closure. For such a box, `Ꮡm.Value` reads the
// HELD reference value (which may legitimately be nil), so emission must use `.ValueSlot` (no nil-deref
// panic) rather than the strict `.Value`. A deref'd pointer PARAMETER is excluded: its box wraps the
// pointed-to value, so `Ꮡp.Value` is a genuine dereference that must keep the strict nil check.
func (v *Visitor) isBoxedPointerLocal(ident *ast.Ident) bool {
	obj := v.info.ObjectOf(ident)

	if obj == nil || !v.isLambdaBoxRefVar(obj) {
		return false
	}

	// A deref'd pointer PARAMETER or RECEIVER is excluded: its box `Ꮡp` wraps the pointed-to value
	// (a `ж<T>`), so `Ꮡp.Value` is a genuine dereference that must keep the strict nil check. Only a
	// pointer/slice/map/... LOCAL gets a box that wraps the pointer value itself (a `ж<ж<T>>`), where
	// `.Value` is a non-dereferencing read of the held value. (identIsParameter misses the receiver,
	// which is not in the parameter list — varIsDerefdPointerParam covers both.)
	if v.varIsDerefdPointerParam(obj) {
		return false
	}

	return boxHoldsReference(v.getIdentType(ident))
}

// boxHoldsReference reports whether the heap box of a variable of type typ holds a C# reference that nil leaves null, so
// that reading the variable through its box is no dereference and takes `.ValueSlot`. Besides the inherently
// heap-allocated types that is unsafe.Pointer itself, a C# class; a defined type over it is a struct.
func boxHoldsReference(typ types.Type) bool {
	return isInherentlyHeapAllocatedType(typ) || isExactUnsafePointer(typ)
}

// isInherentlyHeapAllocatedType checks if the type is inherently heap allocated,
// i.e., a reference type that is not a stack allocated value type, e.g., maps,
// slices, channels, interfaces, functions, and pointers.
func isInherentlyHeapAllocatedType(typ types.Type) bool {
	switch typ.Underlying().(type) {
	case *types.Map, *types.Slice, *types.Chan, *types.Interface, *types.Signature, *types.Pointer:
		// Maps, slices, channels, interfaces, functions and pointers are reference types
		return true
	default:
		return false
	}
}

// isBuiltinCall reports whether call calls a Go builtin (append, copy, …), which golib implements
// without keeping its arguments.
func (v *Visitor) isBuiltinCall(call *ast.CallExpr) bool {
	fun := ast.Unparen(call.Fun)

	if ident, ok := fun.(*ast.Ident); ok {
		_, isBuiltin := v.info.ObjectOf(ident).(*types.Builtin)
		return isBuiltin
	}

	return false
}
