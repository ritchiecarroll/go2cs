// callerInliningAnalysis.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/build"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"
)

// computeNoInliningClosure identifies every package-scope function declaration that must be
// emitted [MethodImpl(NoInlining)] to keep runtime.Caller/runtime.Callers' skip-counted frame
// walk truthful under any JIT tiering configuration — not just the function whose body directly
// calls one of them, but every THIN FORWARDER (a body of exactly one statement, a call to another
// same-package function) that transitively reaches one. flag.FlagSet.Set -> .set is the measured
// case: set directly calls runtime.Caller(2) and needs the attribute on its own account, but Set
// itself never mentions runtime.Caller at all — it is still part of the frame chain the skip count
// assumes exists, and a Release-tier JIT inlines a single-statement forwarder like Set eagerly,
// which is exactly what silently shifts the count and turns a real file:line into "?:0". Confirmed
// by hand-marking both functions and re-running the failing test under Release+TieredCompilation=0
// (docs/phase4/MAILBOX.md, i9, 2026-08-30): marking set alone did not clear it, marking both did.
//
// Scope is deliberately "thin forwarder", not "every transitive caller": a function is only ever a
// risk here because it is SMALL enough for the JIT to want to inline it, and a body of one
// statement is the shape that risk is concentrated in. A large function that happens to call into
// this chain would not have been inlined anyway, so leaving it unmarked costs nothing and keeps
// the attribute from spreading past the functions that actually need it — the corpus-wide
// blast-radius this census measures is the cost the dispatch asked to see.
//
// moduleScope (see callerPathClosureApplies) adds the CALLER PATH CLOSURE for a package outside the
// standard library: every function on a same-package call path, of any length,
// up to a function that calls runtime.Caller/Callers (callsRuntimeCaller). logrus is the measured
// case: getCaller's runtime.Callers(minimumCallerDepth, ...) assumes a fixed frame count up to
// Entry.Info, the Release TieredCompilation=0 JIT inlines the small Info -> Log -> logArgs bodies (Log is
// an if, so not thin, and the skip is a package var, so no window), and the reported caller lands one
// frame too far out. Not the standard library: the same rule there measured +189 functions and no std
// failure needs it (ROOT 3 census, 2026-10-06). Never an init function: the runtime runs it in declaration
// order, no Go code calls it, and its reported name reads right unmarked -- the same reason std stays out.
func computeNoInliningClosure(files []FileEntry, pkg *types.Package, info *types.Info, moduleScope bool, loaded *packages.Package) map[types.Object]bool {
	seed := map[types.Object]bool{}
	// dynamicForwarders collects the moduleScope declarations whose own body makes a DYNAMIC call (see
	// makesDynamicCall); they join before the fixed point -- THE DYNAMIC-CALL FORWARDER below.
	var dynamicForwarders []types.Object
	// skipCarriers finds the functions, this package's and its imports', that hand one of their parameters to
	// runtime.Caller/Callers as the skip -- THE CROSS-PACKAGE SKIP CARRIER below.
	skipCarriers := newSkipCarriers(files, pkg, info, loaded)
	// foreignForwards collects the moduleScope thin forwarders (and, keyed by the target alone, the func literals)
	// whose target is declared in ANOTHER package -- THE CROSS-PACKAGE THIN FORWARDER below.
	type foreignForward struct {
		obj    types.Object
		target types.Object
	}
	var foreignForwards []foreignForward
	// forwarderTarget[fn] = the function fn's single statement forwards to, when fn's body has
	// exactly that shape. Built once per package; the fixed-point loop below only ever reads it.
	forwarderTarget := map[types.Object]types.Object{}
	// opaqueForwarders collects the function-adapter-shaped declarations found along the way (see
	// callsOpaqueFuncValue) whose disposition depends on whether the PACKAGE has a direct
	// runtime.Caller/Callers user anywhere — decided only after every file has been walked, since
	// that user can be declared in a LATER file than an adapter it needs to protect (io's
	// writerFunc.Write precedes TestMultiWriterSingleChainFlatten in multi_test.go's own
	// declaration order, so gating inline mid-walk would miss it).
	var opaqueForwarders []types.Object
	// thinAllocators collects the single-allocation declarations (see isThinAllocator), each with
	// whether it was declared in a _test.go file, because its disposition depends on whether the
	// package READS THE HEAP PROFILE (readsHeapProfile) -- decided after the walk, like the opaque
	// forwarders above.
	type thinAllocator struct {
		obj    types.Object
		inTest bool
	}
	var thinAllocators []thinAllocator
	// directed collects the declarations Go's own source marks //go:noinline. They join the set only
	// after the fixed point below, so a thin forwarder TO one does not join (the directive protects
	// that one frame, not its callers), and they never count as the package's Caller/Callers user the
	// opaque-forwarder gate asks about.
	var directed []types.Object
	// launchers collects the declarations whose OWN body executes a `go` statement -- each is the
	// creator golib names for that goroutine. They join after the fixed point, like directed, so a
	// caller of one never joins (the creator is the frame executing the `go`, not its callers), and
	// they never count as the Caller/Callers user the opaque-forwarder gate asks about.
	var launchers []types.Object
	// genericFuncs collects the GENERIC declarations: one that directly calls a seeded thin allocator
	// joins the set once the allocators are decided (see callsSeededThinAllocator below).
	type genericFunc struct {
		obj  types.Object
		body *ast.BlockStmt
	}
	var genericFuncs []genericFunc
	// callers[g] = the package-scope declarations whose OWN body calls g (a closure's calls are its own
	// frame), and windows = the constant-skip runtime.Caller/Callers sites with the deepest caller depth
	// each one SKIPS -- see runtimeCallerSkipWindow. Recorded for every declaration, seeds included,
	// since a skipped frame can sit anywhere in the call graph.
	callers := map[types.Object]map[types.Object]bool{}
	type skipWindow struct {
		obj   types.Object
		depth int64
	}
	var windows []skipWindow
	// paramSkips[g] = g's runtime.Caller/Callers calls whose skip is one of g's own parameters (see
	// runtimeCallerParamSkips), and bodies = every declaration's body, walked after the files for the
	// same-package call sites that pass such a parameter a constant -- see THE PARAMETER-CARRIED WINDOW.
	paramSkips := map[types.Object][]paramSkip{}
	var bodies []declBody
	// callerUsers and initFuncs feed the caller path closure (moduleScope only), applied after the walk because a
	// path's callers can be declared in any file.
	callerUsers := map[types.Object]bool{}
	initFuncs := map[types.Object]bool{}
	// literals are the func literals of a package outside the standard library, each a frame of its own in the
	// windows below (callerLiteral).
	var literals []callerLiteral
	// decorators collects the SMALL declarations that call testing's decorating API directly (see
	// callsTestingDecorator). They join after the opaque-forwarder gate, so a test package's helpers do not
	// switch that gate on, and before the fixed point, so a thin forwarder to a helper chains as usual.
	var decorators []types.Object

	for _, entry := range files {
		if entry.file == nil {
			continue
		}
		inTest := strings.HasSuffix(entry.filePath, "_test.go")

		if moduleScope {
			for _, literal := range callerLiterals(entry.file) {
				literals = append(literals, literal)

				if callsRuntimeCaller(info, literal.lit.Body) || skipCarriers.calledFromAnotherPackage(info, pkg, literal.lit.Body) {
					callerUsers[literal] = true
				}

				if makesDynamicCall(info, literal.lit.Body) {
					dynamicForwarders = append(dynamicForwarders, literal)
				}
			}
		}

		for _, decl := range entry.file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name == nil || fn.Body == nil {
				continue
			}
			obj := info.ObjectOf(fn.Name)
			if obj == nil {
				continue
			}

			if hasNoinlineDirective(fn.Doc) {
				directed = append(directed, obj)
			}

			if executesGoStatement(fn.Body) {
				launchers = append(launchers, obj)
			}

			if fn.Type.TypeParams != nil {
				genericFuncs = append(genericFuncs, genericFunc{obj: obj, body: fn.Body})
			}

			recordSamePackageCallees(info, pkg, obj, fn.Body, callers)

			if depth, ok := runtimeCallerSkipWindow(info, fn.Body); ok {
				windows = append(windows, skipWindow{obj: obj, depth: depth})
			}

			if skips := runtimeCallerParamSkips(info, fn); len(skips) > 0 {
				paramSkips[obj] = skips
			}

			bodies = append(bodies, declBody{obj: obj, body: fn.Body})

			if moduleScope {
				if callsRuntimeCaller(info, fn.Body) {
					callerUsers[obj] = true
				}

				// An init is never selected: the runtime runs it, no Go code calls it, and its reported name
				// already reads right unmarked (InitFrameNames).
				if fn.Recv == nil && fn.Name.Name == "init" {
					initFuncs[obj] = true
				}

				if !(fn.Recv == nil && fn.Name.Name == "init") {
					if makesDynamicCall(info, fn.Body) {
						dynamicForwarders = append(dynamicForwarders, obj)
					}

					if skipCarriers.calledFromAnotherPackage(info, pkg, fn.Body) {
						seed[obj] = true
						callerUsers[obj] = true
					}

					// A carrier's own frame is one of those its skip counts (zap's Take passes Capture skip+1).
					if carrier, ok := obj.(*types.Func); ok && len(skipCarriers.params(carrier)) > 0 {
						seed[obj] = true
					}

					if target := thinForwarderTargetIn(info, pkg, fn.Body, true); target != nil && target.Pkg() != pkg {
						foreignForwards = append(foreignForwards, foreignForward{obj: obj, target: target})
					}
				}
			}

			if callsSkipCountedRuntimeCaller(info, fn.Body) || callsSkipCountedWalker(info, fn.Body) {
				seed[obj] = true
				continue
			}

			if callsTestingDecorator(info, fn.Body) && isSmallCallerBody(fn.Body) {
				decorators = append(decorators, obj)
				continue
			}

			if target := thinForwarderTarget(info, pkg, fn.Body); target != nil {
				forwarderTarget[obj] = target
				continue
			}

			if callsOpaqueFuncValue(info, fn.Body) {
				opaqueForwarders = append(opaqueForwarders, obj)
				continue
			}

			if isThinAllocator(info, fn.Body) {
				thinAllocators = append(thinAllocators, thinAllocator{obj: obj, inTest: inTest})
			}
		}
	}

	// The SKIP WINDOW: every in-package caller at a depth a constant-skip runtime.Caller/Callers SKIPS keeps
	// its frame, whatever its shape -- the thin-forwarder fixed point below only reaches one-statement
	// bodies. net/http's ServeMux is the measured case: registerErr's runtime.Caller(3) skips register (an
	// if with a panic) and Handle (an if/else), the Release TieredCompilation=0 JIT inlined one of them, and
	// TestRegisterErr's "registered at" landed on testing.tRunner (10/10 at TC0, 0/10 tiered). Only SKIPPED
	// depths: the reported frame and everything above it are the caller's code, and marking the first
	// reported frame too measured +167 std functions the JIT never inlines (a std census put the window
	// itself at +7 per target: net/http's 5 and internal/reflectlite's flag.mustBeExported/mustBeAssignable).
	// Seeded before the fixed point, so a thin forwarder to a window frame chains as usual.
	//
	// Outside the standard library this window and the three below also see a func literal, and a caller that reaches
	// the function through a function value or an interface method (withDynamicCallers), found only when one asks.
	windowCallers := sync.OnceValue(func() map[types.Object]map[types.Object]bool {
		if !moduleScope {
			return callers
		}

		return withDynamicCallers(files, pkg, info, callers, literals)
	})

	for _, window := range windows {
		for _, caller := range callersWithinDepth(window.obj, window.depth, windowCallers()) {
			seed[caller] = true
		}
	}

	// THE PARAMETER-CARRIED WINDOW (COORD ruling 2026-10-24, G's seat): the skip window above is sized by
	// a CONSTANT skip, so a skip carried by a PARAMETER sized nothing, and only its direct user was seeded.
	// log is the measured case: output calls runtime.Caller(calldepth), and the constant 2 lives at its 18
	// callers. The six single-statement Print* joined as thin forwarders, but the 2- and 3-statement Fatal*
	// and Panic* did not, and the linux Release TieredCompilation=0 JIT inlined Fatalf into TestCallDepth's
	// one-line closure: the reported line moved to the closure's caller (FAIL untiered, PASS tiered, PASS
	// untiered with DOTNET_JitNoInline=1). ONE step, per call site: a declaration whose own body passes a
	// constant k to such a parameter of a same-package function sits at depth 1 below that function's
	// frame, so it keeps its frame when k skips depth 1, and its callers within the remaining depth keep
	// theirs too. A function that hands its own parameter on, as log.Output does with calldepth+1, carries the skip
	// one frame further, and the constant is looked for at its callers (handOnParamSkips, J635). Any other argument
	// opens nothing, and no fact crosses the package.
	handOnParamSkips(files, info, pkg, paramSkips)

	// The frame of each function that takes a skip is one the skip counts.
	for obj := range paramSkips {
		seed[obj] = true
	}

	for _, d := range bodies {
		for _, depth := range paramSkipCallDepths(info, pkg, d.body, paramSkips) {
			seed[d.obj] = true

			if depth > 1 {
				for _, caller := range callersWithinDepth(d.obj, depth-1, windowCallers()) {
					seed[caller] = true
				}
			}
		}
	}

	// The CALLER PATH CLOSURE (moduleScope only -- see this function's doc comment): walk upward over
	// every same-package caller from each function that calls runtime.Caller or runtime.Callers, and mark what is on
	// the way, of any size. Only bodies of at most three statements with no loop or switch were marked at first, on the
	// reading that the JIT inlines no other. With its profile, .NET's normal mode, it does: a function with a loop
	// around its one call lost its frame after some hundred calls (.NET 10.0.15, J635).
	if len(callerUsers) > 0 {
		onPath := map[types.Object]bool{}
		var queue []types.Object

		for user := range callerUsers {
			onPath[user] = true
			queue = append(queue, user)
		}

		for len(queue) > 0 {
			fn := queue[0]
			queue = queue[1:]

			for caller := range windowCallers()[fn] {
				if onPath[caller] {
					continue
				}

				onPath[caller] = true
				queue = append(queue, caller)

				if !initFuncs[caller] {
					seed[caller] = true
				}
			}
		}
	}

	// A thin allocator is marked ONLY in a package that reads the heap profile, and the reader must
	// be where the allocator is emitted: a PRODUCTION allocator needs a PRODUCTION reader. A -tests
	// conversion walks production and test files together, so gating a production allocator on a
	// test file's reader would emit it differently from the -stdlib conversion of the same file --
	// a standing closure shape every sweep would then have to restore.
	if len(thinAllocators) > 0 {
		productionReads := readsHeapProfile(files, info, false)
		anyReads := productionReads || readsHeapProfile(files, info, true)
		seededAllocators := map[types.Object]bool{}
		for _, a := range thinAllocators {
			if productionReads || (a.inTest && anyReads) {
				seed[a.obj] = true
				seededAllocators[a.obj] = true
			}
		}

		// A GENERIC function that directly calls a seeded thin allocator is marked too, before the
		// fixed point so a thin forwarder to it chains as usual. Its specialized instantiation is small
		// and the JIT inlines it under the Release TieredCompilation=0 default, so its frame vanishes
		// from the allocation's stack: runtime/pprof's TestGenericsInlineLocations read
		// TestGenericsInlineLocations;storeAlloc with both nonRecursiveGenericAllocFunction frames gone.
		// Generic callers only (a census of the heap-profile-reading packages found 4, all in test
		// files): a non-generic direct caller there is a large Test* body the JIT does not inline, so
		// marking it would add emission without keeping a frame. The allocator's own gate decides
		// production versus test, so a production caller is emitted identically by -stdlib and -tests.
		if len(seededAllocators) > 0 {
			for _, g := range genericFuncs {
				if callsSeededThinAllocator(info, g.body, seededAllocators) {
					seed[g.obj] = true
				}
			}
		}
	}

	// An opaque forwarder is marked ONLY in a package that already has a direct
	// runtime.Caller/Callers user somewhere — see callsOpaqueFuncValue's doc comment for why an
	// unconditional mark is wrong (net/http's HandlerFunc.ServeHTTP is the same shape and has
	// nothing to do with frame counting).
	if len(seed) > 0 {
		for _, obj := range opaqueForwarders {
			seed[obj] = true
		}
	}

	for _, obj := range decorators {
		seed[obj] = true
	}

	// THE DYNAMIC-CALL FORWARDER (moduleScope only; COORD ruling 2026-12-15, P4's class A seat): every function
	// above marks a frame on a path to runtime.Caller/Callers through DIRECT calls, but a path can also run through
	// an interface method or a function value, whose callee no per-package walk can see. logr is the measured case:
	// Logger.Info guards, then forwards through l.sink.Info, and the LogSink (funcr, textlogger, klog's sinks, in
	// packages logr never imports) skips Logger.Info's frame by a fixed count; the Release TieredCompilation=0 JIT
	// inlined Logger.Info, and the reported caller landed one frame too far out (k8s.io/klog/v2
	// TestCallDepthLogr*, logr/funcr; ~300 client-go-closure verdicts). So a function or a
	// func literal whose own body makes a dynamic call keeps its frame. One with a loop, a switch, a defer or a func
	// literal in it did not at first, as a body the JIT does not inline; .NET 10 inlines it once its profile says it is
	// worth it, and the sink then named another line (J637). The standard library is out by moduleScope. Before the
	// fixed point, so a thin same-package forwarder to one chains as usual.
	for _, obj := range dynamicForwarders {
		seed[obj] = true
	}
	// A literal called on the spot, or deferred, is reached through a delegate, whose Invoke carries no mark: what is
	// kept for the caller of a marked method is not for the caller of a marked literal. So that function or literal is
	// marked as well, from the inside out.
	if moduleScope {
		callsMarkedLiteral := func(body *ast.BlockStmt) bool {
			found := false

			ast.Inspect(body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok && seed[callerLiteral{lit: lit}] {
						found = true
					}
				}

				_, isLit := n.(*ast.FuncLit)

				return !isLit && !found
			})

			return found
		}

		for changed := true; changed; {
			changed = false

			for _, literal := range literals {
				if !seed[literal] && callsMarkedLiteral(literal.lit.Body) {
					seed[literal] = true
					changed = true
				}
			}
		}

		for _, d := range bodies {
			if !seed[d.obj] && !initFuncs[d.obj] && callsMarkedLiteral(d.body) {
				seed[d.obj] = true
			}
		}
	}

	// THE CALL-DEPTH WINDOW (moduleScope only; COORD ruling 2026-12-16, arm A4' of P4's class A seat): a frame
	// count that reaches its sink through logr's (Logger).WithCallDepth instead of runtime.Caller -- see
	// callDepthAnalysis. Before the fixed point, so a thin forwarder to a marked frame chains as usual.
	if moduleScope {
		_, callDepthSeeds := callDepthAnalysis(files, pkg, info, loaded, literals, windowCallers)

		for _, obj := range callDepthSeeds {
			seed[obj] = true
		}
	}

	// THE CROSS-PACKAGE THIN FORWARDER (moduleScope only; P4's class A seat): the fixed point below follows a
	// forwarder to a SAME-package target only, so a thin forwarder to a function ANOTHER package marks -- logr's
	// Logger.Info, zap's Logger.Info -- was left free for the optimizing JIT to inline or, in tail position, to
	// erase by a tail call, and the frame the callee reports was gone (behavioral CallerViaInterface: a func
	// literal `func() string { return l.Info(msg) }` read its caller's line at TieredCompilation=0, and the
	// same line with DOTNET_TailCallOpt=0 read right). The imported target joins the set as a key of its own when
	// its package marks it (importedNoInliningSet), so the fixed point chains to it and litNoInliningPrefix marks a
	// literal of the same shape. Standard-library packages are out by moduleScope, so std emission is unchanged.
	if moduleScope && loaded != nil {
		for _, forward := range foreignForwards {
			if target, ok := forward.target.(*types.Func); ok && importedNoInliningSet(loaded, target.Pkg())[target.Origin()] {
				seed[target] = true
				forwarderTarget[forward.obj] = target
			}
		}

		for _, entry := range files {
			if entry.file == nil {
				continue
			}

			ast.Inspect(entry.file, func(n ast.Node) bool {
				lit, ok := n.(*ast.FuncLit)

				if !ok || lit.Body == nil {
					return true
				}

				if target, ok := thinForwarderTargetIn(info, pkg, lit.Body, true).(*types.Func); ok && target.Pkg() != pkg &&
					importedNoInliningSet(loaded, target.Pkg())[target.Origin()] {
					seed[target] = true
				}

				return true
			})
		}
	}

	// Fixed point: a forwarder whose target just joined the set joins it too, which can chain
	// (a forwarder to a forwarder to the Caller-calling function). Bounded by the package's own
	// function count, so this always terminates.
	for changed := true; changed; {
		changed = false
		for fn, target := range forwarderTarget {
			if seed[fn] {
				continue
			}
			if seed[target] {
				seed[fn] = true
				changed = true
			}
		}
	}

	for _, obj := range directed {
		seed[obj] = true
	}

	// THE GO CREATOR: golib names a goroutine's creator (Go's gp.gopc, printed as `created by <func>`)
	// by walking the launching thread's stack, so the function executing the `go` must keep its frame.
	// Under the Release TieredCompilation=0 JIT it was elided two ways: inlined into its caller, or --
	// for a `go` in tail position -- replaced by an opportunistic tail call into goǃ. Measured
	// 2026-10-01: unique's map-cleanup goroutine read `created by sync.(*Once).doSlow` on net/http at
	// TC0 (runtime.unique_runtime_registerUniqueMapCleanup, reached behind a delegate invoke, tail-called
	// its trailing goǃ). A probe at TC0 showed [MethodImpl(NoInlining)] suppresses BOTH mechanisms, on a
	// method and on a C# lambda or local function alike (correcting the earlier sizing claim that it
	// could not reach a tail call). Func literals take the same rule in litNoInliningPrefix.
	for _, obj := range launchers {
		seed[obj] = true
	}

	// THE TAIL-CALLED FUNCTION VALUE (the tail-call seat's lever B, G 2026-10-25): Go never tail-calls, the optimizing
	// JIT does, and a frame erased by a tail call is as gone as an inlined one. A callee that observes its caller is
	// protected from its own side (go2cs-gen writes [DynamicSecurityMethod] beside every no-inline mark), but not when
	// it is reached through a FUNCTION VALUE: the call's exact callee is then the delegate's Invoke, which carries no
	// mark. So the CALLER keeps its frame instead: a [MethodImpl(NoInlining)] method makes no implicit tail call (measured
	// on linux/amd64 for direct, delegate and lambda shapes). testing's TestTBHelper is the measured case: testHelper
	// ends `genericIntHelper(t, "GenericInt")`, a package var holding genericHelper[int], whose t.Helper names
	// testHelper's line; on linux the tail call erased testHelper and the record named its caller. The marks go on the
	// function VALUES first (a *types.Var key in this same map, which no declaration lookup can collide with), so a func
	// literal's tail call is judged by the same entry (litNoInliningPrefix).
	markTailCalledObservingValues(files, info, pkg, bodies, seed)

	return seed
}

