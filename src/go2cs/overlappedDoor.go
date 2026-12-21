// overlappedDoor.go - Gbtc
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
	"go/types"
	"strings"
)

// The user-owned IOCP door (golib GoOverlappedDoor). A Windows system call whose argument is a
// Go *Overlapped hands the kernel an address the kernel keeps writing after the call returns and
// hands back at a dequeue, where Go code recovers the enclosing struct from it (fsnotify, go-winio).
// The CLR moves that struct, and a struct holding references has no Go layout to read back, so a
// funnel call (syscallFunnelCall) that passes one is routed through the door instead:
//
//   - a SUBMIT passes the door's native copy (Submit), and the statement after the call reports how
//     the submission went (Submitted);
//   - PostQueuedCompletionStatus posts a token (Post, then Submitted);
//   - a LOOKUP by name — CancelIoEx, GetOverlappedResult, GetOverlappedResultEx and
//     WSAGetOverlappedResult — passes the copy the door already holds (Lookup), and the three
//     harvests report the result after the call (Harvested);
//   - a DEQUEUE — a `**T` argument whose T is an Overlapped or begins with one, at offset 0 and
//     recursively (GetQueuedCompletionStatus; go-winio's **ioOperation) — turns the dequeued
//     address back into the Go pointer after the call (Dequeue);
//   - CreateIoCompletionPort, SetFileCompletionNotificationModes and CloseHandle report the handle
//     state that decides whether a synchronous success will still queue a packet.
//
// The procedure is named by the funnel's first argument, `procXxx.Addr()`, the spelling every
// mkwinsyscall-generated wrapper uses (std syscall, internal/syscall/windows, x/sys/windows,
// go-winio). Every other funnel call is untouched, and a call with no Overlapped argument and none
// of the observed names emits nothing new. Design: H rev 1-3 and P3's reads, COORD GO 2026-12-16.
const overlappedDoorClass = "global::go.golib.GoOverlappedDoor"

// overlappedDoorStatementPrefix marks a pendingSyscallKeepAlive entry that is a whole statement to
// emit after the funnel call, rather than a temp to keep alive (keepAliveStatement).
const overlappedDoorStatementPrefix = "\x00door:"

var overlappedDoorLookupProcs = map[string]bool{
	"CancelIoEx":             false,
	"GetOverlappedResult":    true,
	"GetOverlappedResultEx":  true,
	"WSAGetOverlappedResult": true,
}

// overlappedPackagePaths are the packages whose `Overlapped` is the Win32 OVERLAPPED image.
var overlappedPackagePaths = map[string]bool{
	"syscall":                  true,
	"golang.org/x/sys/windows": true,
}

// keepAliveStatement renders one pendingSyscallKeepAlive entry as the statement a drain emits.
func keepAliveStatement(name string) string {
	if strings.HasPrefix(name, overlappedDoorStatementPrefix) {
		return name[len(overlappedDoorStatementPrefix):]
	}

	return "System.GC.KeepAlive(" + name + ");"
}

func (v *Visitor) queueOverlappedDoorStatement(statement string) {
	v.pendingSyscallKeepAlive = append(v.pendingSyscallKeepAlive, overlappedDoorStatementPrefix+statement)
}

// funnelProcName reports the Win32 procedure a funnel call invokes, from its `procXxx.Addr()` first
// argument, or "" when the call has no such argument.
func funnelProcName(callExpr *ast.CallExpr) string {
	if len(callExpr.Args) == 0 {
		return ""
	}

	addr, ok := callExpr.Args[0].(*ast.CallExpr)

	if !ok || len(addr.Args) != 0 {
		return ""
	}

	sel, ok := addr.Fun.(*ast.SelectorExpr)

	if !ok || sel.Sel.Name != "Addr" {
		return ""
	}

	ident, ok := sel.X.(*ast.Ident)

	if !ok || !strings.HasPrefix(ident.Name, "proc") || len(ident.Name) == len("proc") {
		return ""
	}

	return ident.Name[len("proc"):]
}

