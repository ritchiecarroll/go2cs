// syscallKeepAliveAnalysis.go - Gbtc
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

// syscallFunnelFuncNames names the funnel functions whose uintptr arguments must be treated as
// live pointers. The set is Go's own `//go:uintptrkeepalive` set — a uintptr argument derived from
// a pointer is only guaranteed to name live storage for calls into exactly this set (see
// unsafe.Pointer's own doc comment, rule (4), which the converted unsafe.cs carries verbatim);
// everywhere else — including a plain call recorded on a variable first — Go itself gives no such
// guarantee, so this converter fix reproduces Go's own contract rather than inventing a broader
// one. Censused against GOROOT (go1.23.12, `//go:uintptrkeepalive` outside cmd/) on 2026-09-02:
// exactly four declarations, all in package syscall — RawSyscall, RawSyscall6 (syscall_linux.go:50,
// 58) and Syscall, Syscall6 (:69, 91).
//
// Two members are here for a go2cs-specific reason Go's directive set does not have to state, and
// both rest on the same fact: the CLR heap MOVES, where Go's does not. Go needs uintptrkeepalive
// only against STACK COPYING (which is why its funnels are also //go:nosplit and why an assembly
// funnel needs no directive at all); a managed address handed across a native boundary here is
// pinned for the LIFETIME OF THE BOX that produced it (golib `ж<T>.EnsureStableAddress`, whose
// GCHandle is an instance field released with the box), so an unheld box is a relocatable buffer
// the kernel may still be writing through. Hence:
//
//   - the Windows funnels Syscall9/12/15/18/N, which carry no Go directive: go2cs's syscalln
//     (src/core/syscall/windows/dll_windows.cs) dispatches through a raw delegate*-unmanaged calli
//     with no marshaling layer of its own, so the managed side is responsible for honoring the
//     contract explicitly — the .NET P/Invoke marshaler would normally do it for a POINTER-typed
//     parameter, but every argument here arrives as a bare numeric uintptr, indistinguishable from
//     any other integer once computed;
//   - internal/runtime/syscall.Syscall6 (see syscallFunnelPackagePaths), which carries no Go
//     directive because it is written in assembly — but in this corpus it is the BOTTOM of the
//     Linux boundary itself ([LibraryImport("libc","syscall")], reached by every syscall-package
//     funnel), and its own package calls it with the pointer-derived shape (EpollCtl,
//     internal/runtime/syscall/syscall_linux.go:36).
var syscallFunnelFuncNames = map[string]bool{
	"RawSyscall": true, "RawSyscall6": true,
	"Syscall": true, "Syscall6": true, "Syscall9": true,
	"Syscall12": true, "Syscall15": true, "Syscall18": true,
	"SyscallN": true,

	// darwin's funnels (Q49, 2026-09-05). On darwin the syscall package reaches libc through the
	// lowercase trampoline funnels — `syscall`, `syscall6`, `syscall6X`, `syscallX`, `syscallPtr`,
	// `rawSyscall`, `rawSyscall6` (syscall/syscall_darwin.go:327-332, bodies provided by the runtime
	// through //go:linkname) — and the set above, written per Linux's and Windows's spelling, named
	// none of them. Measured before the widening, at master db9e95841: the emitted syscall/darwin
	// folder carried 75 funnel call lines with 101 pointer-derived arguments (51 inline
	// `(uintptr)Ꮡbox`, 50 two-step `(uintptr)_pN`) and ZERO System.GC.KeepAlive — the pin hole the
	// fix closed on Windows (281 protected sites) and Linux (138) was open on darwin at 0, and the
	// census guard read green there because a file with no temps and no KeepAlives passed
	// trivially. The names are matched by go/types identity in package `syscall` exactly like the
	// others; no other platform's syscall package declares them, so the widening is darwin-only by
	// construction (the two-seeded three-target diff predicts 0 Windows and 0 Linux files).
	"syscall": true, "syscall6": true, "syscall6X": true, "syscallX": true,
	"syscallPtr": true, "rawSyscall": true, "rawSyscall6": true,
}