// declBody is one package-scope function declaration and its body, as computeNoInliningClosure walks them.
type declBody struct {
	obj  types.Object
	body *ast.BlockStmt
}

// observesCaller reports whether a body, as a frame of its own, makes its CALLER's frame part of what Go reports: it
// calls runtime.Caller/Callers with a counted skip, a skip-counted walker, or testing's Helper, which makes every record
// it writes name its caller. A body that only calls t.Errorf, t.Log or t.Run is not one: those name the body's OWN line,
// so its caller's frame is not reported (measured, 2026-10-25: the decorator set would have marked 139 test sites where
// Helper and the runtime walkers mark the census's 60).
func observesCaller(info *types.Info, body *ast.BlockStmt) bool {
	return body != nil && (callsSkipCountedRuntimeCaller(info, body) || callsSkipCountedWalker(info, body) || callsTestingHelper(info, body))
}

// callsTestingHelper reports whether body itself (a nested *ast.FuncLit is a frame of its own) calls testing's Helper on
// one of the decorating receivers (callsTestingDecorator's scope, narrowed to the one method that names the CALLER).
func callsTestingHelper(info *types.Info, body *ast.BlockStmt) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok {
			return true
		}

		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

		if !ok {
			return true
		}

		callee, ok := info.Uses[sel.Sel].(*types.Func)

		if !ok || callee.Pkg() == nil || callee.Pkg().Path() != "testing" || callee.Name() != "Helper" {
			return true
		}

		if sig, ok := callee.Type().(*types.Signature); ok && sig.Recv() != nil && testingDecoratorReceivers[testingReceiverName(sig.Recv().Type())] {
			found = true
		}

		return !found
	})

	return found
}