// isOverlappedType reports whether t is a Win32 Overlapped, or (when firstField) a struct whose
// offset-0 field is one, recursively.
func isOverlappedType(t types.Type, firstField bool) bool {
	for depth := 0; t != nil && depth < 16; depth++ {
		if named, ok := t.(*types.Named); ok {
			obj := named.Obj()

			if obj.Name() == "Overlapped" && obj.Pkg() != nil && overlappedPackagePaths[obj.Pkg().Path()] {
				return true
			}
		}

		if !firstField {
			return false
		}

		st, ok := t.Underlying().(*types.Struct)

		if !ok || st.NumFields() == 0 {
			return false
		}

		t = st.Field(0).Type()
	}

	return false
}

// pointerDerivedOperand is the X of a funnel argument `uintptr(unsafe.Pointer(X))`.
func pointerDerivedOperand(info *types.Info, arg ast.Expr) ast.Expr {
	source := pointerDerivedArgSource(info, arg)

	if source == nil {
		return nil
	}

	conv, ok := source.(*ast.CallExpr)

	if !ok || len(conv.Args) != 1 || !exprNamesType(info, conv.Fun, "unsafe", "Pointer") {
		return nil
	}

	return conv.Args[0]
}

// funnelFirstParam is the index of the procedure's first parameter among a funnel call's arguments:
// SyscallN(trap, a1, ...) passes it second, Syscall/Syscall6/Syscall9/...(trap, nargs, a1, ...) third.
func funnelFirstParam(callExpr *ast.CallExpr) int {
	name := ""

	switch fun := callExpr.Fun.(type) {
	case *ast.Ident:
		name = fun.Name
	case *ast.SelectorExpr:
		name = fun.Sel.Name
	}

	if name == "SyscallN" {
		return 1
	}

	return 2
}

// overlappedDoorNeedsHandle: the calls that need the handle their first parameter names: every submit and lookup,
// and the three observers. A post and a dequeue name a port, which the door does not track.
func overlappedDoorNeedsHandle(proc string, submitsOrLooksUp bool) bool {
	switch proc {
	case "CreateIoCompletionPort", "SetFileCompletionNotificationModes", "CloseHandle":
		return true
	case "PostQueuedCompletionStatus":
		return false
	}

	return submitsOrLooksUp
}

// mentionsRoutine reports whether a funnel argument names a completion routine: an identifier whose
// name mentions "routine" (mkwinsyscall spells the parameter completionRoutine, x/sys croutine). It is
// asked only of the arguments after the OVERLAPPED, where Win32 puts the routine, so a buffer called
// routineBuf before it stays a retain.
func mentionsRoutine(arg ast.Expr) bool {
	found := false

	ast.Inspect(arg, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && strings.Contains(strings.ToLower(ident.Name), "routine") {
			found = true
		}

		return !found
	})

	return found
}

// sideEffectFree reports whether evaluating expr twice is the same as evaluating it once: an
// identifier, a constant, a field or package selector of one, or a conversion of one.
func sideEffectFree(info *types.Info, expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident, *ast.BasicLit:
		return true
	case *ast.ParenExpr:
		return sideEffectFree(info, e.X)
	case *ast.SelectorExpr:
		return sideEffectFree(info, e.X)
	case *ast.CallExpr:
		tv, ok := info.Types[e.Fun]

		return ok && tv.IsType() && len(e.Args) == 1 && sideEffectFree(info, e.Args[0])
	}

	if tv, ok := info.Types[expr]; ok && tv.Value != nil {
		return true
	}

	return false
}