// syscallFunnelPackagePaths names the packages whose members syscallFunnelFuncNames applies to.
// Matching on the PATH rather than on the name alone is what keeps a same-named function in an
// unrelated package from false-matching; both paths declare only funnels of this shape among these
// names (internal/runtime/syscall declares Syscall6 and nothing else the map names), so one shared
// name set covers both without a per-package table.
//
// crypto/x509/internal/macos is the third path (2026-09-05): it declares its OWN `syscall` funnel
// (corefoundation.go: `func syscall(fn, a1, a2, a3, a4, a5 uintptr, f1 float64) uintptr`, a libc
// trampoline over abi.FuncPCABI0 exactly like package syscall's darwin ones) and no other function
// among these names — measured as the one raw pointer-derived funnel argument outside package
// syscall on darwin, CFNumberGetValue's `uintptr(unsafe.Pointer(&value))`.
//
// ⚠ A PATH IS RELEASE-SPECIFIC, and a moved package fails SILENTLY here: its callers simply stop
// being funnel calls, the pointer arguments go unpinned, and the package still compiles. Go 1.26
// moved Syscall6 to internal/runtime/syscall/linux (the package split into linux/ and windows/), and
// the 1.26 emission of its EpollWait/EpollCtl/Open/Read passed `(uintptr)ev`, `(uintptr)Ꮡevent`,
// `(uintptr)Ꮡpath` and `(uintptr)p0` to Syscall6 with no KeepAlive (the i9's H5 re-run, 2026-10-15),
// where the 1.24 emission pinned them. Both paths stay: the converter still converts a 1.24 GOROOT.
// The windows half declares only StdCall, whose arguments travel in a *StdCallInfo struct rather
// than as `uintptr(...)` call arguments, so it is not a funnel of this shape.
//
// TestSyscallFunnelPackagePathsAreRealPackages holds every entry to the GOROOT under test: a live
// entry must be a real std package for some GOOS, a retired one (syscallFunnelRetiredPaths) must be
// gone from any release at or past its retirement. The next move fails it by name.
var syscallFunnelPackagePaths = map[string]bool{
	"syscall":                        true,
	"internal/runtime/syscall":       true,
	"internal/runtime/syscall/linux": true,
	"crypto/x509/internal/macos":     true,
}

// syscallFunnelRetiredPaths names the syscallFunnelPackagePaths entries kept only for an OLDER
// GOROOT, each with the Go release that removed the package.
var syscallFunnelRetiredPaths = map[string]string{
	"internal/runtime/syscall": "go1.26",
}

// syscallFunnelCall reports whether callExpr calls one of the funnel functions — resolved via
// go/types, matching flag.Set's own `fn.Pkg().Path()+"."+fn.Name()` idiom (testConversion.go)
// rather than a name-only guess, so a same-named function in an unrelated package can never
// false-match.
func syscallFunnelCall(info *types.Info, callExpr *ast.CallExpr) bool {
	var ident *ast.Ident

	switch fun := callExpr.Fun.(type) {
	case *ast.Ident:
		ident = fun
	case *ast.SelectorExpr:
		ident = fun.Sel
	default:
		return false
	}

	fn, ok := info.Uses[ident].(*types.Func)

	return ok && fn.Pkg() != nil && syscallFunnelPackagePaths[fn.Pkg().Path()] && syscallFunnelFuncNames[fn.Name()]
}

// windowsProcPackagePaths names the packages whose Proc and LazyProc call a DLL's function by their Call method.
var windowsProcPackagePaths = map[string]bool{"syscall": true, "golang.org/x/sys/windows": true}

// windowsProcCall reports whether callExpr is `proc.Call(…)` on a *Proc or *LazyProc of those packages.
func windowsProcCall(info *types.Info, callExpr *ast.CallExpr) bool {
	selector, ok := ast.Unparen(callExpr.Fun).(*ast.SelectorExpr)

	if !ok {
		return false
	}

	fn, ok := info.Uses[selector.Sel].(*types.Func)

	if !ok || fn.Name() != "Call" || fn.Pkg() == nil || !windowsProcPackagePaths[fn.Pkg().Path()] {
		return false
	}

	receiver := fn.Type().(*types.Signature).Recv()

	if receiver == nil {
		return false
	}

	pointer, ok := types.Unalias(receiver.Type()).(*types.Pointer)

	if !ok {
		return false
	}

	named, ok := types.Unalias(pointer.Elem()).(*types.Named)

	return ok && (named.Obj().Name() == "Proc" || named.Obj().Name() == "LazyProc")
}

// markSystemCallPointers records each `unsafe.Pointer(x)` that stands in a system call's argument as
// `uintptr(unsafe.Pointer(x))`, so that it renders as x's box and the cast reads the box's own number.
//
// For x a pointer to a pointer (`var p *T; SyscallN(proc, uintptr(unsafe.Pointer(&p)))`) that number is a token, which
// the call resolves: it passes a copy, and turns the word the system wrote into a pointer. The general form
// `@unsafe.Pointer.FromBox(Ꮡp)` reads the address of the .NET reference itself, and the system then stored a number over
// a live reference (issue 107).
func (v *Visitor) markSystemCallPointers(callExpr *ast.CallExpr) {
	if !syscallFunnelCall(v.info, callExpr) && !windowsProcCall(v.info, callExpr) {
		return
	}

	for _, arg := range callExpr.Args {
		operand := pointerDerivedArgSource(v.info, ast.Unparen(arg))

		if operand == nil {
			continue
		}

		if inner, ok := ast.Unparen(operand).(*ast.CallExpr); ok && v.callExprIsTypeConversion(inner) {
			if v.systemCallPointers == nil {
				v.systemCallPointers = map[*ast.CallExpr]bool{}
			}

			v.systemCallPointers[inner] = true
		}
	}
}