// tailCall is the call a body ends with: its last statement is the call, or returns exactly that call's result.
func tailCall(body *ast.BlockStmt) *ast.CallExpr {
	if body == nil || len(body.List) == 0 {
		return nil
	}

	switch stmt := body.List[len(body.List)-1].(type) {
	case *ast.ExprStmt:
		call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
		return call
	case *ast.ReturnStmt:
		if len(stmt.Results) == 1 {
			call, _ := ast.Unparen(stmt.Results[0]).(*ast.CallExpr)
			return call
		}
	}

	return nil
}

// tailCallsObservingValue reports whether body ends with a call through a function VALUE that marked records as
// reaching a caller-observing target (markTailCalledObservingValues).
func tailCallsObservingValue(info *types.Info, body *ast.BlockStmt, marked map[types.Object]bool) bool {
	call := tailCall(body)

	if call == nil {
		return false
	}

	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)

	if !ok {
		return false
	}

	value, ok := info.Uses[ident].(*types.Var)

	return ok && marked[value]
}

// markTailCalledObservingValues marks, in seed, every function VALUE whose static target observes its caller -- a
// package-level var whose initializer names a declaration of this package that observesCaller or already keeps its
// frame (seed), and a local var assigned a func literal that observesCaller -- and then every declaration whose LAST
// statement calls through one. Deliberately narrow: a value with no static target is not judged, and a call through an
// interface method is not either (a census of std, 2026-10-25: 922 function-value and 528 interface tail calls in all,
// of which 60 reach a caller-observing static target -- the BOARD row's broad rule is post-publish).
func markTailCalledObservingValues(files []FileEntry, info *types.Info, pkg *types.Package, bodies []declBody, seed map[types.Object]bool) {
	bodyOf := map[types.Object]*ast.BlockStmt{}

	for _, entry := range bodies {
		bodyOf[entry.obj] = entry.body
	}

	observing := func(target types.Object) bool {
		if target == nil || target.Pkg() != pkg {
			return false
		}

		return seed[target] || observesCaller(info, bodyOf[target])
	}

	marked := false

	for _, entry := range files {
		if entry.file == nil {
			continue
		}

		for _, decl := range entry.file.Decls {
			gen, ok := decl.(*ast.GenDecl)

			if !ok || gen.Tok != token.VAR {
				continue
			}

			for _, spec := range gen.Specs {
				value, ok := spec.(*ast.ValueSpec)

				if !ok || len(value.Values) != len(value.Names) {
					continue
				}

				for i, name := range value.Names {
					if variable, ok := info.Defs[name].(*types.Var); ok && observing(namedFunction(info, value.Values[i])) {
						seed[variable] = true
						marked = true
					}
				}
			}
		}

		ast.Inspect(entry.file, func(n ast.Node) bool {
			assign, ok := n.(*ast.AssignStmt)

			if !ok || len(assign.Lhs) != len(assign.Rhs) {
				return true
			}

			for i, lhs := range assign.Lhs {
				ident, isIdent := lhs.(*ast.Ident)
				literal, isLiteral := ast.Unparen(assign.Rhs[i]).(*ast.FuncLit)

				if !isIdent || !isLiteral || !observesCaller(info, literal.Body) {
					continue
				}

				object := info.Defs[ident]

				if object == nil {
					object = info.Uses[ident]
				}

				if variable, ok := object.(*types.Var); ok {
					seed[variable] = true
					marked = true
				}
			}

			return true
		})
	}

	if !marked {
		return
	}

	for _, entry := range bodies {
		if tailCallsObservingValue(info, entry.body, seed) {
			seed[entry.obj] = true
		}
	}
}

// namedFunction is the declaration an initializer names, through an instantiation (`genericHelper[int]`) or a
// package qualifier; nil for anything else.
func namedFunction(info *types.Info, expr ast.Expr) types.Object {
	switch e := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return namedFunction(info, e.X)
	case *ast.IndexListExpr:
		return namedFunction(info, e.X)
	case *ast.Ident:
		if function, ok := info.Uses[e].(*types.Func); ok {
			return function
		}
	case *ast.SelectorExpr:
		if function, ok := info.Uses[e.Sel].(*types.Func); ok {
			return function
		}
	}

	return nil
}

// executesGoStatement reports whether body ITSELF executes a `go` statement -- one not inside a nested
// func literal, which is its own frame and so its own creator. A literal that is the `go` statement's
// callee (`go func() { ... }()`) is the goroutine's body, not a creator, and is not descended into.
func executesGoStatement(body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}

	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.GoStmt:
			found = true
			return false
		}

		return true
	})

	return found
}

// hasNoinlineDirective reports whether a declaration's doc comment carries Go's `//go:noinline`. Go's
// compiler then keeps the function's own frame, and Go code relies on that frame: runtime's
// TestRuntimePanic needs unexportedPanicForTesting's frame to exist when its index panic is raised, so
// panicCheck1 sees package runtime (golib's RuntimePanicCheck), and under the Release TieredCompilation=0
// default the JIT otherwise inlines it into the caller and the fatal becomes a recoverable panic.
func hasNoinlineDirective(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}

	for _, comment := range doc.List {
		if comment.Text == "//go:noinline" {
			return true
		}
	}

	return false
}

// skipCountedWalkers are the stack walkers whose recorded frames include their CALLER's, keyed by package
// path and name: the runtime's own skip-counting walkers -- `callers` and `gcallers` (hand-owned over the
// managed walk, captureCallers) and `saveblockevent` (hand-owned, forwarding its skip to callers) -- and
// the frame-LISTING walkers a Go program calls, `runtime.Stack`, `runtime/debug.Stack` and
// `runtime/debug.PrintStack`, whose printed traceback starts at their caller's frame. runtime/debug's
// TestStack is the measured frame-listing case: its one-line `(*T).ptrmethod` / `T.method` forwarders into
// debug.Stack vanished from the traceback, and hand-marking both [MethodImpl(NoInlining)] brought both
// frames back (G, 2026-09-28, linux). `runtime.unlock2` (hand-owned) walks too: its contended-unlock
// record captures the mutex-profile stack with a fixed skip of 3 (recordUnlock's frame, unlock2,
// unlockWithRank) so the stack starts at runtime.unlock, and under Release TieredCompilation=0 the JIT
// inlined the thin unlockWithRank/unlock forwarders and the record lost runtime.unlock (census A3,
// GolibTests RuntimeLockProfileTests). A test extends the set copy-on-write to stand a fixture package in.
var skipCountedWalkers = map[string]bool{
	"runtime.callers":          true,
	"runtime.gcallers":         true,
	"runtime.saveblockevent":   true,
	"runtime.unlock2":          true,
	"runtime.Stack":            true,
	"runtime/debug.Stack":      true,
	"runtime/debug.PrintStack": true,
}

// callsSkipCountedWalker reports whether body calls one of skipCountedWalkers directly. Such a function
// is the HOP nearest the walk: its own frame is one of the Go frames the skip it passes counts, so a JIT
// that inlines it removes a counted frame and every stack the walk records starts one real frame too
// high -- the rule captureCallers states for runtime's own entry points (managed_impl.cs: "an inlined hop
// would silently shift every answer by one"). The converted runtime.blockevent is the measured case:
// runtime/pprof's TestBlockProfileBias read [TestBlockProfileBias, tRunner] where Go reads
// [blockFrequentShort, TestBlockProfileBias, tRunner], and hand-marking blockevent [MethodImpl(NoInlining)]
// alone restored the frame and passed the test (G, 2026-09-28, linux). runtime.mutexevent is the same
// shape, one hop over the same walker.
func callsSkipCountedWalker(info *types.Info, body *ast.BlockStmt) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isLit := n.(*ast.FuncLit); isLit {
			return false // a literal's calls belong to the literal's own frame
		}

		call, ok := n.(*ast.CallExpr)

		if !ok {
			return true
		}

		var ident *ast.Ident

		switch fun := ast.Unparen(call.Fun).(type) {
		case *ast.Ident:
			ident = fun
		case *ast.SelectorExpr:
			ident = fun.Sel
		}

		if ident == nil {
			return true
		}

		if callee, ok := info.Uses[ident].(*types.Func); ok && callee.Pkg() != nil && skipCountedWalkers[callee.Pkg().Path()+"."+callee.Name()] {
			found = true
		}

		return !found
	})

	return found
}