// applyOverlappedDoor rewrites a funnel call's arguments and queues its after-call statements, when
// the call is one the door covers. args are the converted arguments; temps names the keep-alive temp
// each pointer-derived argument was routed through.
func (v *Visitor) applyOverlappedDoor(callExpr *ast.CallExpr, args []string, temps map[int]string) {
	proc := funnelProcName(callExpr)

	if proc == "" {
		return
	}

	// A spread argument list hides every position; the door cannot route what it cannot see.
	if callExpr.Ellipsis.IsValid() {
		return
	}

	// An operand after && or ||, or a case label, may not run: a statement after the call would run on one
	// path only, and a handle hoisted ahead of the statement would run when the operand does not.
	conditional := v.shortCircuitPrefix != nil
	queuedBefore := len(v.pendingSyscallKeepAlive)

	// A package-level initializer has no statement after it: a queued statement would be drained by the
	// first statement of the next function converted. A spread of the call's results into another call in the
	// variable's init method writes them after its tuple instead (convExprList), unless the call passes a
	// pointer: its keep-alive temps have no declaration there.
	packageLevel := !v.inFunction && (!v.overlappedDoorSpreadSink || len(temps) > 0)

	routine := "default"
	routineIndex := -1
	overlappedIndex := -1
	var dequeueTemps []string

	for i, arg := range callExpr.Args {
		if i == 0 {
			continue
		}

		if operand := pointerDerivedOperand(v.info, arg); operand != nil {
			t := v.info.TypeOf(operand)

			if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
				if isOverlappedType(ptr.Elem(), false) && overlappedIndex == -1 {
					overlappedIndex = i
					continue
				} else if inner, ok := types.Unalias(ptr.Elem()).(*types.Pointer); ok && isOverlappedType(inner.Elem(), true) {
					dequeueTemps = append(dequeueTemps, temps[i])
					continue
				}
			}
		}

		// x/sys passes the routine as croutine *byte, pointer-derived, so the name is asked of pointer
		// arguments too; only after the OVERLAPPED, where Win32 puts it.
		if routine == "default" && overlappedIndex != -1 && i > overlappedIndex && mentionsRoutine(arg) {
			routine = args[i]
			routineIndex = i
		}
	}

	// The OVERLAPPED's temp is declared ahead of the statement (convSyscallFunnelCall). A case label, a
	// package-level initializer and a var declaration of several names give it no statement to be declared
	// before, so the door would name an undeclared temp.
	if overlappedIndex != -1 && v.hoistedDecls == nil {
		panic(fmt.Sprintf("go2cs: the user-owned IOCP door cannot declare the OVERLAPPED of a %s call here (a case label, a package-level initializer, a var declaration of several names or another position with no statement before it); docs/Limitations.md, user-owned IOCP", proc))
	}

	// The handle is the procedure's first parameter, by position, whatever its Go type is named: a
	// syscall.Handle, a raw uintptr from os.File.Fd(), or a package's own handle type.
	handle := "default"
	handleIndex := funnelFirstParam(callExpr)

	if overlappedDoorNeedsHandle(proc, overlappedIndex != -1) {
		if handleIndex >= len(args) || handleIndex == overlappedIndex || pointerDerivedOperand(v.info, callExpr.Args[handleIndex]) != nil {
			panic(fmt.Sprintf("go2cs: the user-owned IOCP door cannot find the handle of a %s call (its first parameter is missing or a pointer); docs/Limitations.md, user-owned IOCP", proc))
		}

		handle = args[handleIndex]

		// The door reads the handle after the call, so a handle that is a call (nextFd()) is evaluated
		// once, into a temp the system call and the door both read.
		if !sideEffectFree(v.info, callExpr.Args[handleIndex]) {
			if conditional {
				panic(fmt.Sprintf("go2cs: the user-owned IOCP door cannot evaluate the handle of a %s call once in an operand that may not run (after && or ||, or in a case label); docs/Limitations.md, user-owned IOCP", proc))
			}

			if v.hoistedDecls == nil {
				panic(fmt.Sprintf("go2cs: the user-owned IOCP door cannot hoist the handle of a %s call here; docs/Limitations.md, user-owned IOCP", proc))
			}

			tempName := fmt.Sprintf("ᴋ%d", v.syscallKeepAliveCounter)
			v.syscallKeepAliveCounter++
			v.hoistedDecls.WriteString(fmt.Sprintf("%s%svar %s = %s;", v.newline, v.indent(v.indentLevel), tempName, handle))
			args[handleIndex] = tempName
			handle = tempName
		}
	}

	switch proc {
	case "CreateIoCompletionPort":
		if handle != "default" {
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.NoteAssociated(%s);", overlappedDoorClass, handle))
		}
	case "SetFileCompletionNotificationModes":
		// The flags are the argument after the handle, in SyscallN's form and in Syscall's (which counts first).
		if handleIndex != -1 && handleIndex+1 < len(args) {
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.NoteCompletionModes(%s, (byte)(nuint)(%s));", overlappedDoorClass, handle, args[handleIndex+1]))
		}
	case "CloseHandle":
		if handle != "default" {
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.NoteClosed(%s);", overlappedDoorClass, handle))
		}
	}

	if overlappedIndex != -1 {
		temp := temps[overlappedIndex]

		if harvest, lookup := overlappedDoorLookupProcs[proc]; lookup {
			args[overlappedIndex] = fmt.Sprintf("%s.Lookup(%s, %s)", overlappedDoorClass, temp, handle)

			if harvest {
				v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Harvested(%s);", overlappedDoorClass, temp))
			}
		} else if proc == "PostQueuedCompletionStatus" {
			args[overlappedIndex] = fmt.Sprintf("%s.Post(%s)", overlappedDoorClass, temp)
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Submitted(%s);", overlappedDoorClass, temp))
		} else {
			var retains []string

			for i := 1; i < len(callExpr.Args); i++ {
				if other, ok := temps[i]; ok && i != overlappedIndex && i != routineIndex {
					retains = append(retains, other)
				}
			}

			retainList := ""

			if len(retains) > 0 {
				retainList = ", " + strings.Join(retains, ", ")
			}

			args[overlappedIndex] = fmt.Sprintf("%s.Submit(%s, %s, %s%s)", overlappedDoorClass, temp, handle, routine, retainList)
			v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Submitted(%s);", overlappedDoorClass, temp))
		}
	}

	for _, temp := range dequeueTemps {
		v.queueOverlappedDoorStatement(fmt.Sprintf("%s.Dequeue(%s);", overlappedDoorClass, temp))
	}

	if conditional && len(v.pendingSyscallKeepAlive) > queuedBefore {
		panic(fmt.Sprintf("go2cs: the user-owned IOCP door cannot follow a %s call in an operand that may not run (after && or ||, or in a case label); docs/Limitations.md, user-owned IOCP", proc))
	}

	if packageLevel && len(v.pendingSyscallKeepAlive) > queuedBefore {
		panic(fmt.Sprintf("go2cs: the user-owned IOCP door cannot follow a %s call in a package-level initializer (no statement follows it); docs/Limitations.md, user-owned IOCP", proc))
	}
}