// pointerDerivedArgSource returns the unsafe.Pointer-typed OPERAND of a `uintptr(...)` conversion
// standing in a funnel call's argument list — the shape Go's own rule (4) covers, and the shape
// whose lifetime this file extends.
//
// The predicate is the GO COMPILER'S, transcribed rather than paraphrased. cmd/compile decides
// uintptrkeepalive in escape.rewriteArgument (cmd/compile/internal/escape/call.go): an argument is
// rewritten into a kept-alive temp when it is an OCONVNOP whose operand type `IsUnsafePtr()` and
// whose own type `IsUintptr()` — a test on the operand's TYPE, with no requirement that the
// operand be a literal `unsafe.Pointer(X)` conversion. So BOTH of Go's own idioms are inside the
// guarantee:
//
//   - the inline form, `uintptr(unsafe.Pointer(&x))`, which mksyscall emits for a scalar argument;
//   - the TWO-STEP form, `_p0 = unsafe.Pointer(&p[0])` … `uintptr(_p0)`, which mksyscall emits for
//     every `[]byte` argument — 16 calls in GOROOT go1.23.12's syscall/zsyscall_linux_amd64.go and
//     13 in zsyscall_darwin_amd64.go, `read`, `write`, `pread`, `pwrite`, `recvfrom` and `sendto`
//     among them.
//
// This function matched only the first form until 2026-09-04, on a reading of rule (4) ("the
// conversion must appear in the argument list") that took "through an intermediate variable" to
// exclude the two-step form. What may not travel through a variable is the UINTPTR; the
// unsafe.Pointer may, and Go's own generated wrappers do exactly that. The consequence was
// measured rather than argued: every converted read and write handed the kernel a managed buffer
// address with nothing holding the box that pins it, and sixteen concurrent TLS connections over
// the converted stack died SIGSEGV in five seconds, 3/3.
//
// Returns nil for anything else — a plain integer argument (`uintptr(access)`), or an
// already-computed uintptr passed through a variable, which is outside Go's guarantee too (the
// compiler's test is on the operand being an unsafe POINTER) and so outside this fix's job.
//
// The returned node marks the argument as pointer-derived; convSyscallFunnelCall converts the
// WHOLE argument through the general path and recovers the value by stripping the rendered
// `(uintptr)` cast, so the operand is never converted in isolation here.
func pointerDerivedArgSource(info *types.Info, arg ast.Expr) ast.Expr {
	outer, ok := arg.(*ast.CallExpr)

	if !ok || len(outer.Args) != 1 || !exprNamesType(info, outer.Fun, "", "uintptr") {
		return nil
	}

	operand := outer.Args[0]
	operandType := info.TypeOf(operand)

	if operandType == nil {
		return nil
	}

	basic, ok := operandType.Underlying().(*types.Basic)

	if !ok || basic.Kind() != types.UnsafePointer {
		return nil
	}

	return operand
}

// exprNamesType reports whether expr — a bare identifier or a qualified selector — resolves to
// the type pkgPath.typeName. pkgPath == "" matches a universe-scope type (uintptr has no
// package); anything else matches a package-scoped type (unsafe.Pointer).
func exprNamesType(info *types.Info, expr ast.Expr, pkgPath, typeName string) bool {
	var ident *ast.Ident

	switch e := expr.(type) {
	case *ast.Ident:
		ident = e
	case *ast.SelectorExpr:
		ident = e.Sel
	default:
		return false
	}

	tn, ok := info.Uses[ident].(*types.TypeName)

	if !ok || tn.Name() != typeName {
		return false
	}

	if pkgPath == "" {
		return tn.Pkg() == nil
	}

	return tn.Pkg() != nil && tn.Pkg().Path() == pkgPath
}