// testingDecorators are the methods of Go's testing API (on T, B, F, common and the TB interface) whose record
// names its CALLER's file:line, or that mark their caller as a helper: Go's (*common).log decorates every record
// with callSite(3) -- skipping callSite, log and the public method -- so the frame it names is the one that
// called Log, Error, Fatal or Skip; and Helper records its caller's function, which frameSkip then steps over.
// The hand-owned host walks the same frames (TestExecution.LogFromCaller, Helper), so a JIT that inlines that
// caller moves the attribution to ITS caller. testing's own TestTBHelper is the measured case: its
// notHelperCallingHelper is one statement forwarding to helper, which calls t.Helper and t.Error, and under the
// Release TieredCompilation=0 configuration of record the record read helperfuncs_test.go:48 where Go reads :24
// (Debug passes outright). Cleanup and Run join for the same reason: Cleanup records its caller as the frame its
// cleanup's records name (Go's cleanupPc), and Run records its caller's stack as the subtest's creator. Seeded
// only on a SMALL body (isSmallCallerBody): a large Test function is not an inlining candidate, and seeding every
// caller measured 6,294 std test functions against the few helpers that carry the risk.
var testingDecorators = map[string]bool{
	"Log": true, "Logf": true, "Error": true, "Errorf": true, "Fatal": true, "Fatalf": true,
	"Skip": true, "Skipf": true, "Helper": true, "Cleanup": true, "Run": true,
}

// callsTestingDecorator reports whether body itself (a nested *ast.FuncLit is a frame of its own) calls one of
// testingDecorators as a METHOD of package testing.
func callsTestingDecorator(info *types.Info, body *ast.BlockStmt) bool {
	if body == nil || info == nil {
		return false
	}

	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok {
			return true
		}

		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)

		if !ok {
			return true
		}

		callee, ok := info.Uses[sel.Sel].(*types.Func)

		if !ok || callee.Pkg() == nil || callee.Pkg().Path() != "testing" || !testingDecorators[callee.Name()] {
			return true
		}

		if sig, ok := callee.Type().(*types.Signature); ok && sig.Recv() != nil && testingDecoratorReceivers[testingReceiverName(sig.Recv().Type())] {
			found = true
		}

		return !found
	})

	return found
}

// testingDecoratorReceivers are the testing types whose methods decorate: M.Run (every TestMain's m.Run) runs the
// tests and records nothing about its caller.
var testingDecoratorReceivers = map[string]bool{"T": true, "B": true, "F": true, "common": true, "TB": true}

// testingReceiverName is the name of a testing method's receiver type, through a pointer.
func testingReceiverName(recv types.Type) string {
	if pointer, ok := types.Unalias(recv).(*types.Pointer); ok {
		recv = pointer.Elem()
	}

	if named, ok := recv.(*types.Named); ok {
		return named.Obj().Name()
	}

	return ""
}

// isThinAllocator reports whether body is a single statement whose whole work is ONE heap allocation
// Go's memory profile samples in that function's frame: `return make(...)` / `return new(T)` /
// `return &T{...}` / a slice or map composite literal, or the same as the sole right-hand side of an
// assignment or as a bare expression statement. runtime/pprof's genericAllocFunc is the measured case
// (`return make([]T, n)`): a Release-tier JIT inlines a body this small into its caller, the
// allocation's sampled stack then starts at the CALLER, and TestGenericsHashKeyInPprofBuilder's
// `...;runtime/pprof.genericAllocFunc[...]` frame is simply absent. Hand-marking genericAllocFunc
// [MethodImpl(NoInlining)] restored the frame (G, 2026-09-28, the linux cut of class F).
//
// Same scope rule as thinForwarderTarget: a larger allocating function is not an inlining candidate in
// the first place, so marking it would cost without protecting anything.
func isThinAllocator(info *types.Info, body *ast.BlockStmt) bool {
	if body == nil || len(body.List) != 1 {
		return false
	}

	var expr ast.Expr

	switch stmt := body.List[0].(type) {
	case *ast.ReturnStmt:
		if len(stmt.Results) != 1 {
			return false
		}
		expr = stmt.Results[0]
	case *ast.AssignStmt:
		if len(stmt.Rhs) != 1 {
			return false
		}
		expr = stmt.Rhs[0]
	case *ast.ExprStmt:
		expr = stmt.X
	default:
		return false
	}

	switch e := ast.Unparen(expr).(type) {
	case *ast.CallExpr:
		if ident, ok := ast.Unparen(e.Fun).(*ast.Ident); ok {
			if builtin, ok := info.Uses[ident].(*types.Builtin); ok {
				return builtin.Name() == "make" || builtin.Name() == "new"
			}
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			_, isLiteral := ast.Unparen(e.X).(*ast.CompositeLit)
			return isLiteral
		}
	case *ast.CompositeLit:
		if t := info.TypeOf(e); t != nil {
			switch t.Underlying().(type) {
			case *types.Slice, *types.Map:
				return true
			}
		}
	}

	return false
}

// callsSeededThinAllocator reports whether body directly calls one of the seeded thin allocators --
// by name, through an instantiation (f[T](...)), or through a selector -- resolved through go/types, so
// a generic allocator's instantiation matches its origin.
func callsSeededThinAllocator(info *types.Info, body *ast.BlockStmt, seeded map[types.Object]bool) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		var ident *ast.Ident

		switch fun := call.Fun.(type) {
		case *ast.Ident:
			ident = fun
		case *ast.IndexExpr:
			ident, _ = fun.X.(*ast.Ident)
		case *ast.IndexListExpr:
			ident, _ = fun.X.(*ast.Ident)
		case *ast.SelectorExpr:
			ident = fun.Sel
		}

		if ident == nil {
			return true
		}

		obj := info.Uses[ident]

		if fn, ok := obj.(*types.Func); ok && fn.Origin() != nil {
			obj = fn.Origin()
		}

		if obj != nil && seeded[obj] {
			found = true
		}

		return !found
	})

	return found
}

// heapProfileReaders are the functions through which Go code reads the memory profile, by the
// package path and name go/types reports for the used object.
var heapProfileReaders = map[string]bool{
	"runtime.MemProfile":             true,
	"runtime/pprof.WriteHeapProfile": true,
	"runtime/pprof.Lookup":           true,
}

// readsHeapProfile reports whether any file in the chosen set -- the production files, or with
// tests set, the _test.go files -- USES one of heapProfileReaders, qualified (`pprof.Lookup`) or not
// (an internal test file of runtime/pprof itself calls `WriteHeapProfile` bare). A use, never a
// definition: the package that DECLARES WriteHeapProfile does not thereby read the profile.
func readsHeapProfile(files []FileEntry, info *types.Info, tests bool) bool {
	for _, entry := range files {
		if entry.file == nil || strings.HasSuffix(entry.filePath, "_test.go") != tests {
			continue
		}

		found := false

		ast.Inspect(entry.file, func(n ast.Node) bool {
			if found {
				return false
			}

			ident, ok := n.(*ast.Ident)

			if !ok {
				return true
			}

			if fn, ok := info.Uses[ident].(*types.Func); ok && fn.Pkg() != nil && heapProfileReaders[fn.Pkg().Path()+"."+fn.Name()] {
				found = true
			}

			return !found
		})

		if found {
			return true
		}
	}

	return false
}

// callsOpaqueFuncValue reports whether body is a single-statement forwarder (return-of-call, or a
// bare call expression statement) whose callee is a *types.Var of function-signature type — the Go
// "function adapter" idiom that satisfies an interface by forwarding to an arbitrary func value
// (io's writerFunc/readerFunc: `func (f writerFunc) Write(p []byte) (int, error) { return f(p) }`,
// where f is the method's own function-typed receiver; net/http's HandlerFunc.ServeHTTP is the
// same shape via a bare ExprStmt call). Unlike thinForwarderTarget's named-function case, the
// actual callee is not resolvable statically — at runtime it can be ANY closure of the right
// signature, including one that calls runtime.Caller/Callers, which is exactly what io's flatten
// tests construct (writerFunc(func(p []byte) (int, error) { runtime.Callers(1, pc); ... })) and
// exactly what made TestMultiWriterSingleChainFlatten/TestMultiReaderFlatten keep failing — off by
// one frame per branch — after computeNoInliningClosure's named-target analysis alone had already
// marked both flatten tests themselves (docs/phase4/MAILBOX.md, i9, 2026-08-30): writerFunc.Write's
// own frame, not any func-literal frame, was the one still collapsing under Release+TC0.
//
// Because the target can't be resolved, the caller does not propagate through forwarderTarget's
// conditional fixed point — it seeds unconditionally, but ONLY when the enclosing package already
// has some direct runtime.Caller/Callers user (computeNoInliningClosure gates this). A package with
// no such user has nothing for an opaque forwarder to be protecting, and this idiom is common
// enough on genuinely hot paths — HandlerFunc.ServeHTTP dispatches every request — that marking it
// everywhere would be a real, unearned cost rather than a defensive one.
func callsOpaqueFuncValue(info *types.Info, body *ast.BlockStmt) bool {
	if len(body.List) != 1 {
		return false
	}

	var call *ast.CallExpr
	switch stmt := body.List[0].(type) {
	case *ast.ReturnStmt:
		if len(stmt.Results) != 1 {
			return false
		}
		call, _ = stmt.Results[0].(*ast.CallExpr)
	case *ast.ExprStmt:
		call, _ = stmt.X.(*ast.CallExpr)
	}

	if call == nil {
		return false
	}

	ident, ok := call.Fun.(*ast.Ident)

	if !ok {
		return false
	}

	callee, ok := info.Uses[ident].(*types.Var)

	if !ok {
		return false
	}

	_, isFuncValue := callee.Type().Underlying().(*types.Signature)

	return isFuncValue
}