// rejectDeferredOverlappedDoor stops a deferred or spawned call to one of the door's handle observers. Such a
// call takes the general path (convCallExpr), and the note after it would run at the defer or go statement,
// before the call itself. A submit, a post, a lookup and a dequeue carry a pointer, which
// rejectDeferredSyscallKeepAlive already stops.
func rejectDeferredOverlappedDoor(callExpr *ast.CallExpr) {
	if callExpr.Ellipsis.IsValid() {
		return
	}

	switch proc := funnelProcName(callExpr); proc {
	case "CreateIoCompletionPort", "SetFileCompletionNotificationModes", "CloseHandle":
		panic(fmt.Sprintf("go2cs: the user-owned IOCP door cannot follow a deferred or spawned %s call (its note would run at the defer or go statement, before the call); docs/Limitations.md, user-owned IOCP", proc))
	}
}

// takeOverlappedDoorStatements removes the door's after-call statements queued since index from the pending
// list and returns them, so a call hoisted into a tuple temp ahead of a condition (`if first(SyscallN(..)) !=
// 0`) has them written right after that temp, on every path the condition then takes, rather than drained
// by the first statement of one branch. KeepAlives stay queued: any later use keeps the box live.
func (v *Visitor) takeOverlappedDoorStatements(index int) []string {
	if index > len(v.pendingSyscallKeepAlive) {
		return nil
	}

	var statements []string
	kept := v.pendingSyscallKeepAlive[:index]

	for _, name := range v.pendingSyscallKeepAlive[index:] {
		if strings.HasPrefix(name, overlappedDoorStatementPrefix) {
			statements = append(statements, keepAliveStatement(name))
		} else {
			kept = append(kept, name)
		}
	}

	v.pendingSyscallKeepAlive = kept

	return statements
}