// syscallFunnelUintptrCastPrefix is the exact leading text the GENERAL conversion path renders for
// a `uintptr(unsafe.Pointer(X))` argument: convCallExpr's basic-numeric-conversion tail casts a
// call/address-of operand with no extra parens of its own (targetIsBasic, needsParentheses and
// castOperandNeedsParens both false for the call/&-shaped operands this pattern always has), and
// the inner unsafe.Pointer(X) conversion's own peephole (markDeadUnsafePointerBox) elides its
// wrapper so the box stands alone — confirmed against real corpus output (`(uintptr)Ꮡsystemname`).
// convSyscallFunnelCall strips exactly this prefix to recover the box expression; see its own
// comment for why the whole argument is converted rather than the inner operand in isolation.
const syscallFunnelUintptrCastPrefix = "(uintptr)"

// convSyscallFunnelCall emits a call to one of the funnel functions (syscallFunnelCall) with each
// pointer-derived argument (pointerDerivedArgSource) routed through a statement-scoped temp
// holding the box itself, cast to uintptr at the call site — reproducing Go's own uintptrkeepalive
// contract (the temp is what visitStmt's drainSyscallKeepAlive keeps alive after the statement,
// via v.pendingSyscallKeepAlive) rather than converting straight to a bare uintptr with nothing
// left referencing the box that produced it. Every other argument converts exactly as the general
// call path would.
//
// The box expression is recovered by converting the WHOLE `uintptr(unsafe.Pointer(X))` argument
// through the GENERAL path (v.convExpr(arg, nil) — the same call the non-pointer-derived branch
// below already makes for every other argument) and stripping the leading cast
// (syscallFunnelUintptrCastPrefix) its own peephole guarantees, rather than converting X in
// isolation. An earlier version of this function took the second, narrower path and broke on a
// boxed VALUE parameter whose prologue rebinds it to a dereferenced ref-local before the funnel
// call is ever reached (internal/syscall/windows/registry's RegCreateKeyExW: `ref var sa = ref
// Ꮡsa.DerefOrNull();`) — converting the bare Go-source identifier `sa` in isolation picked up the
// REBOUND VALUE the ref-local now names, not the box (CS0030: `SecurityAttributes` → `uintptr`).
// Routing through the whole argument reuses whatever context-dependent rebinding the general path
// already applies to X, so that class of mismatch cannot recur silently: a genuinely unexpected
// shape now panics (below) instead of quietly capturing the wrong value — the loud failure this
// design specifically trades the narrow bug for.
func (v *Visitor) convSyscallFunnelCall(callExpr *ast.CallExpr) string {
	calleeIdentContext := DefaultIdentContext()
	calleeIdentContext.suppressGenericTypeArgs = true
	funcExpr := v.convExpr(callExpr.Fun, []ExprContext{calleeIdentContext})

	args := make([]string, len(callExpr.Args))
	temps := make(map[int]string)

	// The statement's own prelude, or a var declaration of several names' keep-alive sink.
	declSink := v.hoistedDecls

	// Go reads the pointer where the argument stands. Where the call is the whole value of its statement, nothing runs
	// between the statement's start and the argument that could change it, so the temp takes the box ahead of the
	// statement. Anywhere else (after && or ||, in a loop condition, inside an operand) an earlier operand may change the
	// pointer, and a loop condition reads it again every iteration: the temp is declared ahead with the box's type and
	// no read (a false conditional never evaluates the box), and takes the box at the argument.
	atArgument := !v.syscallFunnelRootCalls[callExpr]

	if declSink == nil {
		declSink = v.syscallKeepAliveDeclSink
	}

	for i, arg := range callExpr.Args {
		source := pointerDerivedArgSource(v.info, arg)

		if source == nil {
			args[i] = v.convExpr(arg, nil)

			// A spread last argument, `syscall.SyscallN(cb, args...)`, keeps its spread operator as
			// convExprList's general path writes it; without it the slice reaches the variadic
			// uintptr parameter as one argument (CS1503). A spread of untyped nil passes the
			// parameter's nil slice, as the general path does (spreadNilSlice).
			if callExpr.Ellipsis.IsValid() && i == len(callExpr.Args)-1 {
				if nilSlice, ok := v.spreadNilSlice(callExpr); ok {
					args[i] = nilSlice
				}

				args[i] += "." + EllipsisOperator
			}

			continue
		}

		fullExpr := v.convExpr(arg, nil)

		if !strings.HasPrefix(fullExpr, syscallFunnelUintptrCastPrefix) {
			panic(fmt.Sprintf(
				"@convSyscallFunnelCall - pointer-derived argument %d (%s) did not render with the expected %q cast prefix (got %q) — markDeadUnsafePointerBox's peephole contract has changed underneath this emission",
				i, v.getPrintedNode(arg), syscallFunnelUintptrCastPrefix, fullExpr,
			))
		}

		boxExpr := fullExpr[len(syscallFunnelUintptrCastPrefix):]
		tempName := fmt.Sprintf("ᴋ%d", v.syscallKeepAliveCounter)
		v.syscallKeepAliveCounter++

		if declSink != nil {
			if !atArgument {
				v.syscallKeepAliveAheadDecls++
			}

			if atArgument {
				declSink.WriteString(fmt.Sprintf("%s%svar %s = false ? %s : default;", v.newline, v.indent(v.indentLevel), tempName, boxExpr))
			} else {
				declSink.WriteString(fmt.Sprintf("%s%svar %s = %s;", v.newline, v.indent(v.indentLevel), tempName, boxExpr))
			}
		}

		v.pendingSyscallKeepAlive = append(v.pendingSyscallKeepAlive, tempName)

		if atArgument {
			args[i] = fmt.Sprintf("(uintptr)(%s = %s)", tempName, boxExpr)
		} else {
			args[i] = fmt.Sprintf("(uintptr)%s", tempName)
		}

		temps[i] = tempName
	}

	pointerArgs := make(map[int]string, len(temps))

	for i := range temps {
		pointerArgs[i] = args[i]
	}

	// A Win32 OVERLAPPED argument, and the handle observers, take the user-owned IOCP door
	// (overlappedDoor.go).
	v.applyOverlappedDoor(callExpr, args, temps)

	// The door reads the OVERLAPPED's temp, and the temps of the arguments it retains, inside the argument it rewrites.
	// A temp that takes its box at the argument is assigned only in the argument text the door replaced, so it would
	// read a temp never assigned.
	for i, arg := range pointerArgs {
		if atArgument && args[i] != arg {
			panic(fmt.Sprintf("go2cs cannot convert this overlapped I/O call, %s: its OVERLAPPED must be read before the call, and here it is read at the argument (after && or ||, in a loop condition or inside another expression); assign its results first with := or =. docs/Limitations.md, user-owned IOCP", funnelProcName(callExpr)))
		}
	}

	// A position with no statement before it (a package-level initializer, a case label) has nowhere to declare a pointer's keep-alive temp in: the temp would be undeclared (CS0103) and its
	// KeepAlive drained after an unrelated statement. The door's own stops fire first, above. At package level no
	// sink is ever set (every hoistedDecls setter is a function's statement or a statement prelude, and only a var
	// declaration of several names in a function sets syscallKeepAliveDeclSink), so there the position is always
	// the initializer itself, and the stop says so.
	if declSink == nil && len(temps) > 0 {
		name := funnelProcName(callExpr)

		if name == "" {
			name = v.getPrintedNode(callExpr.Fun)
		}

		if !v.inFunction {
			panic(fmt.Sprintf("go2cs: a %s call in a package-level initializer cannot pass a pointer (the temp that keeps it alive has no statement to be declared in); call it from a function. docs/Limitations.md, system calls", name))
		}

		panic(fmt.Sprintf("go2cs: a %s call here cannot pass a pointer (a case label or another position with no statement before it has nowhere to declare the temp that keeps it alive); assign its results first with := or =. docs/Limitations.md, system calls", name))
	}

	// The hoisted-decls convention is a LEADING newline+indent per entry (see visitExprStmt's own
	// comment on its hoistBuf), so the statement that follows — assembled by the caller from this
	// function's return value — needs its OWN leading newline+indent too, or it lands glued onto
	// this call's last temp declaration on one line. Every other hoistedDecls producer in the
	// corpus is a func-literal capture, always followed by more expression text on the SAME line
	// (an argument list, a lambda body) where that would be correct; a funnel call is always the
	// whole RHS of a standalone statement, the one shape where the following text is a new
	// statement in its own right.
	if declSink != nil && len(v.pendingSyscallKeepAlive) > 0 {
		declSink.WriteString(v.newline + v.indent(v.indentLevel))
	}

	return fmt.Sprintf("%s(%s)", funcExpr, strings.Join(args, ", "))
}