// literalCallsSkipCountedRuntimeCaller reports whether funcLit's OWN body — not a nested literal's
// — directly calls runtime.Caller/runtime.Callers. The func-literal counterpart of
// callsSkipCountedRuntimeCaller: a closure has no types.Object (info.Defs/Uses carries no entry
// for an *ast.FuncLit itself), so it cannot be keyed into computeNoInliningClosure's
// map[types.Object]bool the way a *ast.FuncDecl is. convFuncLit calls this directly per literal
// instead — see Visitor.litNoInliningPrefix in visitFuncDecl.go.
//
// io's TestMultiWriterSingleChainFlatten/TestMultiReaderFlatten are the measured case: the
// runtime.Callers(1, pc) call that needs protecting sits inside a closure passed to
// writerFunc(...)/readerFunc(...), not in the named test function itself, so marking only
// *ast.FuncDecl bodies (as computeNoInliningClosure did first) left it uncovered — confirmed by
// reconverting under the fix with only the FuncDecl half landed: the attribute correctly reached
// the named test function, and the test still failed identically, because the actual call site was
// never examined at all (docs/phase4/MAILBOX.md, i9, 2026-08-30).
//
// Stops at a nested *ast.FuncLit exactly as the file's other own-body-only scans do (e.g.
// funcLitReturnArmTypes): a call inside a doubly-nested closure belongs to THAT closure's own
// analysis, not this one's.
func literalCallsSkipCountedRuntimeCaller(info *types.Info, funcLit *ast.FuncLit) bool {
	if funcLit == nil || funcLit.Body == nil || info == nil {
		return false
	}

	found := false

	ast.Inspect(funcLit.Body, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isLit := n.(*ast.FuncLit); isLit {
			return false // a nested literal's calls belong to it
		}

		sel, ok := n.(*ast.SelectorExpr)

		if !ok {
			return true
		}

		used, ok := info.Uses[sel.Sel].(*types.Func)

		if !ok || used.Pkg() == nil || used.Pkg().Path() != "runtime" {
			return true
		}

		switch used.Name() {
		case "Caller", "Callers":
			found = true
			return false
		}

		return true
	})

	return found
}

// thinForwarderTarget reports the function object body forwards to when body is EXACTLY one
// statement — a return of a single call, or a bare call expression statement — calling a
// function declared in pkg (the package currently being converted) resolvable through info.
// Returns nil for anything else: multi-statement bodies, calls into another package, calls
// through an interface or function value, or calls whose target can't resolve statically.
func thinForwarderTarget(info *types.Info, pkg *types.Package, body *ast.BlockStmt) types.Object {
	return thinForwarderTargetIn(info, pkg, body, false)
}

// thinForwarderTargetIn is thinForwarderTarget, and with foreign also answers a target declared in ANOTHER package
// (THE CROSS-PACKAGE THIN FORWARDER in computeNoInliningClosure).
func thinForwarderTargetIn(info *types.Info, pkg *types.Package, body *ast.BlockStmt, foreign bool) types.Object {
	stmts := body.List

	// A single leading GUARD CLAUSE — a plain `if <cond> { return ... }` with no else and a
	// one-statement body — does not disqualify the forwarding shape below it. internal/bisect's
	// Matcher.Stack is the measured case: `if m == nil { return true }; return m.stack(w)`, whose own
	// doc comment says "This lets stack's body handle m == nil and potentially be inlined" — Go's own
	// compiler inlines Stack too, and stack's skip-counted runtime.Callers(2, ...) assumes Stack's
	// frame is logically present regardless of physical inlining (confirmed: TestCmdBisect's bisect
	// output was every reported source line shifted by a constant offset until Stack itself carried
	// the attribute alongside stack — docs/phase4/MAILBOX.md, i9, 2026-08-30). Only this one guard
	// shape is recognized; anything else in a two-statement body (an else branch, a multi-statement
	// guard body, a guard that itself forwards a value) is not a proven case and falls through to the
	// length check below, which rejects it.
	if len(stmts) == 2 {
		ifStmt, ok := stmts[0].(*ast.IfStmt)

		if !ok || ifStmt.Else != nil || ifStmt.Init != nil || len(ifStmt.Body.List) != 1 {
			return nil
		}

		if _, ok := ifStmt.Body.List[0].(*ast.ReturnStmt); !ok {
			return nil
		}

		stmts = stmts[1:]
	}

	if len(stmts) != 1 {
		return nil
	}

	var call *ast.CallExpr
	switch stmt := stmts[0].(type) {
	case *ast.ReturnStmt:
		if len(stmt.Results) != 1 {
			return nil
		}
		call, _ = stmt.Results[0].(*ast.CallExpr)
	case *ast.ExprStmt:
		call, _ = stmt.X.(*ast.CallExpr)
	}
	if call == nil {
		return nil
	}

	var ident *ast.Ident
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		// A same-package method reached through a receiver selector (f.set) resolves through
		// Sel, exactly like a free function does — the receiver expression itself plays no
		// part in WHICH function is targeted, only in which value it is called on.
		ident = fun.Sel
	default:
		return nil
	}

	target, ok := info.Uses[ident].(*types.Func)
	if !ok || target.Pkg() == nil || (target.Pkg() != pkg && !foreign) {
		return nil
	}
	return target
}

// runtimeCallerSkipWindow reports the deepest CALLER depth that body's constant-skip runtime.Caller /
// runtime.Callers calls skip, with body's own function at depth 0. Go's skip semantics: Caller(k) skips
// depths 0..k-1 and reports depth k; Callers(k) counts itself as frame 0, so it skips depths 0..k-2 and
// records from depth k-1. ok is false when no call has a constant skip that reaches past body's own frame
// (that frame is the direct caller, which the seed already keeps). A non-constant skip cannot be sized and
// is ignored here; its direct caller is still seeded by callsSkipCountedRuntimeCaller. Stops at a nested
// *ast.FuncLit: a closure is a frame of its own.
func runtimeCallerSkipWindow(info *types.Info, body *ast.BlockStmt) (int64, bool) {
	if body == nil || info == nil {
		return 0, false
	}

	var deepest int64

	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok || len(call.Args) == 0 {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)

		if !ok {
			return true
		}

		used, ok := info.Uses[sel.Sel].(*types.Func)

		if !ok || used.Pkg() == nil || used.Pkg().Path() != "runtime" {
			return true
		}

		var unskipped int64 // Caller(k) skips k frames counting F; Callers(k) skips k-1 of them

		switch used.Name() {
		case "Caller":
			unskipped = 1
		case "Callers":
			unskipped = 2
		default:
			return true
		}

		value := info.Types[call.Args[0]].Value

		if value == nil {
			return true
		}

		if skip, exact := constant.Int64Val(value); exact && skip-unskipped > deepest {
			deepest = skip - unskipped
		}

		return true
	})

	return deepest, deepest > 0
}

// recordSamePackageCallees adds caller to callers[g] for every same-package function g that body calls
// directly (an identifier, a selector, or an explicit instantiation), keyed by g's origin so a generic
// callee's instances fold into its declaration. A call through an interface or a function value names no
// declaration and adds nothing. Stops at a nested *ast.FuncLit: a closure's calls are its own frame's.
func recordSamePackageCallees(info *types.Info, pkg *types.Package, caller types.Object, body *ast.BlockStmt, callers map[types.Object]map[types.Object]bool) {
	if body == nil || info == nil {
		return
	}

	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok {
			return true
		}

		fun := ast.Unparen(call.Fun)

		switch index := fun.(type) {
		case *ast.IndexExpr:
			fun = index.X
		case *ast.IndexListExpr:
			fun = index.X
		}

		var ident *ast.Ident

		switch f := fun.(type) {
		case *ast.Ident:
			ident = f
		case *ast.SelectorExpr:
			ident = f.Sel
		default:
			return true
		}

		callee, ok := info.Uses[ident].(*types.Func)

		if !ok || callee.Pkg() != pkg {
			return true
		}

		target := callee.Origin()

		if callers[target] == nil {
			callers[target] = map[types.Object]bool{}
		}

		callers[target][caller] = true

		return true
	})
}

// withDynamicCallers returns callers with the calls that name no declaration added: a call through a function value
// counts as a call to every function or method of the package that is used as a value of the same signature, and a
// call through an interface method as a call to every method of the package that implements it. apimachinery's
// utilruntime is the measured case: handleError runs a list of handlers, logError in it skips three frames with
// logr's WithCallDepth, and the Release TieredCompilation=0 JIT inlined HandleErrorWithLogger, the third, so the log
// line named the caller's caller (client-go TestHandleError). A callee this names in excess only keeps a frame.
//
// Each of literals is a function used as a value too, or, where it is called in place, a callee of the function
// around it; and it is the caller of what its own body calls.
func withDynamicCallers(files []FileEntry, pkg *types.Package, info *types.Info, callers map[types.Object]map[types.Object]bool, literals []callerLiteral) map[types.Object]map[types.Object]bool {
	type valueUse struct {
		fn        types.Object
		signature types.Type
	}

	var (
		values  []valueUse
		methods = map[string][]*types.Func{}
		called  = map[*ast.Ident]bool{}
		inPlace = map[*ast.FuncLit]types.Object{}
	)

	for _, literal := range literals {
		inPlace[literal.lit] = literal

		if signature, ok := info.TypeOf(literal.lit).(*types.Signature); ok {
			values = append(values, valueUse{fn: literal, signature: signature})
		}
	}

	calledIdent := func(call *ast.CallExpr) *ast.Ident {
		fun := ast.Unparen(call.Fun)

		switch index := fun.(type) {
		case *ast.IndexExpr:
			fun = ast.Unparen(index.X)
		case *ast.IndexListExpr:
			fun = ast.Unparen(index.X)
		}

		switch f := fun.(type) {
		case *ast.Ident:
			return f
		case *ast.SelectorExpr:
			return f.Sel
		}

		return nil
	}

	for _, entry := range files {
		if entry.file == nil {
			continue
		}

		ast.Inspect(entry.file, func(n ast.Node) bool {
			// A parent comes before its children, so a call's own name is in called before it is reached as an expression.
			if call, ok := n.(*ast.CallExpr); ok {
				if ident := calledIdent(call); ident != nil {
					called[ident] = true
				}
			}

			expr, ok := n.(ast.Expr)

			if !ok {
				return true
			}

			var ident *ast.Ident

			switch e := expr.(type) {
			case *ast.Ident:
				ident = e
			case *ast.SelectorExpr:
				ident = e.Sel
			default:
				return true
			}

			if called[ident] {
				return true
			}

			fn, ok := info.Uses[ident].(*types.Func)

			if !ok || fn.Pkg() != pkg {
				return true
			}

			if signature, ok := info.TypeOf(expr).(*types.Signature); ok {
				values = append(values, valueUse{fn: fn.Origin(), signature: signature})
			}

			// The selector's own name would be reached again as an identifier, without its receiver's part.
			called[ident] = true

			return true
		})

		for _, d := range entry.file.Decls {
			if decl, ok := d.(*ast.FuncDecl); ok && decl.Recv != nil {
				if method, ok := info.Defs[decl.Name].(*types.Func); ok {
					methods[method.Name()] = append(methods[method.Name()], method)
				}
			}
		}
	}

	all := make(map[types.Object]map[types.Object]bool, len(callers))

	for callee, from := range callers {
		all[callee] = maps.Clone(from)
	}

	add := func(callee, caller types.Object) {
		if all[callee] == nil {
			all[callee] = map[types.Object]bool{}
		}

		all[callee][caller] = true
	}

	addCallsOf := func(caller types.Object, body *ast.BlockStmt) {
		ast.Inspect(body, func(n ast.Node) bool {
			// A closure's calls are its own frame's, as in recordSamePackageCallees.
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}

			call, ok := n.(*ast.CallExpr)

			if !ok || info.Types[call.Fun].IsType() {
				return true
			}

			if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
				if literal := inPlace[lit]; literal != nil {
					add(literal, caller)
				}

				return true
			}

			if ident := calledIdent(call); ident != nil {
				if callee, ok := info.Uses[ident].(*types.Func); ok {
					recv := callee.Type().(*types.Signature).Recv()

					if recv != nil && types.IsInterface(recv.Type()) {
						for _, method := range methods[callee.Name()] {
							if implementsInterface(method, recv.Type()) {
								add(method, caller)
							}
						}
					}

					return true
				}
			}

			if signature, ok := typeUnder(info.TypeOf(call.Fun)).(*types.Signature); ok {
				for _, value := range values {
					if types.Identical(value.signature, signature) {
						add(value.fn, caller)
					}
				}
			}

			return true
		})
	}

	for _, entry := range files {
		if entry.file == nil {
			continue
		}

		for _, d := range entry.file.Decls {
			if decl, ok := d.(*ast.FuncDecl); ok && decl.Body != nil {
				addCallsOf(info.Defs[decl.Name], decl.Body)
			}
		}
	}

	for _, literal := range literals {
		recordSamePackageCallees(info, pkg, literal, literal.lit.Body, all)
		addCallsOf(literal, literal.lit.Body)
	}

	return all
}

// callerLiteral stands for a func literal in the maps of callers, which are keyed by the declared object a literal
// does not have, and in the set of functions that keep their frame, where litNoInliningPrefix looks for it. Two values
// for one literal are equal. The embedded Object is nil: it makes the type a key and nothing else.
type callerLiteral struct {
	types.Object
	lit *ast.FuncLit
}

// callerLiterals returns file's func literals, those nested in another included.
func callerLiterals(file *ast.File) []callerLiteral {
	var literals []callerLiteral

	ast.Inspect(file, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok && lit.Body != nil {
			literals = append(literals, callerLiteral{lit: lit})
		}

		return true
	})

	return literals
}

// implementsInterface reports whether method's receiver type, or a pointer to it, implements iface.
func implementsInterface(method *types.Func, iface types.Type) bool {
	under, ok := iface.Underlying().(*types.Interface)

	if !ok {
		return false
	}

	recv := method.Type().(*types.Signature).Recv().Type()

	if pointer, ok := types.Unalias(recv).(*types.Pointer); ok {
		recv = pointer.Elem()
	}

	return types.Implements(types.NewPointer(recv), under)
}

// typeUnder is t's underlying type, and nil for an expression without one.
func typeUnder(t types.Type) types.Type {
	if t == nil {
		return nil
	}

	return t.Underlying()
}

// callersWithinDepth returns every declaration that reaches fn through at most depth same-package calls
// (fn itself excluded), breadth-first over callers.
func callersWithinDepth(fn types.Object, depth int64, callers map[types.Object]map[types.Object]bool) []types.Object {
	var reached []types.Object

	seen := map[types.Object]bool{fn: true}
	frontier := []types.Object{fn}

	for level := int64(0); level < depth && len(frontier) > 0; level++ {
		var next []types.Object

		for _, g := range frontier {
			for caller := range callers[g] {
				if !seen[caller] {
					seen[caller] = true
					reached = append(reached, caller)
					next = append(next, caller)
				}
			}
		}

		frontier = next
	}

	return reached
}

// paramSkip is one runtime.Caller/Callers call whose skip is the declaring function's own parameter, or that and a
// constant: the parameter's index in the signature, and how much of an argument counts no frame above the function (1
// for Caller(p), which reports depth p; 2 for Callers(p), which records from depth p-1; one less for each that is
// added, so 0 for Caller(p+1)), as in runtimeCallerSkipWindow.
type paramSkip struct {
	index     int
	unskipped int64
}

// runtimeCallerParamSkips reports fn's own runtime.Caller/Callers calls (a nested *ast.FuncLit is a frame of
// its own) whose skip argument is one of fn's parameters, or that and a constant (callDepthParamArg). A variadic
// parameter, or one the body assigns, increments or takes the address of (closures included), carries no fact the
// caller can size.
func runtimeCallerParamSkips(info *types.Info, fn *ast.FuncDecl) []paramSkip {
	if fn == nil || fn.Body == nil || info == nil {
		return nil
	}

	obj, ok := info.ObjectOf(fn.Name).(*types.Func)

	if !ok {
		return nil
	}

	params := sizedParams(info, fn, obj)
	var skips []paramSkip

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok || len(call.Args) == 0 {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)

		if !ok {
			return true
		}

		used, ok := info.Uses[sel.Sel].(*types.Func)

		if !ok || used.Pkg() == nil || used.Pkg().Path() != "runtime" {
			return true
		}

		var unskipped int64

		switch used.Name() {
		case "Caller":
			unskipped = 1
		case "Callers":
			unskipped = 2
		default:
			return true
		}

		if index, added, ok := callDepthParamArg(info, call.Args[0], params); ok {
			skips = append(skips, paramSkip{index: index, unskipped: unskipped - added})
		}

		return true
	})

	return skips
}

// sizedParams returns the parameters of fn whose value inside is the argument's, each with its index: not a variadic
// one, nor one the body changes (paramReassigned).
func sizedParams(info *types.Info, fn *ast.FuncDecl, obj *types.Func) map[*types.Var]int {
	sig := obj.Type().(*types.Signature)
	params := map[*types.Var]int{}

	for i := 0; i < sig.Params().Len(); i++ {
		if param := sig.Params().At(i); !(sig.Variadic() && i == sig.Params().Len()-1) && !paramReassigned(info, fn.Body, param) {
			params[param] = i
		}
	}

	return params
}

// paramReassigned reports whether body (its closures included) assigns param, increments or decrements it,
// or takes its address -- any of which leaves the value reaching runtime.Caller unknown at the call site.
func paramReassigned(info *types.Info, body *ast.BlockStmt, param *types.Var) bool {
	is := func(expr ast.Expr) bool {
		ident, ok := ast.Unparen(expr).(*ast.Ident)
		return ok && info.Uses[ident] == param
	}

	reassigned := false

	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range node.Lhs {
				if is(lhs) {
					reassigned = true
				}
			}
		case *ast.IncDecStmt:
			if is(node.X) {
				reassigned = true
			}
		case *ast.RangeStmt:
			// `for _, p = range ps` assigns p each iteration.
			if node.Tok == token.ASSIGN && ((node.Key != nil && is(node.Key)) || (node.Value != nil && is(node.Value))) {
				reassigned = true
			}
		case *ast.UnaryExpr:
			if node.Op == token.AND && is(node.X) {
				reassigned = true
			}
		}

		return !reassigned
	})

	return reassigned
}

// handOnParamSkips adds to paramSkips the functions that pass one of their parameters, or that and a constant, as a
// skip to a function that has one: `func where(skip int) { note(skip + 1) }` with `func note(skip int) {
// runtime.Caller(skip + 1) }`. Of each parameter the deepest skip is kept. callDepthOffsetCap ends a cycle that adds to
// the skip on its way.
func handOnParamSkips(files []FileEntry, info *types.Info, pkg *types.Package, paramSkips map[types.Object][]paramSkip) {
	for changed := len(paramSkips) > 0; changed; {
		changed = false

		for _, entry := range files {
			if entry.file == nil {
				continue
			}

			for _, decl := range entry.file.Decls {
				fn, ok := decl.(*ast.FuncDecl)

				if !ok || fn.Body == nil {
					continue
				}

				obj, ok := info.ObjectOf(fn.Name).(*types.Func)

				if !ok {
					continue
				}

				var params map[*types.Var]int

				visitParamSkipCalls(info, pkg, fn.Body, paramSkips, func(arg ast.Expr, skip paramSkip) {
					if params == nil {
						params = sizedParams(info, fn, obj)
					}

					index, added, ok := callDepthParamArg(info, arg, params)

					if !ok {
						return
					}

					// One frame more, fn's own, lies between the callers and the count.
					handed := paramSkip{index: index, unskipped: max(skip.unskipped-added+1, -callDepthOffsetCap)}

					if !slices.ContainsFunc(paramSkips[obj], func(known paramSkip) bool {
						return known.index == handed.index && known.unskipped <= handed.unskipped
					}) {
						paramSkips[obj] = append(paramSkips[obj], handed)
						changed = true
					}
				})
			}
		}
	}
}

// paramSkipCallDepths returns, for each call in body (a nested *ast.FuncLit is a frame of its own) to a
// same-package function with a parameter-carried skip, the depth below that function's frame the call's
// CONSTANT argument skips, when it reaches at least body's own frame (depth 1). A non-constant argument,
// or a call through an interface or a function value, contributes nothing.
func paramSkipCallDepths(info *types.Info, pkg *types.Package, body *ast.BlockStmt, paramSkips map[types.Object][]paramSkip) []int64 {
	var depths []int64

	visitParamSkipCalls(info, pkg, body, paramSkips, func(arg ast.Expr, skip paramSkip) {
		value := info.Types[arg].Value

		if value == nil {
			return
		}

		if k, exact := constant.Int64Val(value); exact && k-skip.unskipped >= 1 {
			depths = append(depths, k-skip.unskipped)
		}
	})

	return depths
}

// visitParamSkipCalls calls fn with the argument and the skip for each call in body (a nested *ast.FuncLit is a frame of
// its own) to a same-package function with a parameter-carried skip.
func visitParamSkipCalls(info *types.Info, pkg *types.Package, body *ast.BlockStmt, paramSkips map[types.Object][]paramSkip, fn func(arg ast.Expr, skip paramSkip)) {
	if body == nil || info == nil || len(paramSkips) == 0 {
		return
	}

	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok || call.Ellipsis.IsValid() {
			return true
		}

		callee, ok := namedFunction(info, call.Fun).(*types.Func)

		if !ok || callee.Pkg() != pkg {
			return true
		}

		args := call.Args

		// A method expression passes its receiver first.
		if selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSelector {
			if selection := info.Selections[selector]; selection != nil && selection.Kind() == types.MethodExpr && len(args) > 0 {
				args = args[1:]
			}
		}

		for _, skip := range slices.Clone(paramSkips[callee.Origin()]) {
			if skip.index < len(args) {
				fn(args[skip.index], skip)
			}
		}

		return true
	})
}

// callerPathClosureApplies reports whether computeNoInliningClosure's caller path closure applies to the
// package converted from dir: every package outside goRoot's src tree (GOROOT-vendored golang.org/x/...
// included in the standard library). An unknown dir or GOROOT answers false, the conservative side.
func callerPathClosureApplies(dir, goRoot string) bool {
	if dir == "" || goRoot == "" {
		return false
	}

	return !isPathUnder(dir, filepath.Join(goRoot, "src"))
}