// rejectDeferredSyscallKeepAlive panics if a DEFERRED or SPAWNED funnel call carries a
// pointer-derived argument — the one funnel shape convCallExpr's general path cannot carry, and
// the reason that fall-through is a rejection rather than a silent widening.
//
// The uintptrkeepalive contract this file implements is STATEMENT-scoped: the ᴋ temps
// convSyscallFunnelCall hoists are kept alive by drainSyscallKeepAlive, which visitStmt runs
// immediately after the statement it just converted. Under `defer`/`go` the STATEMENT is the
// defer/go statement while the CALL runs at unwind (or on another goroutine), so the emitted
// `GC.KeepAlive(ᴋN)` would fire before the syscall it protects — reintroducing, silently, exactly
// the lifetime bug the machinery exists to prevent. A defer-scoped keepalive is a different
// contract (the box must be captured BY the thunk and released after it returns), which is a
// design, not a patch.
//
// Go 1.23.12 contains no such call. Censused 2026-09-02 over the whole GOROOT: exactly two
// deferred funnel calls exist — runtime/memmove_linux_amd64_test.go:44 (`defer
// syscall.Syscall(syscall.SYS_MUNMAP, base+off, 65536, 0)`) and race/race_windows_test.go:33
// (`defer syscall.Syscall(VirtualFree.Addr(), 3, mem, 1<<20, MEM_RELEASE)`) — and neither has a
// pointer-derived argument; both pass integers only. There are no spawned ones. So the shape is
// rejected LOUDLY rather than emitted with a keepalive that keeps nothing alive: the same trade
// convSyscallFunnelCall's own cast-prefix panic already makes one door over, and the panic text
// names the real remedy rather than the symptom.
func (v *Visitor) rejectDeferredSyscallKeepAlive(callExpr *ast.CallExpr) {
	for i, arg := range callExpr.Args {
		if pointerDerivedArgSource(v.info, arg) == nil {
			continue
		}

		panic(fmt.Sprintf(
			"@rejectDeferredSyscallKeepAlive - deferred/spawned syscall funnel call has pointer-derived argument %d (%s): the uintptrkeepalive contract is statement-scoped, so its GC.KeepAlive would run at the defer/go statement while the syscall itself runs at unwind. Go 1.23.12 contains no call of this shape; carrying one needs a defer-scoped keepalive design (the box captured by the thunk, released after it returns), not an emission",
			i, v.getPrintedNode(arg),
		))
	}
}

// bridgedWrapperKeepAliveBoxes — the pin-lifetime class's MANAGED-callee member (Q49, 2026-09-05).
//
// The shape is `f(g(unsafe.Pointer(&x)))` where g RETURNS unsafe.Pointer — in std, g is
// runtime.noescape or internal/abi.NoEscape and nothing else — and x is minted in the calling
// frame. The converter renders every value-consumed call whose result type is unsafe.Pointer with a
// `(uintptr)` prefix (convCallExpr: `constructType = "(uintptr)"`), so the Pointer g returns is
// flattened to its number and re-wrapped by f's `@unsafe.Pointer` parameter with NO retained
// source: `memhash32((uintptr)noescape(@unsafe.Pointer.FromPinnedBox(Ꮡi)), seed)`. Nothing
// references Ꮡi past the mint, the provenance record validates on read, and a collection between
// the mint and the callee's resolve retires the entry — runtime's int32Hash refused by name inside
// TestSmhasherWindowed (C1's guard arm 7 reproduces it every run). A BARE `f(unsafe.Pointer(&x))`
// argument carries no bridge (the Pointer flows into the parameter retaining its box) and is
// outside the class.
//
// The remedy is the syscall funnel's, one callee kind over: the frame-minted box is named for a
// System.GC.KeepAlive after the statement (drainSyscallKeepAlive, or visitReturnStmt's hoist when
// the call is a `return`), so the box outlives the call exactly as Go's own liveness keeps `&x`
// alive through it. Censused by structure over the emitted corpus before the cut: 12 members on
// Linux (runtime/alg.cs 5, map_faststr.cs 4, traceback.cs 1, linux/netpoll_epoll.cs 2), 10 on
// Windows and darwin — dead sites included, because the emission is structural.
//
// Returns the box names (`Ꮡx`) of every frame-minted local whose address feeds a bridged
// unsafe.Pointer-returning call in callExpr's argument list; nil for every other call.
func (v *Visitor) bridgedWrapperKeepAliveBoxes(callExpr *ast.CallExpr) []string {
	var boxes []string

	// A CONVERSION is not a call: `mp.libcall.args = uintptr(noescape(unsafe.Pointer(&a0)))`
	// STORES the number, and a KeepAlive drained after the store would hold the box exactly as
	// far as the store — the stored-number shape is outside the class (nothing statement-scoped
	// can hold it) and the arm must not claim it. Measured 2026-09-05 on the Windows target: the
	// arm without this exclusion reached nine such sites (the eight stdcallN wrappers in
	// runtime/os_windows.go, mstart0 in runtime/proc.go) that the prediction had named OUT.
	if tv, ok := v.info.Types[callExpr.Fun]; ok && tv.IsType() {
		return nil
	}

	for _, arg := range callExpr.Args {
		if inner, ok := arg.(*ast.CallExpr); ok && isBridgedUnsafePointerCall(v.info, inner) {
			v.collectFrameMintedUnsafePointerBoxes(inner, &boxes)
		}
	}

	return boxes
}