// callsRuntimeCaller reports whether a function's OWN body (a nested *ast.FuncLit is a frame of its own) calls
// runtime.Caller or runtime.Callers. Its skip does not matter. Once only a constant, a package-level variable and a
// bare parameter counted, so a log helper's runtime.Caller(skip + 1), a depth kept in a field and a walk that looks
// for the first function outside a package (`for i := 1; ; i++ { runtime.Caller(i) }`) all named another line as soon
// as the small functions between were inlined (J635).
func callsRuntimeCaller(info *types.Info, body *ast.BlockStmt) bool {
	if body == nil || info == nil {
		return false
	}

	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit || found {
			return false
		}

		if call, ok := n.(*ast.CallExpr); ok {
			callee, ok := namedFunction(info, call.Fun).(*types.Func)

			found = ok && callee.Pkg() != nil && callee.Pkg().Path() == "runtime" && (callee.Name() == "Caller" || callee.Name() == "Callers")
		}

		return !found
	})

	return found
}

// isSmallCallerBody reports whether body is small enough for the Release TieredCompilation=0 JIT, a test host's, to
// want to inline: at most 3 statements counted at every nesting level (an if and its one-statement body are 2), and
// no loop, switch, select, defer, go statement or func literal.
func isSmallCallerBody(body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}

	count := 0
	small := true

	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.SelectStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.DeferStmt, *ast.GoStmt, *ast.FuncLit:
			small = false
		case *ast.BlockStmt:
		case ast.Stmt:
			count++
		}

		return small
	})

	return small && count <= 3
}

// makesDynamicCall reports whether body, as a frame of its own (a nested *ast.FuncLit is a frame of its own),
// calls an interface method or a function value: a call whose callee no per-package walk can follow, so a
// runtime.Caller/Callers on the far side may count body's frame. A conversion, a builtin, a func literal called
// in place and a declared function or concrete method are not dynamic.
func makesDynamicCall(info *types.Info, body *ast.BlockStmt) bool {
	if body == nil || info == nil {
		return false
	}

	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok {
			return true
		}

		if tv, ok := info.Types[call.Fun]; ok && (tv.IsType() || tv.IsBuiltin()) {
			return true
		}

		switch fun := ast.Unparen(call.Fun).(type) {
		case *ast.FuncLit:
			return true
		case *ast.SelectorExpr:
			if selection := info.Selections[fun]; selection != nil {
				switch selection.Kind() {
				case types.MethodVal, types.MethodExpr:
					// The method's own receiver: a struct that embeds an interface selects the interface's method too.
					found = types.IsInterface(selection.Obj().(*types.Func).Signature().Recv().Type())
				case types.FieldVal:
					found = true
				}

				return true
			}

			// A qualified identifier: pkg.F is a declared function, pkg.V a package-level function value.
			_, found = info.Uses[fun.Sel].(*types.Var)
		case *ast.Ident:
			_, found = info.Uses[fun].(*types.Var)
		case *ast.IndexExpr, *ast.IndexListExpr:
			// An instantiation (F[T]) names a declared generic function; an index (fs[i]) yields a value.
			if tv, ok := info.Types[fun]; ok && !tv.IsValue() {
				return true
			}

			found = namedFunction(info, fun) == nil
		default:
			// A call of a call's result, a type assertion's, a map or slice element's: a function value.
			found = true
		}

		return true
	})

	return found
}

// THE CROSS-PACKAGE SKIP CARRIER (moduleScope only; COORD ruling 2026-12-15, arm A3 of P4's class A seat): the
// closures above start from a runtime.Caller/Callers user IN THE PACKAGE, so a package whose frames are counted by
// ANOTHER package's skip-taking helper marks nothing. zap is the measured case: Logger.Info -> check calls
// internal/stacktrace.Capture(log.callerSkip+callerSkipOffset), Capture calls runtime.Callers(skip+2), zap itself
// has no Caller user, and the Release TieredCompilation=0 JIT inlined Info into the test, so AddCaller named
// testing.tRunner (zaptest TestTestLoggerSupportsWrappedZapOptions). A function whose own body calls an imported
// skip carrier is therefore a user of runtime.Caller in its own package: it keeps its frame, and the fixed-skip path
// closure marks the small functions on the way up to it.
//
// A carrier may hand its skip on: zap's Take(skip) calls Capture(skip+1, Full), in its own package, and Field's
// StackSkip calls Take(skip+1). Stack, a one-line caller of StackSkip, was inlined into its caller, and the stack in
// the field began one frame too far out (zap TestStackField). So a function that passes a parameter on to a carrier of
// its package, as that carrier's skip, is a carrier too. Only an integer parameter is followed into such a call, which
// keeps the walk off the bulk of a package's calls.
type skipCarriers struct {
	loaded   *packages.Package
	declared map[*types.Package]map[*types.Func]*ast.FuncDecl
	infos    map[*types.Package]*types.Info
	found    map[*types.Func]map[int]bool
}

// newSkipCarriers starts the search for the package being converted, whose declarations are the files' own; an
// imported package's come from the syntax the load carries for it (the root's direct imports; LoadAllSyntax).
func newSkipCarriers(files []FileEntry, pkg *types.Package, info *types.Info, loaded *packages.Package) *skipCarriers {
	c := &skipCarriers{
		loaded:   loaded,
		declared: map[*types.Package]map[*types.Func]*ast.FuncDecl{},
		infos:    map[*types.Package]*types.Info{},
		found:    map[*types.Func]map[int]bool{},
	}

	var syntax []*ast.File

	for _, entry := range files {
		if entry.file != nil {
			syntax = append(syntax, entry.file)
		}
	}

	c.declare(pkg, info, syntax)

	return c
}

func (c *skipCarriers) declare(pkg *types.Package, info *types.Info, syntax []*ast.File) {
	declared := map[*types.Func]*ast.FuncDecl{}

	for _, file := range syntax {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				if obj, ok := info.Defs[fn.Name].(*types.Func); ok {
					declared[obj] = fn
				}
			}
		}
	}

	c.declared[pkg], c.infos[pkg] = declared, info
}

// calledFromAnotherPackage reports whether body, as a frame of its own (a nested *ast.FuncLit is another), calls a
// carrier that a package other than pkg declares.
func (c *skipCarriers) calledFromAnotherPackage(info *types.Info, pkg *types.Package, body *ast.BlockStmt) bool {
	if body == nil || info == nil || c.loaded == nil {
		return false
	}

	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok {
			return true
		}

		callee, ok := namedFunction(info, call.Fun).(*types.Func)

		if !ok || callee.Pkg() == nil || callee.Pkg() == pkg || callee.Pkg().Path() == "runtime" {
			return true
		}

		found = len(c.params(callee.Origin())) > 0

		return !found
	})

	return found
}

// params returns the indices of fn's parameters whose value reaches the skip of a runtime.Caller/Callers call: one
// in fn's own body whose skip is computed from the parameter (zap's Capture: runtime.Callers(skip+2, ...)), or one in
// a function of the same package that fn hands it to. Empty when the declaration cannot be located, which keeps the
// previous emission, and while fn itself is being decided, so a cycle adds nothing.
func (c *skipCarriers) params(fn *types.Func) map[int]bool {
	if carried, known := c.found[fn]; known {
		return carried
	}

	c.found[fn] = nil

	sig := fn.Type().(*types.Signature)

	if sig.Params().Len() == 0 || fn.Pkg() == nil {
		return nil
	}

	parameters := map[types.Object]int{}

	for i := 0; i < sig.Params().Len(); i++ {
		parameters[sig.Params().At(i)] = i
	}

	if _, known := c.declared[fn.Pkg()]; !known {
		c.declared[fn.Pkg()] = nil

		if c.loaded != nil {
			if source := loadedPackageSource(c.loaded, fn.Pkg()); source != nil && source.TypesInfo != nil {
				c.declare(fn.Pkg(), source.TypesInfo, source.Syntax)
			}
		}
	}

	decl, info := c.declared[fn.Pkg()][fn], c.infos[fn.Pkg()]

	if decl == nil {
		return nil
	}

	carried := map[int]bool{}

	// mentioned lists the parameters expr reads; into another call only the integer ones.
	mentioned := func(expr ast.Expr, integersOnly bool) (indices []int) {
		ast.Inspect(expr, func(n ast.Node) bool {
			if ident, ok := n.(*ast.Ident); ok {
				if index, isParam := parameters[info.Uses[ident]]; isParam {
					basic, isBasic := sig.Params().At(index).Type().Underlying().(*types.Basic)

					if !integersOnly || isBasic && basic.Info()&types.IsInteger != 0 {
						indices = append(indices, index)
					}
				}
			}

			return true
		})

		return indices
	}

	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if _, isLit := n.(*ast.FuncLit); isLit {
			return false
		}

		call, ok := n.(*ast.CallExpr)

		if !ok || len(call.Args) == 0 {
			return true
		}

		callee, ok := namedFunction(info, call.Fun).(*types.Func)

		if !ok || callee.Pkg() == nil {
			return true
		}

		if callee.Pkg().Path() == "runtime" && (callee.Name() == "Caller" || callee.Name() == "Callers") {
			for _, index := range mentioned(call.Args[0], false) {
				carried[index] = true
			}

			return true
		}

		// A method expression passes its receiver first, so its arguments are not the parameters by index.
		called, ok := info.TypeOf(call.Fun).(*types.Signature)

		if !ok || callee.Pkg() != fn.Pkg() || called.Params().Len() != callee.Type().(*types.Signature).Params().Len() {
			return true
		}

		for i, arg := range call.Args {
			if handed := mentioned(arg, true); len(handed) > 0 && c.params(callee.Origin())[i] {
				for _, index := range handed {
					carried[index] = true
				}
			}
		}

		return true
	})

	c.found[fn] = carried

	return carried
}

// importedNoInliningSets caches, per imported package of the current load, the set its own conversion marks.
var (
	importedNoInliningSets     = map[*types.Package]map[types.Object]bool{}
	importedNoInliningSetsLock sync.Mutex
)

// importedNoInliningSet is the set computeNoInliningClosure computes for owner, the package as its OWN conversion
// sees it (its syntax as the load carries it, its scope decided by its directory against build.Default.GOROOT, which
// main sets from -goroot): exactly the functions whose emission carries the no-inline mark. Nil, which marks nothing,
// when owner's syntax is not loaded.
func importedNoInliningSet(loaded *packages.Package, owner *types.Package) map[types.Object]bool {
	if loaded == nil || owner == nil {
		return nil
	}

	importedNoInliningSetsLock.Lock()
	set, cached := importedNoInliningSets[owner]
	importedNoInliningSetsLock.Unlock()

	if cached {
		return set
	}

	if source := loadedPackageSource(loaded, owner); source != nil && source.TypesInfo != nil && len(source.Syntax) == len(source.CompiledGoFiles) {
		var files []FileEntry

		for i, file := range source.Syntax {
			files = append(files, newFileEntry(file, source.CompiledGoFiles[i], false))
		}

		set = computeNoInliningClosure(files, source.Types, source.TypesInfo, callerPathClosureApplies(source.Dir, build.Default.GOROOT), source)
	}

	importedNoInliningSetsLock.Lock()
	importedNoInliningSets[owner] = set
	importedNoInliningSetsLock.Unlock()

	return set
}

// THE CALL-DEPTH WINDOW (moduleScope only; COORD ruling 2026-12-16, arm A4' of P4's class A seat). logr's
// (Logger).WithCallDepth(x) tells the sink to report the frame x above the function calling it, so that function
// and the x-1 frames above it are counted, exactly as runtime.Caller(x) counts them -- but the count reaches the
// sink through a field the sink stores, which no per-package walk follows, so none of the arms above sees it. klog
// is the measured case: Verbose.InfoS hands infoS a 0, infoS passes depth+2 to WithCallDepth, and the +2 counts
// InfoS's own frame; InfoS is small, the Release TieredCompilation=0 JIT inlined it into its caller, and the
// reported line moved one frame out (textlogger TestTextloggerOutput/klog-backend 60 FAIL, 5 with
// DOTNET_JitNoInline=1; klogr's sink.Info -> Verbose.InfoSDepth the same, two frames out). ONE NAMED API: the
// sink is github.com/go-logr/logr's Logger.WithCallDepth by package path and name, as callsTestingDecorator names
// testing's decorators; logr is the logging interface the client-go closure uses.
//
// A callDepthCarrier records that a declaration hands its parameter `index`, plus a constant, to such a count:
// called with argument a (taken as >= 0, as a depth is), it skips a + offset frames above itself. WithCallDepth is
// the carrier {0, 0}. Carriers chain through same-package calls and, through importedCallDepthCarriers, across
// packages (klogr's sink calls klog's InfoSDepth). Census over the client-go closure: +43 marked declarations
// (2,425 -> 2,468), all on klog's, apimachinery's and client-go rest's logging and crash paths; the standard library
// is out by moduleScope.
type callDepthCarrier struct {
	index  int
	offset int64
}

// callDepthOffsetCap bounds a carrier's offset, so a chain that cycles while adding to the depth (`Ping(d+2)` ->
// `Pong(d+2)` -> `Ping`) reaches a fixed point: every round of the fixed point either adds a carrier or raises an
// offset, and neither can happen without bound.
const callDepthOffsetCap = 16

// isCallDepthSink reports whether callee is logr's (Logger).WithCallDepth.
func isCallDepthSink(callee *types.Func) bool {
	if callee == nil || callee.Pkg() == nil || callee.Pkg().Path() != "github.com/go-logr/logr" || callee.Name() != "WithCallDepth" {
		return false
	}

	sig, ok := callee.Type().(*types.Signature)

	if !ok || sig.Recv() == nil {
		return false
	}

	named, ok := types.Unalias(sig.Recv().Type()).(*types.Named)

	return ok && named.Obj().Name() == "Logger"
}

// callDepthLowerBound is the least value expr can take as a frame count: a constant is itself, a sum adds its sides,
// anything else (a parameter, a field, a call) is taken as 0, its least meaningful value.
func callDepthLowerBound(info *types.Info, expr ast.Expr) int64 {
	expr = ast.Unparen(expr)

	if value := info.Types[expr].Value; value != nil {
		if k, exact := constant.Int64Val(value); exact && k > 0 {
			return k
		}

		return 0
	}

	if binary, ok := expr.(*ast.BinaryExpr); ok && binary.Op == token.ADD {
		return callDepthLowerBound(info, binary.X) + callDepthLowerBound(info, binary.Y)
	}

	return 0
}

// callDepthParamArg matches expr against `p`, `p + k`, `k + p` or `p - k` for a parameter p of the enclosing
// declaration (params maps each to its index) and returns p's index and k.
func callDepthParamArg(info *types.Info, expr ast.Expr, params map[*types.Var]int) (int, int64, bool) {
	expr = ast.Unparen(expr)

	param := func(e ast.Expr) (int, bool) {
		ident, ok := ast.Unparen(e).(*ast.Ident)

		if !ok {
			return 0, false
		}

		v, ok := info.Uses[ident].(*types.Var)

		if !ok {
			return 0, false
		}

		index, ok := params[v]

		return index, ok
	}

	constOf := func(e ast.Expr) (int64, bool) {
		if value := info.Types[ast.Unparen(e)].Value; value != nil {
			return constant.Int64Val(value)
		}

		return 0, false
	}

	if index, ok := param(expr); ok {
		return index, 0, true
	}

	binary, ok := expr.(*ast.BinaryExpr)

	if !ok {
		return 0, 0, false
	}

	switch binary.Op {
	case token.ADD:
		if index, ok := param(binary.X); ok {
			if k, ok := constOf(binary.Y); ok {
				return index, k, true
			}
		}

		if index, ok := param(binary.Y); ok {
			if k, ok := constOf(binary.X); ok {
				return index, k, true
			}
		}
	case token.SUB:
		if index, ok := param(binary.X); ok {
			if k, ok := constOf(binary.Y); ok {
				return index, -k, true
			}
		}
	}

	return 0, 0, false
}

// callDepthAnalysis computes the package's call-depth carriers (a fixed point over same-package calls, seeded by
// WithCallDepth and by the carriers of imported packages) and, when callers is non-nil, the declarations the
// CALL-DEPTH WINDOW marks: every declaration whose own call to a carrier skips at least its own frame, and its
// same-package callers within the rest of the skipped depth. A literal counts as a declaration without parameters.
func callDepthAnalysis(files []FileEntry, pkg *types.Package, info *types.Info, loaded *packages.Package, literals []callerLiteral, callers func() map[types.Object]map[types.Object]bool) (map[types.Object][]callDepthCarrier, []types.Object) {
	type decl struct {
		obj    types.Object
		body   *ast.BlockStmt
		params map[*types.Var]int
	}

	var decls []decl

	for _, entry := range files {
		if entry.file == nil {
			continue
		}

		for _, d := range entry.file.Decls {
			fn, ok := d.(*ast.FuncDecl)

			if !ok || fn.Name == nil || fn.Body == nil {
				continue
			}

			obj, ok := info.ObjectOf(fn.Name).(*types.Func)

			if !ok {
				continue
			}

			decls = append(decls, decl{obj: obj, body: fn.Body, params: sizedParams(info, fn, obj)})
		}
	}

	for _, literal := range literals {
		decls = append(decls, decl{obj: literal, body: literal.lit.Body})
	}

	carriers := map[types.Object][]callDepthCarrier{}

	carriersOf := func(callee *types.Func) []callDepthCarrier {
		if isCallDepthSink(callee) {
			return []callDepthCarrier{{index: 0, offset: 0}}
		}

		if callee.Pkg() == pkg {
			return carriers[callee.Origin()]
		}

		return importedCallDepthCarriers(loaded, callee.Pkg())[callee.Origin()]
	}

	// visit calls fn for every call d's own body (not a nested literal) makes to a carrier, with the call's
	// arguments as the callee's parameters number them: a method expression (`T.M(recv, ...)`) passes its receiver
	// first, so its parameters start one argument later.
	visit := func(d decl, fn func(args []ast.Expr, carrier callDepthCarrier)) {
		ast.Inspect(d.body, func(n ast.Node) bool {
			if _, isLit := n.(*ast.FuncLit); isLit {
				return false
			}

			call, ok := n.(*ast.CallExpr)

			if !ok {
				return true
			}

			callee, ok := namedFunction(info, call.Fun).(*types.Func)

			if !ok || callee.Pkg() == nil {
				return true
			}

			args := call.Args

			if selector, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSelector {
				if selection := info.Selections[selector]; selection != nil && selection.Kind() == types.MethodExpr && len(args) > 0 {
					args = args[1:]
				}
			}

			for _, carrier := range carriersOf(callee) {
				if carrier.index < len(args) && !(call.Ellipsis.IsValid() && carrier.index == len(args)-1) {
					fn(args, carrier)
				}
			}

			return true
		})
	}

	for changed := true; changed; {
		changed = false

		for _, d := range decls {
			visit(d, func(args []ast.Expr, carrier callDepthCarrier) {
				index, k, ok := callDepthParamArg(info, args[carrier.index], d.params)

				if !ok {
					return
				}

				offset := k + carrier.offset - 1

				if offset > callDepthOffsetCap {
					offset = callDepthOffsetCap
				}

				for i, existing := range carriers[d.obj] {
					if existing.index == index {
						if offset > existing.offset {
							carriers[d.obj][i].offset = offset
							changed = true
						}

						return
					}
				}

				carriers[d.obj] = append(carriers[d.obj], callDepthCarrier{index: index, offset: offset})
				changed = true
			})
		}
	}

	if callers == nil {
		return carriers, nil
	}

	var seeds []types.Object

	for _, d := range decls {
		var deepest int64

		visit(d, func(args []ast.Expr, carrier callDepthCarrier) {
			if skipped := callDepthLowerBound(info, args[carrier.index]) + carrier.offset; skipped > deepest {
				deepest = skipped
			}
		})

		if deepest >= 1 {
			seeds = append(seeds, d.obj)
		}

		if deepest > 1 {
			seeds = append(seeds, callersWithinDepth(d.obj, deepest-1, callers())...)
		}
	}

	return carriers, seeds
}

// importedCallDepthCarrierSets caches, per imported package of the current load, its call-depth carriers.
var (
	importedCallDepthCarrierSets     = map[*types.Package]map[types.Object][]callDepthCarrier{}
	importedCallDepthCarrierSetsLock sync.Mutex
)

// importedCallDepthCarriers is owner's call-depth carriers as its own conversion computes them; nil for a package
// outside moduleScope (the standard library) or one whose syntax the load does not carry.
func importedCallDepthCarriers(loaded *packages.Package, owner *types.Package) map[types.Object][]callDepthCarrier {
	if loaded == nil || owner == nil {
		return nil
	}

	importedCallDepthCarrierSetsLock.Lock()
	set, cached := importedCallDepthCarrierSets[owner]
	importedCallDepthCarrierSetsLock.Unlock()

	if cached {
		return set
	}

	if source := loadedPackageSource(loaded, owner); source != nil && source.TypesInfo != nil && len(source.Syntax) == len(source.CompiledGoFiles) &&
		callerPathClosureApplies(source.Dir, build.Default.GOROOT) {
		var files []FileEntry

		for i, file := range source.Syntax {
			files = append(files, newFileEntry(file, source.CompiledGoFiles[i], false))
		}

		set, _ = callDepthAnalysis(files, source.Types, source.TypesInfo, source, nil, nil)
	}

	importedCallDepthCarrierSetsLock.Lock()
	importedCallDepthCarrierSets[owner] = set
	importedCallDepthCarrierSetsLock.Unlock()

	return set
}