// isBridgedUnsafePointerCall reports whether expr is a CALL (not a conversion, not a builtin)
// whose result type is unsafe.Pointer — the exact class convCallExpr renders with the `(uintptr)`
// bridge that strips a Pointer's retained source.
func isBridgedUnsafePointerCall(info *types.Info, expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)

	if !ok {
		return false
	}

	if tv, ok := info.Types[call.Fun]; ok && (tv.IsType() || tv.IsBuiltin()) {
		return false
	}

	resultType := info.TypeOf(call)

	if resultType == nil {
		return false
	}

	basic, ok := resultType.Underlying().(*types.Basic)

	return ok && basic.Kind() == types.UnsafePointer
}

// collectFrameMintedUnsafePointerBoxes walks a bridged call's arguments for `unsafe.Pointer(&x)`
// conversions of frame-minted locals (parameters included — a parameter whose address is taken is
// re-minted as a heap box in the prologue), recursing through nested bridged calls
// (`f(g(h(unsafe.Pointer(&x))))`). The box name is spelled the way convUnaryExpr spells `&x`.
func (v *Visitor) collectFrameMintedUnsafePointerBoxes(call *ast.CallExpr, boxes *[]string) {
	for _, arg := range call.Args {
		inner, ok := arg.(*ast.CallExpr)

		if !ok {
			continue
		}

		if exprNamesType(v.info, inner.Fun, "unsafe", "Pointer") && len(inner.Args) == 1 {
			if unary, ok := inner.Args[0].(*ast.UnaryExpr); ok && unary.Op == token.AND {
				if ident, ok := unary.X.(*ast.Ident); ok && v.isFrameMintedVar(ident) {
					*boxes = append(*boxes, AddressPrefix+v.boxBaseName(ident))
				}
			}

			continue
		}

		if isBridgedUnsafePointerCall(v.info, inner) {
			v.collectFrameMintedUnsafePointerBoxes(inner, boxes)
		}
	}
}

// isFrameMintedVar reports whether ident names a variable declared inside a function — a local
// or a parameter — as opposed to a package-level variable (a static field, alive for the process)
// or a struct field (whose box is its container's). Only a frame-minted box can die under the call
// that holds its number.
func (v *Visitor) isFrameMintedVar(ident *ast.Ident) bool {
	obj, ok := v.info.ObjectOf(ident).(*types.Var)

	if !ok || obj.IsField() || obj.Pkg() == nil || obj.Parent() == nil {
		return false
	}

	return obj.Parent() != obj.Pkg().Scope()
}

// rejectDeferredBridgedWrapper mirrors rejectDeferredSyscallKeepAlive for the wrapper class: a
// DEFERRED or SPAWNED call carrying a bridged-wrapper argument would drain its KeepAlive at the
// defer/go statement, before the call runs. Go 1.23.12 has no such site (the structural census
// found the class only in plain returns, assignments and expression statements); it is refused by
// name rather than emitted with a keepalive that keeps nothing alive.
func (v *Visitor) rejectDeferredBridgedWrapper(callExpr *ast.CallExpr, boxes []string) {
	panic(fmt.Sprintf(
		"@rejectDeferredBridgedWrapper - deferred/spawned call %s carries a bridged unsafe.Pointer-returning argument over frame-minted %v: the keep-alive contract is statement-scoped and a defer/go statement is not the call — a thunk-captured retention is a design, not a patch",
		v.getPrintedNode(callExpr), boxes,
	))
}

// drainSyscallKeepAlive emits `GC.KeepAlive(temp);` for every temp convSyscallFunnelCall recorded
// while converting the statement visitStmt just finished, and clears the pending list — called
// unconditionally after both visitAssignStmt and visitExprStmt so a syscall-funnel call reached
// through either statement shape is covered, and so a statement that recorded none leaves nothing
// behind for the next one to misattribute.
func (v *Visitor) drainSyscallKeepAlive() {
	if len(v.pendingSyscallKeepAlive) == 0 {
		return
	}

	for _, name := range dedupeKeepAliveNames(v.pendingSyscallKeepAlive) {
		v.outputBuilder.WriteString(fmt.Sprintf("%s%s%s", v.newline, v.indent(v.indentLevel), keepAliveStatement(name)))
	}

	v.pendingSyscallKeepAlive = nil
}

// assertNoPendingKeepAlive is the FRAME-boundary contract: visitStmt drains every statement's own
// pending KeepAlives after the statement, and convFuncLit converts a literal's body against an
// EMPTY list and restores the enclosing statement's afterwards, so a box named in one frame can
// never be drained in another. No statement shape reaches it — its job is to make a future
// producer that names a box OUTSIDE any statement loud rather than misattributed; the unit arm in
// syscallFunnelSet_test.go is what proves it fires.
func (v *Visitor) assertNoPendingKeepAlive(where string) {
	if len(v.pendingSyscallKeepAlive) > 0 {
		panic(fmt.Sprintf("@assertNoPendingKeepAlive - %s ends with undrained KeepAlive boxes %v: a frame-minted box was named by a call no statement drained", where, v.pendingSyscallKeepAlive))
	}
}

// rejectForClauseKeepAlive panics when a `for` INIT or POST clause names a box for a KeepAlive.
// Both clauses are emitted INSIDE the C# `for (…; …; …)` header, where no statement can follow
// them, so the drain visitStmt runs after every other statement has nowhere to land there. The
// shape has no member in the corpus (measured 2026-09-05, three targets); a loud refusal beats a
// KeepAlive spliced into the header.
func (v *Visitor) rejectForClauseKeepAlive(stmt ast.Stmt) {
	if len(v.pendingSyscallKeepAlive) > 0 {
		// An entry is a box name or a door statement behind its marker prefix: print each as the statement
		// it would have run.
		statements := make([]string, len(v.pendingSyscallKeepAlive))

		for i, name := range v.pendingSyscallKeepAlive {
			statements[i] = keepAliveStatement(name)
		}

		panic(fmt.Sprintf("@rejectForClauseKeepAlive - for-clause statement %s queues %s, which has no statement to follow it", v.getPrintedNode(stmt), strings.Join(statements, " ")))
	}
}

// dedupeKeepAliveNames keeps one KeepAlive per name in first-seen order: the wrapper class names a
// frame-minted BOX rather than a fresh temp, so a statement whose call takes the same box twice
// (`f(noescape(unsafe.Pointer(&x)), noescape(unsafe.Pointer(&x)))`) records it twice.
func dedupeKeepAliveNames(names []string) []string {
	seen := make(map[string]bool, len(names))
	unique := names[:0:0]

	for _, name := range names {
		if seen[name] {
			continue
		}

		seen[name] = true
		unique = append(unique, name)
	}

	return unique
}

// collectSyscallFunnelRoots records the calls of file that their statement evaluates first: nothing the statement runs
// comes before them, so nothing can change a pointer they pass between the statement's start and the argument. A funnel
// call there takes its keep-alive temps' boxes ahead of the statement (convSyscallFunnelCall); one anywhere else (after
// && or ||, a later operand, a loop condition, which runs again every iteration) takes them at the argument, where Go
// reads the pointer.
//
// The first-evaluated chain starts at an expression statement's expression, the first value of an assignment whose left
// side evaluates nothing (names and fields of them; sideEffectFree), of a var declaration and of a return, and the
// condition of an if or the tag of a switch with no init statement. It follows the leftmost operand: of a binary or
// unary expression, through parentheses, and into the first argument of a call whose function evaluates nothing.
func (v *Visitor) collectSyscallFunnelRoots(file *ast.File) {
	v.syscallFunnelRootCalls = map[*ast.CallExpr]bool{}

	var chain func(expr ast.Expr)

	chain = func(expr ast.Expr) {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			chain(e.X)
		case *ast.BinaryExpr:
			chain(e.X)
		case *ast.UnaryExpr:
			chain(e.X)
		case *ast.CallExpr:
			v.syscallFunnelRootCalls[e] = true

			if len(e.Args) > 0 && sideEffectFree(v.info, e.Fun) {
				chain(e.Args[0])
			}
		}
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.ExprStmt:
			chain(n.X)
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if !sideEffectFree(v.info, lhs) {
					return true
				}
			}

			chain(n.Rhs[0])
		case *ast.ValueSpec:
			if len(n.Values) > 0 {
				chain(n.Values[0])
			}
		case *ast.ReturnStmt:
			if len(n.Results) > 0 {
				chain(n.Results[0])
			}
		case *ast.IfStmt:
			if n.Init == nil {
				chain(n.Cond)
			}
		case *ast.SwitchStmt:
			if n.Init == nil && n.Tag != nil {
				chain(n.Tag)
			}
		case *ast.ForStmt:
			// A loop condition runs every iteration. A funnel call it evaluates first spreads its results into the
			// call around it, which spills the condition into the loop body, so the temp's declaration runs every
			// iteration too; visitForStmt stops a condition that keeps such a declaration ahead of the loop.
			if n.Cond != nil {
				chain(n.Cond)
			}
		}

		return true
	})
}
